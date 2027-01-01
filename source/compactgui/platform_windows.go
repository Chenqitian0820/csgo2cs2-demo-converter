//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	comdlg     = syscall.NewLazyDLL("comdlg32.dll")
	getOpen    = comdlg.NewProc("GetOpenFileNameW")
	getSave    = comdlg.NewProc("GetSaveFileNameW")
	dlgError   = comdlg.NewProc("CommDlgExtendedError")
	user32     = syscall.NewLazyDLL("user32.dll")
	messageBox = user32.NewProc("MessageBoxW")
	foreground = user32.NewProc("GetForegroundWindow")
	shell32    = syscall.NewLazyDLL("shell32.dll")
	shellExec  = shell32.NewProc("ShellExecuteW")
)

type openFileName struct {
	Size                      uint32
	Owner                     uintptr
	Instance                  uintptr
	Filter                    *uint16
	CustomFilter              *uint16
	MaxCustomFilter           uint32
	FilterIndex               uint32
	File                      *uint16
	MaxFile                   uint32
	FileTitle                 *uint16
	MaxFileTitle              uint32
	InitialDir                *uint16
	Title                     *uint16
	Flags                     uint32
	FileOffset, FileExtension uint16
	DefExt                    *uint16
	CustData                  uintptr
	Hook                      uintptr
	TemplateName              *uint16
	Reserved                  uintptr
	Reserved2                 uint32
	FlagsEx                   uint32
}

func wide(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }
func showError(s string) {
	messageBox.Call(0, uintptr(unsafe.Pointer(wide(s))), uintptr(unsafe.Pointer(wide("Demo Converter"))), 0x10)
}
func pickFile(kind, path string) (string, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	title := ""
	save := false
	switch kind {
	case "input":
		title = "选择 CS:GO 源录像"
	case "donor":
		title = "选择 CS2 模板录像"
	case "output":
		title = "选择输出文件"
		save = true
	default:
		return "", errors.New("无效文件类型")
	}
	// OPENFILENAME uses an embedded-NUL double-terminated filter.
	filter := []uint16{}
	for _, s := range []string{"Demo 录像 (*.dem)", "*.dem", "所有文件 (*.*)", "*.*", ""} {
		f, _ := syscall.UTF16FromString(s)
		filter = append(filter, f...)
	}
	buffer := make([]uint16, 32768)
	dir := ""
	if path != "" {
		dir = filepath.Dir(path)
		if save {
			u, _ := syscall.UTF16FromString(filepath.Base(path))
			copy(buffer, u)
		}
	}
	// EXPLORER, PATHMUSTEXIST, NOCHANGEDIR, NOREADONLYRETURN. Do not
	// prompt for overwrite here: the conversion action confirms explicitly.
	flags := uint32(0x00080000 | 0x00000800 | 0x00000008 | 0x00008000)
	if !save {
		flags |= 0x00001000
	}
	owner, _, _ := foreground.Call()
	o := openFileName{Owner: owner, Filter: &filter[0], FilterIndex: 1, File: &buffer[0], MaxFile: uint32(len(buffer)), Title: wide(title), Flags: flags, DefExt: wide("dem")}
	if dir != "" {
		o.InitialDir = wide(dir)
	}
	o.Size = uint32(unsafe.Sizeof(o))
	p := getOpen
	if save {
		p = getSave
	}
	r, _, _ := p.Call(uintptr(unsafe.Pointer(&o)))
	runtime.KeepAlive(filter)
	runtime.KeepAlive(buffer)
	runtime.KeepAlive(o)
	if r == 0 {
		code, _, _ := dlgError.Call()
		if code != 0 {
			return "", fmt.Errorf("文件选择窗口错误：0x%x", code)
		}
		return "", nil
	}
	return syscall.UTF16ToString(buffer), nil
}
func prepareChild(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
func terminateProcess(c *exec.Cmd) error {
	if c == nil || c.Process == nil {
		return nil
	}
	cmd := exec.Command("taskkill.exe", "/PID", strconv.Itoa(c.Process.Pid), "/T", "/F")
	prepareChild(cmd)
	out, e := cmd.CombinedOutput()
	if e != nil {
		return fmt.Errorf("取消任务失败：%s %w", strings.TrimSpace(string(out)), e)
	}
	return nil
}
func openFolder(path string) error {
	if path == "" {
		return errors.New("尚未设置输出文件")
	}
	abs, e := filepath.Abs(path)
	if e != nil {
		return e
	}
	if f, e := os.Stat(abs); e == nil && !f.IsDir() {
		return exec.Command("explorer.exe", "/select,"+abs).Start()
	}
	dir := filepath.Dir(abs)
	if f, e := os.Stat(dir); e != nil || !f.IsDir() {
		return errors.New("输出目录不存在")
	}
	return exec.Command("explorer.exe", dir).Start()
}
func openHelp(path string) error {
	if _, e := os.Stat(path); e != nil {
		return errors.New("未找到 README.md")
	}
	r, _, _ := shellExec.Call(0, uintptr(unsafe.Pointer(wide("open"))), uintptr(unsafe.Pointer(wide(path))), 0, 0, 1)
	if r <= 32 {
		return errors.New("无法打开说明文件")
	}
	return nil
}
func findBrowser() string {
	for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA"), os.Getenv("ProgramW6432")} {
		if root == "" {
			continue
		}
		for _, rel := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`, `Chromium\Application\chrome.exe`} {
			p := filepath.Join(root, rel)
			if f, e := os.Stat(p); e == nil && !f.IsDir() {
				return p
			}
		}
	}
	for _, name := range []string{"msedge.exe", "chrome.exe", "chromium.exe"} {
		if p, e := exec.LookPath(name); e == nil {
			return p
		}
	}
	return ""
}
func launchApp(url, dir string) (func(), error) {
	browser := findBrowser()
	if browser == "" {
		return nil, errors.New("需要 Microsoft Edge 或 Chrome")
	}
	profile, e := os.MkdirTemp("", "demo-converter-profile-")
	if e != nil {
		return nil, e
	}
	c := exec.Command(browser, "--app="+url, "--user-data-dir="+profile, "--no-first-run", "--no-default-browser-check", "--disable-background-mode", "--disable-extensions", "--window-size=780,750")
	if e = c.Start(); e != nil {
		_ = os.RemoveAll(profile)
		return nil, e
	}
	done := make(chan struct{})
	go func() { _ = c.Wait(); close(done) }()
	return func() {
		select {
		case <-done:
		default:
			_ = terminateProcess(c)
			select {
			case <-done:
			case <-time.After(3 * time.Second):
				_ = c.Process.Kill()
			}
		}
		_ = os.RemoveAll(profile)
	}, nil
}
func launchLegacy(dir string) bool {
	p := filepath.Join(dir, "csgo2cs2-gui-legacy.exe")
	if _, e := os.Stat(p); e != nil {
		return false
	}
	return exec.Command(p).Start() == nil
}
