//go:build !windows

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func showError(s string) { fmt.Fprintln(os.Stderr, s) }
func pickFile(kind, path string) (string, error) {
	return "", errors.New("文件选择窗口需在 Windows 中运行；可直接粘贴文件路径")
}
func prepareChild(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }
func terminateProcess(c *exec.Cmd) error {
	if c == nil || c.Process == nil {
		return nil
	}
	return syscall.Kill(-c.Process.Pid, syscall.SIGKILL)
}
func openFolder(path string) error {
	if path == "" {
		return errors.New("尚未设置输出文件")
	}
	return exec.Command("xdg-open", filepath.Dir(path)).Start()
}
func openHelp(path string) error { return exec.Command("xdg-open", path).Start() }
func launchApp(url, dir string) (func(), error) {
	profile, e := os.MkdirTemp("", "demo-converter-profile-")
	if e != nil {
		return nil, e
	}
	c := exec.Command("chromium", "--app="+url, "--user-data-dir="+profile, "--no-first-run", "--disable-background-mode", "--window-size=780,750")
	if e = c.Start(); e != nil {
		_ = os.RemoveAll(profile)
		return nil, e
	}
	go c.Wait()
	return func() { _ = c.Process.Kill(); _ = os.RemoveAll(profile) }, nil
}
func launchLegacy(dir string) bool { return false }
