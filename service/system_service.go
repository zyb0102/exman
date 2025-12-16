package service

import (
	"errors"
	"exman/utils/fs"
	"fmt"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.org/x/sys/windows/registry"
)

type SystemService struct {
}

func NewSystemService() *SystemService {
	return &SystemService{}
}

type FileFilter struct {
	DisplayName string
	Pattern     string
}

// SelectFile 打开文件选择对话框
func (s *SystemService) SelectFile(title string, filters []FileFilter) (string, error) {
	dialog := application.OpenFileDialog()
	dialog.SetTitle(title)
	for _, filter := range filters {
		dialog.AddFilter(filter.DisplayName, filter.Pattern)
	}
	result, err := dialog.PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	return result, nil
}

// SelectDirectory 打开目录选择对话框
func (s *SystemService) SelectDirectory() (string, error) {
	dialog := application.OpenFileDialog()
	dialog.SetTitle("选择服务目录")
	dialog.CanChooseDirectories(true)
	dialog.CanChooseFiles(false)
	result, err := dialog.PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	return result, nil
}

// SetAutoStart 设置自启动
func (s *SystemService) SetAutoStart(autoStart bool) error {
	exePath, err := fs.GetExecutablePath()
	if err != nil {
		return fmt.Errorf("获取可执行文件路径失败: %w", err)
	}
	if autoStart {
		return addToRegistry("Exman", exePath)
	} else {
		return removeFromRegistry("Exman")
	}
}

func (s *SystemService) CheckAutoStart() (bool, error) {
	exePath, err := fs.GetExecutablePath()
	if err != nil {
		return false, fmt.Errorf("获取可执行文件路径失败: %w", err)
	}
	return checkRegistry("Exman", exePath)
}

func addToRegistry(appName string, exePath string) error {
	runKeyPath := `Software\Microsoft\Windows\CurrentVersion\Run`
	// 2. 打开注册表项（CREATE_NEW_KEY 表示不存在则创建）
	key, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("打开注册表失败: %v", err)
	}
	defer key.Close()
	if err := key.SetStringValue(appName, exePath); err != nil {
		return fmt.Errorf("设置注册表值失败: %v", err)
	}
	return nil
}

// 从注册表移除自启动项
func removeFromRegistry(appName string) error {
	runKeyPath := `Software\Microsoft\Windows\CurrentVersion\Run`
	// 打开注册表项
	key, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("打开注册表失败: %v", err)
	}
	defer key.Close()

	// 删除指定的自启动项
	if err := key.DeleteValue(appName); err != nil {
		if err == registry.ErrNotExist {
			return errors.New("注册表项不存在，无需删除")
		}
		return fmt.Errorf("删除注册表项失败: %v", err)
	}
	return nil
}

func checkRegistry(appName, exePath string) (bool, error) {
	runKeyPath := `Software\Microsoft\Windows\CurrentVersion\Run`
	// 打开当前用户 Run 键
	key, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false, fmt.Errorf("打开注册表失败: %v", err)
	}
	defer key.Close()
	// 查询自启项值
	regPath, _, err := key.GetStringValue(appName)
	if err != nil {
		if err == registry.ErrNotExist {
			return false, nil
		}
		return false, fmt.Errorf("查询注册表值失败: %v", err)
	}

	// 校验路径一致性
	exeAbsPath, _ := filepath.Abs(exePath)
	if regPath == exeAbsPath {
		return true, nil
	}
	return false, errors.New("注册表路径与当前程序路径不一致")
}
