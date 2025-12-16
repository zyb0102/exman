package service

import (
	"encoding/json"
	"errors"
	"exman/event"
	"exman/model"
	"exman/utils"
	"fmt"
	"os"
	"time"
)

type ServiceManager struct {
	Services        []*model.Service `json:"services"` // 服务列表
	Monitoring      bool             `json:"-"`        // 是否正在监控服务
	ExitMonitorChan chan struct{}    `json:"-"`        // 退出监控的通道
}

func NewServiceManager() *ServiceManager {
	// 使用单例模式确保只有一个ServiceManager实例
	s := &ServiceManager{
		Services:        make([]*model.Service, 0),
		ExitMonitorChan: make(chan struct{}),
	}
	// 加载服务配置文件
	loadServiceConfig(s)
	return s
}

// 服务监控
func (sm *ServiceManager) MonitoringServices() {
	// 对所有服务执行监控
	for _, service := range sm.Services {
		service.Monitoring()
	}
	// 发送服务变更事件通知前端更新
	event.EmitServicesChange()
}

// StartMonitoring 开始服务监控
func (sm *ServiceManager) StartMonitoring() {
	if sm.Monitoring {
		return
	}
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			go sm.MonitoringServices()
		case <-sm.ExitMonitorChan:
			return
		}
	}
}

// StopMonitoring 停止服务监控
func (sm *ServiceManager) StopMonitoring() {
	sm.ExitMonitorChan <- struct{}{}
	sm.Monitoring = false
}

// GetServices 获取服务列表
func (sm *ServiceManager) GetServices() []*model.Service {
	return sm.Services
}

type Service struct {
	Name        string `json:"name"`        // 服务名称
	Description string `json:"description"` // 描述
	Path        string `json:"path"`        // 路径
	Arguments   string `json:"arguments"`   // 启动参数
}

// AddService 添加服务
func (sm *ServiceManager) AddService(service Service) {
	s := model.NewService(service.Name, service.Description, service.Path, service.Arguments)
	sm.Services = append(sm.Services, s)
	saveServiceConfig(sm)
}

// GetService 获取服务
func (sm *ServiceManager) GetService(id string) (*model.Service, error) {
	for _, s := range sm.Services {
		if s.ID == id {
			return s, nil
		}
	}
	return nil, errors.New("服务未找到")
}

// RemoveService 删除服务
func (sm *ServiceManager) RemoveService(id string) {
	for i, s := range sm.Services {
		if s.ID == id {
			s.Stop()
			sm.Services = append(sm.Services[:i], sm.Services[i+1:]...)
			break
		}
	}
	saveServiceConfig(sm)
}

// StartService 启动服务
func (sm *ServiceManager) StartService(id string) error {
	for _, s := range sm.Services {
		if s.ID == id {
			// 启动服务逻辑
			err := s.Start()
			if err != nil {
				return err
			}
			return nil
		}
	}
	return errors.New("服务未找到")
}

// StopService 停止服务
func (sm *ServiceManager) StopService(id string) error {
	for _, s := range sm.Services {
		if s.ID == id {
			// 停止服务逻辑
			err := s.Stop()
			if err != nil {
				return err
			}
			return nil
		}
	}
	return errors.New("服务未找到")
}

// 服务设置自启动
func (sm *ServiceManager) ServiceSetAutoStart(id string, autoStart bool) error {
	for _, s := range sm.Services {
		if s.ID == id {
			s.AutoStart = autoStart
			// 实时保存服务配置
			saveServiceConfig(sm)
			return nil
		}
	}
	return errors.New("服务未找到")
}

// 确保在垃圾回收前停止监控
func (sm *ServiceManager) Close() {
	sm.StopMonitoring()
}

// fileExists 检查文件是否存在
func fileExists(filename string) bool {
	_, err := os.Stat(filename)
	return !os.IsNotExist(err)
}

// 加载服务配置
func loadServiceConfig(manager *ServiceManager) error {
	dir := utils.GetExecutableDir()
	configPath := dir + "/services.json"
	if !fileExists(configPath) {
		return nil
	}

	// 读取配置文件
	data, err := os.ReadFile(configPath)
	if err != nil {
		return err
	}

	// 解析JSON配置
	err = json.Unmarshal(data, manager)
	if err != nil {
		return err
	}
	return nil
}

// 保存服务配置
func saveServiceConfig(manager *ServiceManager) error {
	dir := utils.GetExecutableDir()
	configPath := dir + "/services.json"
	fmt.Println("=========================================================Saving service config to:", configPath)
	data, err := json.MarshalIndent(manager, "", "  ")
	if err != nil {
		fmt.Println("Error marshaling JSON:", err)
		return err
	}
	err = os.WriteFile(configPath, data, 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
		return err
	}
	return nil
}
