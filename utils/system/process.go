package system

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// 检查程序是否运行(通过具体路径)
func GetProcessByPath(exePath string) (pid int, err error) {
	// 路径/转\\
	exePath = strings.Replace(exePath, "/", "\\", -1)
	psCmd := fmt.Sprintf(`
		Get-Process |
		Where-Object { $_.Path -eq '%s' } | 
		Select-Object Id | 
		ForEach-Object { "$($_.Id)" }
	`, exePath)
	cmd := exec.Command("powershell",
		"-NoProfile",
		"-NonInteractive",
		"-Command",
		psCmd,
	)
	// 隐藏PowerShell命令行窗口（GUI程序必备）
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
	// 捕获标准输出和错误输出
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	// 执行命令
	err = cmd.Run()
	if err != nil {
		return 0, fmt.Errorf("命令执行失败: %v, 错误信息: %s", err, strings.TrimSpace(stderr.String()))
	}
	// 解析输出结果
	pidStr := strings.TrimSpace(stdout.String())
	if pidStr != "" {
		pid, err = strconv.Atoi(pidStr)
		if err != nil {
			return 0, fmt.Errorf("PID转换失败: %v", err)
		}
		return pid, nil
	}
	return 0, nil
}

// 根据PID停止进程
func KillProcessByPID(pid int, force bool) error {
	// 构建 taskkill 命令：/PID 指定PID，/F 强制停止
	args := []string{"/PID", strconv.Itoa(pid)}
	if force {
		args = append(args, "/F")
	}
	cmd := exec.Command("taskkill", args...)

	// 隐藏命令行窗口
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}

	// 捕获错误输出（便于排查停止失败原因）
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	// 执行停止命令
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("停止失败: %v, 错误详情: %s", err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

// 根据路径停止进程
func KillProcessByPath(exePath string, force bool) error {
	// 第一步：查询路径对应的进程信息（复用之前的 QueryProcessByPath）
	pid, err := GetProcessByPath(exePath)
	if err != nil {
		return fmt.Errorf("查询进程失败: %v", err)
	}
	if pid == 0 {
		return fmt.Errorf("路径=%s 的进程未运行", exePath)
	}
	// 第二步：按 PID 停止进程
	return KillProcessByPID(pid, force)
}

// 启动程序（指定路径和参数）
func StartProcess(exePath string, args string) (*exec.Cmd, error) {
	dir := filepath.Dir(exePath)
	cmd := exec.Command(exePath, args)
	cmd.Dir = dir
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	return cmd, nil
}
