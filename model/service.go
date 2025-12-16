package model

import (
	"errors"
	"exman/utils"
	"exman/utils/system"
	"os/exec"
	"time"
)

// 服务模型
type Service struct {
	ID          string        `json:"id"`          // 服务ID
	Name        string        `json:"name"`        // 服务名称
	Description string        `json:"description"` // 描述
	Path        string        `json:"path"`        // 路径
	Arguments   string        `json:"arguments"`   // 启动参数
	Status      ServiceStatus `json:"status"`      // 状态，例如：运行中、已停止
	AutoStart   bool          `json:"auto_start"`  // 是否开机自启
	cmd         *exec.Cmd     // 命令
}

type ServiceStatus string

const (
	ServiceStatusRunning ServiceStatus = "running"
	ServiceStatusStopped ServiceStatus = "stopped"
)

func NewService(name string, description string, path string, arguments string) *Service {
	return &Service{
		ID:          utils.GenerateUUID(),
		Name:        name,
		Description: description,
		Path:        path,
		Arguments:   arguments,
		Status:      ServiceStatusStopped,
	}
}

func (s *Service) Start() error {
	cmd, err := system.StartProcess(s.Path, s.Arguments)
	if err != nil {
		return err
	}
	var pid int
	for i := 0; i < 5; i++ {
		pid, err = system.GetProcessByPath(s.Path)
		if err != nil {
			return err
		}
		if pid > 0 {
			break
		}
		<-time.After(time.Second)
	}
	if pid > 0 {
		s.Status = ServiceStatusRunning
		s.cmd = cmd
		return nil
	} else {
		return errors.New("failed to start service")
	}
}
func (s *Service) Stop() error {
	err := system.KillProcessByPath(s.Path, true)
	if err != nil {
		return err
	}
	s.cmd = nil
	s.Status = ServiceStatusStopped
	return nil
}

func (s *Service) IsRunning() bool {
	return s.Status == ServiceStatusRunning
}

// 检查程序运行真实状态
func (s *Service) CheckRealStatus() error {
	if pid, err := system.GetProcessByPath(s.Path); err != nil {
		return err
	} else if pid > 0 {
		s.Status = ServiceStatusRunning
	} else {
		s.Status = ServiceStatusStopped
	}
	return nil
}

// 添加 Monitoring 方法
func (s *Service) Monitoring() {
	// 这里可以添加服务监控逻辑
	// 目前我们只检查真实状态
	s.CheckRealStatus()
}
