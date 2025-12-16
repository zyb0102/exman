package fs

import (
	"fmt"
	"os"
	"path/filepath"
)

func GetExecutablePath() (string, error) {
	// 1. 获取可执行文件路径（可能是相对路径/符号链接）
	exePath, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("获取可执行文件路径失败: %w", err)
	}

	// 2. 解析为绝对路径（解决符号链接/相对路径问题）
	absExePath, err := filepath.EvalSymlinks(exePath)
	if err != nil {
		return "", fmt.Errorf("解析绝对路径失败: %w", err)
	}

	return absExePath, nil
}
