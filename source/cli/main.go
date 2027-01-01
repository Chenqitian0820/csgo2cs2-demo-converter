// csgo2cs2 is the user-facing command-line front end for the CS:GO -> CS2
// demo port. It discovers a recent CS2 demo to use as a schema/baseline donor,
// reads the source map from the HL2DEMO header, invokes the converter engine,
// and writes a concise conversion report.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const version = "0.1.17"

// defaultDust2Scene is the authored sky/camera environment of the official
// CS2 de_dust2 map. It was reconstructed from the sky entities in a real
// 1.42 de_dust2 demo and matched against the installed game material:
// resourceID("materials/skybox/sky_de_dust2.vmat") == the donor's
// m_hSkyMaterial (10717300823282212679). Without this the port draws a black sky.
const defaultDust2Scene = `{
  "World": "maps/prefabs/de_dust2/de_dust2_skybox",
  "Surface": {
    "Material": "materials/skybox/sky_de_dust2.vmat",
    "Brightness": 1,
    "Tint": [255, 255, 255],
    "Origin": [-2020.0625, -711.03125, 173.40625]
  },
  "SkyboxSurface": {
    "Material": "materials/skybox/sky_de_dust2.vmat",
    "Brightness": 1,
    "Tint": [255, 255, 255],
    "Origin": [5.28125, -416.46875, 216]
  },
  "Camera": {
    "Origin": [-8, -308, 202],
    "Scale": 16,
    "FogEnabled": false,
    "FogColor": [0, 0, 0],
    "FogEnd": 0,
    "FogDensity": 1
  },
  "Brushes": []
}`

type convertOptions struct {
	input            string
	output           string
	donor            string
	mapName          string
	addon            string
	cs2Dir           string
	sceneFile        string
	nativeSmokeDemo  string
	roundStart       int
	roundEnd         int
	verify           bool
	force            bool
	logPath          string
	engine           string
	syntheticInspect string
	quiet            bool
}

type engineResult struct {
	OK       bool    `json:"ok"`
	Output   string  `json:"out"`
	Error    string  `json:"error"`
	Ticks    int     `json:"ticks"`
	Duration float64 `json:"duration"`
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		printUsage(os.Stdout)
		os.Exit(2)
	}
	switch args[0] {
	case "help", "-h", "--help", "-help":
		printUsage(os.Stdout)
	case "version", "-version", "--version":
		fmt.Printf("csgo2cs2 %s (%s/%s)\n", version, runtime.GOOS, runtime.GOARCH)
	case "find-donor":
		if err := runFindDonor(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "错误:", err)
			os.Exit(1)
		}
	case "convert":
		if err := runConvert(args[1:]); err != nil {
			fmt.Fprintln(os.Stderr, "错误:", err)
			os.Exit(1)
		}
	default:
		if strings.HasPrefix(args[0], "-") {
			if err := runConvert(args); err != nil {
				fmt.Fprintln(os.Stderr, "错误:", err)
				os.Exit(1)
			}
			return
		}
		fmt.Fprintf(os.Stderr, "未知命令 %q；运行 csgo2cs2 --help 查看用法。\n", args[0])
		os.Exit(2)
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `csgo2cs2 `+version+` — CS:GO (HL2DEMO) → CS2 (PBDEMS2) 实验性录像转译器

用法:
  csgo2cs2 convert -i <csgo.dem> -o <output.dem> [选项]
  csgo2cs2 find-donor [--cs2-dir <CS2 安装目录>] [--json]
  csgo2cs2 version

转换选项:
  -i, -input <file>        CS:GO 录像（HL2DEMO，协议 3/4）
  -o, -output <file>       输出 CS2 录像（PBDEMS2）
  -d, -donor <file>        用作字段结构/实例基线的 CS2 .dem 模板。留空则自动查找
  -map <name>              目标地图名；留空则沿用源录像的地图名
  -addon <id>              可选：目标地图的 CS2 创意工坊附加 ID
  -scene-file <json>       可选：地图环境/天空 JSON。目标地图为 de_dust2 时程序会自动
                           附带内置的天空配置，通常不需要手动指定
  -round-start <n>         可选（实验性）：从第 n 个 RoundStart 事件对应的窗口开始截取
  -round-end <n>           可选（实验性）：截取到第 n 个 RoundStart 窗口结束；热身/重开会使
                           编号与记分板回合数不一致，GUI 未开放此选项；正式转换请留空
  -verify                  转换后用 demoinfocs v5 重新解析输出（默认开启）
  -no-verify               关闭转换后的结构校验
  -force                   允许覆盖已存在的输出文件
  -log <file>              引擎日志路径；默认是输出文件旁 *.convert.log
  -engine <file>           指定 csgo2-engine.exe（默认使用同目录下的引擎）
  -cs2-dir <dir>           CS2 安装根目录，用于自动查找模板录像
  -synthetic-inspect <m>   优先回放原始检视。缺少信号时 off（默认）不合成，knife 仅刀，all 刀枪。none 关闭所有检视
  -native-smoke-demo <file> 可选的同地图原生 CS2 烟雾录像；未覆盖位置自动近似恢复
  -quiet                   仅输出错误和最终结果

自动查找模板 (find-donor):
  -cs2-dir <dir>           CS2 安装根目录；也会扫描常见 Steam 库和 SourceMVM 录像目录
  -input <file>            可选：额外扫描源录像所在目录
  -json                    输出单行 JSON  { "found": true, "path": "..." }

重要:
  这是实验性的“重放移植”，不是逐字节格式转换。程序用模板录像的实体网络架构
  重建走位、视角、武器和事件；不保留 CS:GO 原始地图几何、物理、语音、皮肤等。
  结构校验通过也不等于 CS2 实机验证通过，请先保留原录像并用短片段试验。
`)
}

func runFindDonor(args []string) error {
	fs := flag.NewFlagSet("find-donor", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	cs2Dir := fs.String("cs2-dir", "", "CS2 install root")
	input := fs.String("input", "", "optional source demo path to add its folder")
	asJSON := fs.Bool("json", false, "JSON output")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printUsage(os.Stdout)
			return nil
		}
		return err
	}
	cands := findDonorCandidates(*cs2Dir, *input)
	if len(cands) == 0 {
		if *asJSON {
			_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"found": false})
		}
		return errors.New("没有找到可用的 CS2 模板录像 (.dem)。请用 -d 显式指定一个较新的 CS2 录像，或使用 --cs2-dir 指定 CS2 安装目录。")
	}
	best := cands[0]
	if *asJSON {
		_ = json.NewEncoder(os.Stdout).Encode(map[string]any{
			"found": true, "path": best.path, "size": best.size, "modified": best.modTime.UTC().Format(time.RFC3339),
		})
	} else {
		fmt.Println(best.path)
	}
	return nil
}

func runConvert(args []string) error {
	var o convertOptions
	fs := flag.NewFlagSet("convert", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&o.input, "input", "", "input CS:GO demo")
	fs.StringVar(&o.input, "i", "", "input CS:GO demo")
	fs.StringVar(&o.output, "output", "", "output CS2 demo")
	fs.StringVar(&o.output, "o", "", "output CS2 demo")
	fs.StringVar(&o.donor, "donor", "", "donor CS2 demo")
	fs.StringVar(&o.donor, "d", "", "donor CS2 demo")
	fs.StringVar(&o.mapName, "map", "", "target map")
	fs.StringVar(&o.addon, "addon", "", "workshop addon")
	fs.IntVar(&o.roundStart, "round-start", 0, "first round")
	fs.IntVar(&o.roundEnd, "round-end", 0, "last round")
	verifyFlag := fs.Bool("verify", true, "verify output")
	noVerify := fs.Bool("no-verify", false, "disable verification")
	fs.BoolVar(&o.force, "force", false, "overwrite")
	fs.StringVar(&o.logPath, "log", "", "log file")
	fs.StringVar(&o.engine, "engine", "", "engine exe")
	fs.StringVar(&o.cs2Dir, "cs2-dir", "", "CS2 install root")
	fs.StringVar(&o.sceneFile, "scene-file", "", "optional map scene JSON")
	fs.StringVar(&o.nativeSmokeDemo, "native-smoke-demo", "", "optional native smoke capture")
	fs.StringVar(&o.syntheticInspect, "synthetic-inspect", "off", "synthetic fallback: off, knife, all; none disables all")
	fs.BoolVar(&o.quiet, "quiet", false, "quiet")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printUsage(os.Stdout)
			return nil
		}
		return fmt.Errorf("参数错误: %w（运行 csgo2cs2 --help 查看用法）", err)
	}
	if fs.NArg() != 0 {
		return fmt.Errorf("多余的参数: %s", strings.Join(fs.Args(), " "))
	}
	o.verify = *verifyFlag && !*noVerify
	if o.input == "" || o.output == "" {
		return errors.New("缺少 -i/--input 或 -o/--output；运行 csgo2cs2 --help 查看用法")
	}
	if o.roundStart < 0 || o.roundEnd < 0 || (o.roundEnd > 0 && o.roundStart > o.roundEnd) {
		return errors.New("回合范围无效：--round-start/--round-end 都必须 >= 0，且结束回合不能小于起始回合")
	}
	return convert(o)
}

func convert(o convertOptions) error {
	inAbs, err := filepath.Abs(o.input)
	if err != nil {
		return err
	}
	srcMap, err := readCSGOHeader(inAbs)
	if err != nil {
		return fmt.Errorf("读取 CS:GO 录像头失败: %w", err)
	}
	if o.mapName == "" {
		o.mapName = srcMap
	}
	if o.mapName == "" {
		return errors.New("源录像没有地图名，请用 -map 指定目标地图")
	}

	if o.donor == "" {
		cands := findDonorCandidates(o.cs2Dir, inAbs)
		if len(cands) == 0 {
			return errors.New("没有找到 CS2 模板录像。请用 -d 指定一个在较新 CS2 版本中录制的任意 .dem（只作网络字段结构和实例基线模板），或使用 --cs2-dir 指向 CS2 安装目录。")
		}
		o.donor = cands[0].path
	}
	// The engine needs the CS2 install root to read the real weapon model table
	// (appearance.models). Without it only a handful of hand-written weapon
	// models get synthetic baselines; the rest silently fall back to AK-47 or
	// knife (e.g. AWP -> AK-47, SSG 08 -> knife). Previously this auto-detect
	// only ran when -d was omitted, so every explicit-donor conversion hit the
	// fallback. Detect the install even when a donor was supplied.
	if o.cs2Dir == "" {
		o.cs2Dir = detectCS2InstallDir()
	}
	if o.cs2Dir != "" {
		if abs, err := filepath.Abs(o.cs2Dir); err == nil {
			o.cs2Dir = abs
		}
	}
	donorAbs, err := filepath.Abs(o.donor)
	if err != nil {
		return err
	}
	if err := checkMagic(donorAbs, "PBDEMS2\x00"); err != nil {
		return fmt.Errorf("模板录像无效: %w", err)
	}

	outAbs, err := filepath.Abs(o.output)
	if err != nil {
		return err
	}
	if _, err := os.Stat(outAbs); err == nil && !o.force {
		return fmt.Errorf("输出文件已存在: %s（加 --force 允许覆盖）", outAbs)
	}
	if err := os.MkdirAll(filepath.Dir(outAbs), 0o755); err != nil {
		return fmt.Errorf("创建输出目录失败: %w", err)
	}
	engine, err := findEngine(o.engine)
	if err != nil {
		return err
	}
	if o.logPath == "" {
		o.logPath = outAbs + ".convert.log"
	}
	logAbs, err := filepath.Abs(o.logPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(logAbs), 0o755); err != nil {
		return err
	}
	logFile, err := os.Create(logAbs)
	if err != nil {
		return fmt.Errorf("创建日志失败: %w", err)
	}
	defer logFile.Close()

	// Convert to a temporary file and only publish it after both the engine and
	// the wrapper's sanity checks succeed. A failed attempt must not destroy a
	// previously valid output.
	tmpOut := outAbs + ".partial.dem"
	_ = os.Remove(tmpOut)
	defer os.Remove(tmpOut)

	if !o.quiet {
		fmt.Println("csgo2cs2", version)
		fmt.Printf("源录像: %s\n", inAbs)
		fmt.Printf("地图:   %s\n", o.mapName)
		fmt.Printf("模板:   %s\n", donorAbs)
		if o.cs2Dir != "" {
			fmt.Printf("CS2 目录: %s\n", o.cs2Dir)
		}
		if o.roundStart > 0 || o.roundEnd > 0 {
			end := o.roundEnd
			if end == 0 {
				end = -1
			}
			fmt.Printf("回合:   %d → %d\n", o.roundStart, end)
		}
		fmt.Println("正在转译，请稍候……")
	}

	engineArgs := []string{
		"-in", inAbs, "-donor", donorAbs, "-out", tmpOut,
		"-map", o.mapName, "-json",
	}
	if o.addon != "" {
		engineArgs = append(engineArgs, "-addon", o.addon)
	}
	if o.nativeSmokeDemo != "" {
		captureAbs, err := filepath.Abs(o.nativeSmokeDemo)
		if err != nil {
			return err
		}
		if err = checkMagic(captureAbs, "PBDEMS2\x00"); err != nil {
			return fmt.Errorf("烟雾参考录像无效: %w", err)
		}
		engineArgs = append(engineArgs, "-native-smoke-demo", captureAbs)
	}
	if o.syntheticInspect != "" {
		engineArgs = append(engineArgs, "-synthetic-inspect", o.syntheticInspect)
	}
	if o.roundStart > 0 {
		engineArgs = append(engineArgs, "-round-start", strconv.Itoa(o.roundStart))
	}
	if o.roundEnd > 0 {
		engineArgs = append(engineArgs, "-round-end", strconv.Itoa(o.roundEnd))
	}
	if o.cs2Dir != "" {
		engineArgs = append(engineArgs, "-cs2-dir", o.cs2Dir)
	}
	if o.sceneFile != "" {
		sceneAbs, err := filepath.Abs(o.sceneFile)
		if err != nil {
			return err
		}
		if _, err := os.Stat(sceneAbs); err != nil {
			return fmt.Errorf("读取地图环境配置失败: %w", err)
		}
		engineArgs = append(engineArgs, "-map-scene-file", sceneAbs)
	} else if strings.EqualFold(o.mapName, "de_dust2") {
		// Keep the generated metadata beside the output rather than in the
		// system temp directory: some locked-down Windows setups deny writes
		// directly in %TEMP% even though the output folder is writable.
		sceneFile, err := os.CreateTemp(filepath.Dir(outAbs), "csgo2cs2-de_dust2-scene-*.json")
		if err != nil {
			return fmt.Errorf("创建 de_dust2 天空配置失败: %w", err)
		}
		scenePath := sceneFile.Name()
		if _, err := sceneFile.WriteString(defaultDust2Scene); err != nil {
			sceneFile.Close()
			os.Remove(scenePath)
			return fmt.Errorf("写入 de_dust2 天空配置失败: %w", err)
		}
		if err := sceneFile.Close(); err != nil {
			os.Remove(scenePath)
			return err
		}
		defer os.Remove(scenePath)
		engineArgs = append(engineArgs, "-map-scene-file", scenePath)
	}
	if o.verify {
		engineArgs = append(engineArgs, "-verify")
	}

	cmd := exec.Command(engine, engineArgs...)
	cmd.Dir = filepath.Dir(engine)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	pr, pw, err := os.Pipe()
	if err != nil {
		return err
	}
	cmd.Stdout = pw
	cmd.Stderr = pw
	started := time.Now()
	if err := cmd.Start(); err != nil {
		pr.Close()
		pw.Close()
		return fmt.Errorf("启动转换引擎失败: %w", err)
	}
	pw.Close()

	scanner := bufio.NewScanner(pr)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	var lastResult *engineResult
	var verifyPassed, verifyFailed string
	var engineLines []string
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r")
		_, _ = logFile.WriteString(line + "\n")
		if line == "" {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(line), "{") {
			var r engineResult
			if json.Unmarshal([]byte(line), &r) == nil {
				copy := r
				lastResult = &copy
				continue
			}
		}
		if strings.Contains(line, "VERIFY PASSED") {
			verifyPassed = line
		}
		if strings.Contains(line, "VERIFY FAILED") {
			verifyFailed = line
		}
		// Verification prints one line per kill and a sample of player
		// snapshots. Keep those in the log file, not in the concise console
		// output. Everything else is a real diagnostic and is shown.
		spam := strings.HasPrefix(line, "  [verify ") || strings.HasPrefix(line, "[HUD]")
		engineLines = append(engineLines, line)
		if len(engineLines) > 40 {
			engineLines = engineLines[len(engineLines)-40:]
		}
		if !spam && !strings.HasPrefix(line, "4. Verifying") {
			fmt.Fprintln(os.Stdout, line)
		}
	}
	scanErr := scanner.Err()
	pr.Close()
	waitErr := cmd.Wait()
	_ = logFile.Sync()
	if scanErr != nil {
		return fmt.Errorf("读取引擎日志失败: %w（完整日志: %s）", scanErr, logAbs)
	}
	if waitErr != nil {
		if lastResult != nil && lastResult.Error != "" {
			return fmt.Errorf("转换失败: %s（完整日志: %s）", lastResult.Error, logAbs)
		}
		if len(engineLines) > 0 {
			return fmt.Errorf("转换引擎退出失败: %v；最后日志: %s（完整日志: %s）", waitErr, engineLines[len(engineLines)-1], logAbs)
		}
		return fmt.Errorf("转换引擎退出失败: %v（完整日志: %s）", waitErr, logAbs)
	}
	if lastResult == nil || !lastResult.OK {
		if lastResult != nil && lastResult.Error != "" {
			return fmt.Errorf("转换失败: %s（完整日志: %s）", lastResult.Error, logAbs)
		}
		return fmt.Errorf("转换引擎没有返回成功结果（完整日志: %s）", logAbs)
	}
	if o.verify && (verifyPassed == "" || verifyFailed != "") {
		return fmt.Errorf("转换后结构校验未通过（完整日志: %s）", logAbs)
	}
	if err := checkMagic(tmpOut, "PBDEMS2\x00"); err != nil {
		return fmt.Errorf("输出不是有效的 PBDEMS2 容器: %w（完整日志: %s）", err, logAbs)
	}
	if o.force {
		_ = os.Remove(outAbs)
	}
	if err := os.Rename(tmpOut, outAbs); err != nil {
		return fmt.Errorf("写入最终输出失败: %w（完整日志: %s）", err, logAbs)
	}
	st, _ := os.Stat(outAbs)
	size := int64(0)
	if st != nil {
		size = st.Size()
	}
	if !o.quiet {
		fmt.Println()
		fmt.Printf("完成: %s\n", outAbs)
		fmt.Printf("大小: %.2f MB；时长: %.1f 秒；快照 tick: %d；耗时: %.1f 秒\n",
			float64(size)/1e6, lastResult.Duration, lastResult.Ticks, time.Since(started).Seconds())
		if verifyPassed != "" {
			fmt.Println("结构校验: " + verifyPassed)
		}
		fmt.Println("这是“重放移植”，不是 Valve 官方的格式转换；结构校验通过不等于 CS2 实机验证通过。")
		fmt.Println(playdemoTip(outAbs))
		fmt.Printf("引擎完整日志: %s\n", logAbs)
	}
	return nil
}

// playdemoTip prints the filename rule that CS2 actually uses: playdemo strips
// the last dotted suffix and appends ".dem". A file named foo.csgo2.dem is
// therefore requested as "foo.csgo2", which resolves to foo.dem instead. An
// absolute path with spaces is truncated too (observed in CS2 1.42.0.2).
func playdemoTip(outAbs string) string {
	base := filepath.Base(outAbs)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	if strings.ContainsAny(stem, " .") {
		safe := strings.NewReplacer(".", "-", " ", "-").Replace(stem) + "-cs2"
		return fmt.Sprintf("文件名提示: %q 含多余的点或空格，不能直接作为 playdemo 参数；请改名为 %q 后执行: playdemo %s", base, safe+".dem", safe)
	}
	return fmt.Sprintf("CS2 控制台: 复制到 game\\csgo\\ 后执行 playdemo %s（不要加 .dem，也不要使用含空格的绝对路径）", stem)
}

func readCSGOHeader(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	var buf [8 + 8 + 260*4]byte
	if _, err := io.ReadFull(f, buf[:]); err != nil {
		return "", fmt.Errorf("文件太短，不是 HL2DEMO 录像: %w", err)
	}
	if string(buf[:8]) != "HL2DEMO\x00" {
		magic := string(buf[:8])
		if magic == "PBDEMS2\x00" {
			return "", errors.New("这是 CS2 (PBDEMS2) 录像，不是 CS:GO (HL2DEMO) 录像。请把它作为 -donor 模板，而不是 -input")
		}
		return "", errors.New("文件头不是 HL2DEMO（可能是压缩包、损坏文件或不是 CS:GO 录像）")
	}
	protocol := int32(uint32(buf[8]) | uint32(buf[9])<<8 | uint32(buf[10])<<16 | uint32(buf[11])<<24)
	if protocol < 3 || protocol > 4 {
		return "", fmt.Errorf("不支持的 HL2DEMO 协议版本 %d（需要 CS:GO 的协议 3 或 4）", protocol)
	}
	raw := buf[8+8+260+260 : 8+8+260+260+260]
	if i := strings.IndexByte(string(raw), 0); i >= 0 {
		raw = raw[:i]
	}
	m := strings.TrimSpace(string(raw))
	if m == "" {
		return "", errors.New("HL2DEMO 录像头中的地图名为空")
	}
	return m, nil
}

func checkMagic(path, want string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var buf [8]byte
	if _, err := io.ReadFull(f, buf[:]); err != nil {
		return errors.New("文件太短")
	}
	if string(buf[:]) != want {
		if want == "PBDEMS2\x00" && string(buf[:]) == "HL2DEMO\x00" {
			return errors.New("这是 CS:GO 录像；模板必须是一个 CS2 的 PBDEMS2 录像")
		}
		if want == "HL2DEMO\x00" && string(buf[:]) == "PBDEMS2\x00" {
			return errors.New("这是 CS2 录像；源输入必须是 CS:GO 的 HL2DEMO 录像")
		}
		return fmt.Errorf("文件头不匹配，期望 %q，实际 %q", want, strings.TrimRight(string(buf[:]), "\x00"))
	}
	return nil
}

func findEngine(flagValue string) (string, error) {
	candidates := []string{}
	if flagValue != "" {
		candidates = append(candidates, flagValue)
	}
	if env := os.Getenv("CSGO2CS2_ENGINE"); env != "" {
		candidates = append(candidates, env)
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, "csgo2-engine.exe"),
			filepath.Join(dir, "engine", "csgo2-engine.exe"),
			filepath.Join(dir, "bin", "csgo2-engine.exe"),
		)
	}
	if wd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(wd, "csgo2-engine.exe"), filepath.Join(wd, "bin", "csgo2-engine.exe"))
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		abs, err := filepath.Abs(c)
		if err == nil {
			if st, err := os.Stat(abs); err == nil && !st.IsDir() {
				return abs, nil
			}
		}
	}
	return "", errors.New("找不到转换引擎 csgo2-engine.exe；请让它与 csgo2cs2.exe 位于同一目录，或用 -engine 指定路径")
}

type donorCandidate struct {
	path    string
	size    int64
	modTime time.Time
}

// detectCS2InstallDir finds the CS2 install root even when the user supplied
// an explicit donor demo. The engine reads game/csgo/items data from it to
// build weapon appearance and synthetic baselines for weapons the donor
// did not happen to use.
func detectCS2InstallDir() string {
	if env := os.Getenv("CSGO2_CS2_DIR"); env != "" {
		if st, err := os.Stat(filepath.Join(env, "game", "csgo")); err == nil && st.IsDir() {
			return env
		}
	}
	for _, root := range steamRoots() {
		libs := append([]string{root}, steamLibraryRoots(root)...)
		for _, lib := range libs {
			for _, name := range []string{"Counter-Strike Global Offensive", "Counter-Strike 2"} {
				dir := filepath.Join(lib, "steamapps", "common", name)
				if st, err := os.Stat(filepath.Join(dir, "game", "csgo", "pak01_dir.vpk")); err == nil && !st.IsDir() {
					return dir
				}
				if st, err := os.Stat(filepath.Join(dir, "game", "csgo")); err == nil && st.IsDir() {
					return dir
				}
			}
		}
	}
	return ""
}

func findDonorCandidates(cs2Dir, input string) []donorCandidate {
	dirs := make(map[string]bool)
	add := func(p string) {
		if p == "" {
			return
		}
		if abs, err := filepath.Abs(p); err == nil {
			dirs[abs] = true
		}
	}
	addGameLayout := func(root string) {
		add(filepath.Join(root, "game", "csgo", "replays"))
		add(filepath.Join(root, "game", "csgo"))
		add(filepath.Join(root, "replays"))
	}
	if cs2Dir != "" {
		addGameLayout(cs2Dir)
		add(cs2Dir)
	}
	if env := os.Getenv("CSGO2_CS2_DIR"); env != "" {
		addGameLayout(env)
		add(env)
	}
	for _, root := range steamRoots() {
		addGameLayout(filepath.Join(root, "steamapps", "common", "Counter-Strike Global Offensive"))
		addGameLayout(filepath.Join(root, "steamapps", "common", "Counter-Strike 2"))
		for _, lib := range steamLibraryRoots(root) {
			addGameLayout(filepath.Join(lib, "steamapps", "common", "Counter-Strike Global Offensive"))
			addGameLayout(filepath.Join(lib, "steamapps", "common", "Counter-Strike 2"))
		}
	}
	if appData := os.Getenv("APPDATA"); appData != "" {
		add(filepath.Join(appData, "HLAE", "source_mvm", "demos", "cs2"))
		if raw, err := os.ReadFile(filepath.Join(appData, "HLAE", "filmmaker_demo_folders.txt")); err == nil {
			for _, line := range strings.Split(string(raw), "\n") {
				add(strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(line, "\xef\xbb\xbf"), "\r")))
			}
		}
	}
	if input != "" {
		add(filepath.Dir(input))
	}
	if wd, err := os.Getwd(); err == nil {
		add(wd)
		add(filepath.Join(wd, "samples"))
	}

	var found []donorCandidate
	seenFiles := make(map[string]bool)
	for dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			low := strings.ToLower(e.Name())
			if !strings.HasSuffix(low, ".dem") || strings.HasPrefix(low, "csgo_port_") || strings.HasSuffix(low, ".native-smoke.dem") {
				continue
			}
			info, err := e.Info()
			if err != nil || info.Size() < 1024*1024 {
				continue
			}
			full := filepath.Join(dir, e.Name())
			key := strings.ToLower(full)
			if seenFiles[key] {
				continue
			}
			seenFiles[key] = true
			if checkMagic(full, "PBDEMS2\x00") != nil {
				continue
			}
			// Avoid selecting a previously converted output (usually not a good
			// schema donor). Converted outputs carry this server-name string in
			// their DEM_FileHeader; user-specified donors are not filtered.
			if strings.Contains(low, ".csgo2.") || strings.HasSuffix(low, ".partial.dem") || isConvertedOutput(full) {
				continue
			}
			found = append(found, donorCandidate{path: full, size: info.Size(), modTime: info.ModTime()})
		}
	}
	sort.Slice(found, func(i, j int) bool {
		if !found[i].modTime.Equal(found[j].modTime) {
			return found[i].modTime.After(found[j].modTime)
		}
		return found[i].path < found[j].path
	})
	return found
}

func isConvertedOutput(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	buf := make([]byte, 64*1024)
	n, _ := f.Read(buf)
	return strings.Contains(string(buf[:n]), "SOURCE:MVM CS:GO Port")
}

func steamRoots() []string {
	roots := make(map[string]bool)
	add := func(p string) {
		if p != "" {
			roots[filepath.Clean(p)] = true
		}
	}
	if p := os.Getenv("STEAM_PATH"); p != "" {
		add(p)
	}
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if p := os.Getenv(env); p != "" {
			add(filepath.Join(p, "Steam"))
		}
	}
	for drive := 'C'; drive <= 'Z'; drive++ {
		d := string(drive) + ":\\"
		add(filepath.Join(d, "Steam"))
		add(filepath.Join(d, "SteamLibrary"))
		add(filepath.Join(d, "Games", "Steam"))
		add(filepath.Join(d, "Games", "SteamLibrary"))
		// Steam does not have to live at the drive root (the common case on
		// secondary drives is "D:\Program Files (x86)\Steam"). Missing these
		// made the GUI's automatic donor lookup fail on such installs.
		add(filepath.Join(d, "Program Files (x86)", "Steam"))
		add(filepath.Join(d, "Program Files", "Steam"))
	}
	var out []string
	for r := range roots {
		if st, err := os.Stat(r); err == nil && st.IsDir() {
			out = append(out, r)
		}
	}
	sort.Strings(out)
	return out
}

// steamLibraryRoots reads the simple "path" "..." lines in Steam's
// libraryfolders.vdf. It deliberately avoids a full VDF dependency.
func steamLibraryRoots(root string) []string {
	raw, err := os.ReadFile(filepath.Join(root, "steamapps", "libraryfolders.vdf"))
	if err != nil {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(strings.ToLower(line), `"path"`) {
			continue
		}
		parts := strings.Split(line, `"`)
		if len(parts) >= 4 {
			p := strings.ReplaceAll(parts[3], `\\`, `\`)
			if st, err := os.Stat(p); err == nil && st.IsDir() {
				out = append(out, p)
			}
		}
	}
	return out
}
