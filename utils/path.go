package utils

import (
	"os"
	"path/filepath"
)

func GetExecutableDir() string {
	// 获取可执行文件路径
	exePath, err := os.Executable()
	if err != nil {
		panic(err)
	}
	// 解析符号链接（处理软链接情况）
	realPath, err := filepath.EvalSymlinks(exePath)
	if err != nil {

		panic(err)
	}
	// 获取目录路径
	execDir := filepath.Dir(realPath)
	return execDir
}
