package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

//go:embed web/*
var assets embed.FS

type viewState struct {
	Phase   string `json:"phase"`
	Message string `json:"message"`
	Log     string `json:"log"`
	Busy    bool   `json:"busy"`
	Donor   string `json:"donor,omitempty"`
	Job     string `json:"job,omitempty"`
}
type request struct {
	Kind    string `json:"kind"`
	Path    string `json:"path"`
	Input   string `json:"input"`
	Donor   string `json:"donor"`
	Output  string `json:"output"`
	Map     string `json:"map"`
	Inspect string `json:"inspect"`
	Verify  bool   `json:"verify"`
	Force   bool   `json:"force"`
}
type app struct {
	mu                    sync.Mutex
	s                     viewState
	cmd                   *exec.Cmd
	dir, cli, host, token string
	lastSeen              time.Time
	dialog                bool
	closing               bool
}

func (a *app) snapshot() viewState { a.mu.Lock(); defer a.mu.Unlock(); return a.s }
func (a *app) Write(p []byte) (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.s.Log += string(p)
	if len(a.s.Log) > 400000 {
		s := a.s.Log[len(a.s.Log)-390000:]
		if i := strings.IndexByte(s, '\n'); i >= 0 {
			s = s[i+1:]
		}
		a.s.Log = "（较早日志请查看输出旁的 .convert.log）\n" + s
	}
	return len(p), nil
}
func (a *app) append(s string) { _, _ = a.Write([]byte(s + "\n")) }
func (a *app) finish(phase, message, donor string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.s.Phase = phase
	a.s.Message = message
	a.s.Donor = donor
	a.s.Busy = false
	a.cmd = nil
}
func (a *app) begin(job, phase, message string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.s.Busy || a.dialog || a.closing {
		return errors.New("已有任务正在运行")
	}
	a.s = viewState{Phase: phase, Message: message, Busy: true, Job: job}
	return nil
}
func (a *app) run(c *exec.Cmd) error {
	a.mu.Lock()
	if a.closing {
		a.mu.Unlock()
		return errors.New("程序已关闭")
	}
	if err := c.Start(); err != nil {
		a.mu.Unlock()
		return err
	}
	a.cmd = c
	a.mu.Unlock()
	return nil
}
func (a *app) cancel() error {
	a.mu.Lock()
	if !a.s.Busy || a.s.Job != "convert" || a.cmd == nil || a.s.Phase == "cancelling" {
		a.mu.Unlock()
		return errors.New("当前没有可取消的转换")
	}
	c := a.cmd
	a.s.Phase = "cancelling"
	a.s.Message = "正在取消…"
	a.mu.Unlock()
	if err := terminateProcess(c); err != nil {
		a.mu.Lock()
		if a.cmd == c && a.s.Busy {
			a.s.Phase = "converting"
			a.s.Message = "取消失败，可重试"
		}
		a.mu.Unlock()
		return err
	}
	return nil
}
func (a *app) close() {
	a.mu.Lock()
	a.closing = true
	c := a.cmd
	a.mu.Unlock()
	if c != nil {
		_ = terminateProcess(c)
	}
}
func readSource(path string) (map[string]string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errors.New("请选择 CS:GO 源录像")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(abs)
	if err != nil {
		return nil, fmt.Errorf("无法读取源录像：%w", err)
	}
	defer f.Close()
	h := make([]byte, 796)
	if _, err = io.ReadFull(f, h); err != nil {
		return nil, errors.New("录像头不完整，请先解压原始 .dem")
	}
	if string(h[:8]) != "HL2DEMO\x00" || h[8] < 3 || h[8] > 4 || h[9] != 0 || h[10] != 0 || h[11] != 0 {
		return nil, errors.New("这不是有效的 CS:GO HL2DEMO 录像")
	}
	m := strings.TrimSpace(strings.SplitN(string(h[536:796]), "\x00", 2)[0])
	if m == "" {
		return nil, errors.New("录像头未记录地图")
	}
	out := strings.TrimSuffix(abs, filepath.Ext(abs)) + "-cs2.dem"
	return map[string]string{"path": abs, "map": m, "output": out}, nil
}
func samePath(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	aa, e := filepath.Abs(a)
	bb, f := filepath.Abs(b)
	if e != nil || f != nil {
		return false
	}
	if runtime.GOOS == "windows" {
		if strings.EqualFold(aa, bb) {
			return true
		}
	} else if aa == bb {
		return true
	}
	sa, e := os.Stat(aa)
	sb, f := os.Stat(bb)
	return e == nil && f == nil && os.SameFile(sa, sb)
}
func validateConvert(q request) (request, bool, error) {
	s, e := readSource(q.Input)
	if e != nil {
		return q, false, e
	}
	q.Input = s["path"]
	if q.Output == "" {
		return q, false, errors.New("请指定输出文件")
	}
	if q.Map == "" {
		q.Map = s["map"]
	}
	if q.Inspect != "off" && q.Inspect != "knife" && q.Inspect != "all" && q.Inspect != "none" {
		return q, false, errors.New("无效的检视设置")
	}
	q.Output, e = filepath.Abs(q.Output)
	if e != nil {
		return q, false, e
	}
	if !strings.EqualFold(filepath.Ext(q.Output), ".dem") {
		return q, false, errors.New("输出文件必须以 .dem 结尾")
	}
	if samePath(q.Input, q.Output) || samePath(q.Donor, q.Output) {
		return q, false, errors.New("输出不能覆盖源录像或模板")
	}
	if q.Donor != "" {
		q.Donor, e = filepath.Abs(q.Donor)
		if e != nil {
			return q, false, e
		}
		f, err := os.Open(q.Donor)
		if err != nil {
			return q, false, errors.New("无法读取指定的 CS2 模板")
		}
		b := make([]byte, 8)
		_, err = io.ReadFull(f, b)
		f.Close()
		if err != nil || string(b) != "PBDEMS2\x00" {
			return q, false, errors.New("模板必须是原生 CS2 PBDEMS2 录像")
		}
	}
	if f, err := os.Stat(q.Output); err == nil {
		if f.IsDir() {
			return q, false, errors.New("输出路径是目录")
		}
		if !q.Force {
			return q, true, errors.New("输出文件已经存在")
		}
	} else if !os.IsNotExist(err) {
		return q, false, err
	}
	return q, false, nil
}
func convertArgs(q request) []string {
	args := []string{"convert", "-i", q.Input, "-o", q.Output, "-map", q.Map}
	if q.Donor != "" {
		args = append(args, "-d", q.Donor)
	}
	if q.Force {
		args = append(args, "--force")
	}
	if q.Verify {
		args = append(args, "--verify")
	} else {
		args = append(args, "--no-verify")
	}
	return append(args, "-synthetic-inspect", q.Inspect)
}
func (a *app) startConvert(q request) error {
	if _, e := os.Stat(a.cli); e != nil {
		return errors.New("找不到同目录的 csgo2cs2 CLI")
	}
	if e := a.begin("convert", "converting", "正在转换，请稍候…"); e != nil {
		return e
	}
	args := convertArgs(q)
	a.append("$ csgo2cs2 " + strings.Join(args, " "))
	c := exec.Command(a.cli, args...)
	c.Dir = a.dir
	c.Stdout = a
	c.Stderr = a
	prepareChild(c)
	if e := a.run(c); e != nil {
		a.append(e.Error())
		a.finish("error", "无法启动转换程序", "")
		return e
	}
	go func() {
		e := c.Wait()
		a.mu.Lock()
		cancelled := a.s.Phase == "cancelling"
		a.mu.Unlock()
		if cancelled {
			a.append("已取消；原录像未被修改。")
			a.finish("cancelled", "已取消", "")
		} else if e != nil {
			a.append("转换失败：" + e.Error() + "\n完整日志：" + q.Output + ".convert.log")
			a.finish("error", "转换失败 · 查看运行日志", "")
		} else {
			a.append("转换完成：" + q.Output)
			a.finish("success", "转换完成 · 请在 CS2 中验证", "")
		}
	}()
	return nil
}
func (a *app) startFind(input string) error {
	if _, e := os.Stat(a.cli); e != nil {
		return errors.New("找不到同目录的 csgo2cs2 CLI")
	}
	if e := a.begin("find", "finding", "正在查找 CS2 模板…"); e != nil {
		return e
	}
	args := []string{"find-donor", "--json"}
	if input != "" {
		args = append(args, "--input", input)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	c := exec.CommandContext(ctx, a.cli, args...)
	c.Dir = a.dir
	prepareChild(c)
	var out, errOut strings.Builder
	c.Stdout = &out
	c.Stderr = &errOut
	if e := a.run(c); e != nil {
		cancel()
		a.finish("error", "无法查找模板", "")
		return e
	}
	go func() {
		defer cancel()
		e := c.Wait()
		var result struct {
			Found bool   `json:"found"`
			Path  string `json:"path"`
		}
		if e == nil && json.Unmarshal([]byte(out.String()), &result) == nil && result.Found && result.Path != "" {
			a.append("已找到模板：" + result.Path)
			a.finish("success", "已找到 CS2 模板", result.Path)
		} else {
			if errOut.Len() > 0 {
				a.append(errOut.String())
			}
			if ctx.Err() == context.DeadlineExceeded {
				a.finish("error", "查找超时，请手动选择模板", "")
			} else {
				a.finish("error", "未找到模板，请手动选择", "")
			}
		}
	}()
	return nil
}
func send(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, e error) { send(w, 400, map[string]any{"error": e.Error()}) }
func (a *app) handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
	if r.Host != a.host || !strings.HasPrefix(r.URL.Path, "/"+a.token+"/") {
		http.NotFound(w, r)
		return
	}
	sub := strings.TrimPrefix(r.URL.Path, "/"+a.token+"/")
	if !strings.HasPrefix(sub, "api/") {
		if r.Method != "GET" && r.Method != "HEAD" {
			http.Error(w, "method", 405)
			return
		}
		if sub == "" {
			sub = "index.html"
		}
		if !fs.ValidPath(sub) || strings.Contains(sub, "/") {
			http.NotFound(w, r)
			return
		}
		b, e := assets.ReadFile("web/" + sub)
		if e != nil {
			http.NotFound(w, r)
			return
		}
		switch filepath.Ext(sub) {
		case ".html":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		case ".css":
			w.Header().Set("Content-Type", "text/css")
		case ".js":
			w.Header().Set("Content-Type", "text/javascript")
		case ".png":
			w.Header().Set("Content-Type", "image/png")
		case ".ico":
			w.Header().Set("Content-Type", "image/x-icon")
		}
		a.mu.Lock()
		a.lastSeen = time.Now()
		a.mu.Unlock()
		_, _ = w.Write(b)
		return
	}
	action := strings.TrimPrefix(sub, "api/")
	if action == "status" && r.Method == "GET" {
		a.mu.Lock()
		a.lastSeen = time.Now()
		s := a.s
		a.mu.Unlock()
		send(w, 200, s)
		return
	}
	if r.Method != "POST" || r.Header.Get("Origin") != "http://"+a.host || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		http.Error(w, "forbidden", 403)
		return
	}
	a.mu.Lock()
	a.lastSeen = time.Now()
	a.mu.Unlock()
	var q request
	if e := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128*1024)).Decode(&q); e != nil {
		fail(w, errors.New("无效请求"))
		return
	}
	switch action {
	case "source":
		result, e := readSource(q.Path)
		if e != nil {
			fail(w, e)
			return
		}
		send(w, 200, result)
	case "pick":
		a.mu.Lock()
		if a.s.Busy || a.dialog || a.closing {
			a.mu.Unlock()
			fail(w, errors.New("已有任务正在运行"))
			return
		}
		a.dialog = true
		a.mu.Unlock()
		path, e := pickFile(q.Kind, q.Path)
		a.mu.Lock()
		a.dialog = false
		a.mu.Unlock()
		if e != nil {
			fail(w, e)
			return
		}
		send(w, 200, map[string]string{"path": path})
	case "find":
		if e := a.startFind(q.Input); e != nil {
			fail(w, e)
			return
		}
		send(w, 200, a.snapshot())
	case "convert":
		valid, overwrite, e := validateConvert(q)
		if e != nil {
			if overwrite {
				send(w, 409, map[string]any{"error": e.Error(), "overwrite": true})
			} else {
				fail(w, e)
			}
			return
		}
		if e = a.startConvert(valid); e != nil {
			fail(w, e)
			return
		}
		send(w, 200, a.snapshot())
	case "cancel":
		if e := a.cancel(); e != nil {
			fail(w, e)
			return
		}
		send(w, 200, a.snapshot())
	case "folder":
		if e := openFolder(q.Path); e != nil {
			fail(w, e)
			return
		}
		send(w, 200, map[string]bool{"ok": true})
	case "help":
		if e := openHelp(filepath.Join(a.dir, "..", "README.md")); e != nil {
			fail(w, e)
			return
		}
		send(w, 200, map[string]bool{"ok": true})
	default:
		http.NotFound(w, r)
	}
}
func main() {
	serve := flag.Bool("serve", false, "local developer mode: print address without launching browser")
	binOverride := flag.String("bin-dir", "", "developer override of CLI directory")
	flag.Parse()
	self, e := os.Executable()
	if e != nil {
		return
	}
	dir := filepath.Dir(self)
	if *binOverride != "" {
		dir = filepath.Clean(*binOverride)
	}
	cli := "csgo2cs2.exe"
	if runtime.GOOS != "windows" {
		cli = "csgo2cs2"
	}
	token := make([]byte, 24)
	if _, e = rand.Read(token); e != nil {
		showError(e.Error())
		return
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		showError(e.Error())
		return
	}
	a := &app{dir: dir, cli: filepath.Join(dir, cli), host: ln.Addr().String(), token: hex.EncodeToString(token), s: viewState{Phase: "idle"}, lastSeen: time.Now()}
	server := &http.Server{Handler: http.HandlerFunc(a.handle), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 * 1024}
	go func() { _ = server.Serve(ln) }()
	url := "http://" + a.host + "/" + a.token + "/"
	if *serve {
		fmt.Println(url)
		select {}
	}
	closeApp, err := launchApp(url, dir)
	if err != nil {
		_ = server.Close()
		if !launchLegacy(dir) {
			showError("无法启动精简界面：" + err.Error())
		}
		return
	}
	defer closeApp()
	// Chromium may hand off its initial process to a different app-window
	// process. Polling, rather than the launcher's lifetime, owns the local service.
	started := time.Now()
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		a.mu.Lock()
		seen, dialog, busy := a.lastSeen, a.dialog, a.s.Busy
		a.mu.Unlock()
		if seen.Before(started) && time.Since(started) > 18*time.Second {
			_ = server.Close()
			closeApp()
			if !launchLegacy(dir) {
				showError("精简界面未能打开，请检查浏览器。")
			}
			return
		}
		if !dialog && time.Since(seen) > 75*time.Second {
			if busy {
				a.close()
			}
			_ = server.Close()
			return
		}
	}
}
