# ExMan 服务管理面板

ExMan 是一个基于 Wails3 框架开发的 Windows 桌面应用程序，专为简化本地服务管理而设计。通过直观的图形界面，用户可以轻松添加、启动、停止、重启和删除 Windows 服务。

## 技术栈

- **后端**: Go 1.24.0 + Wails3
- **前端**: Vue3 + TDesign Vue Next 组件库 + Vite
- **系统交互**: PowerShell 脚本
- **进程管理**: Windows API

## 功能特性

### 服务管理
- 查看所有已配置服务的实时状态
- 单个服务控制：启动、停止、重启
- 批量操作：全部启动、全部停止、全部重启
- 添加新服务（支持设置启动参数）
- 删除现有服务

### 界面特性
- 现代化的用户界面设计
- 实时服务状态监控（每5秒自动刷新）
- 响应式布局适配不同屏幕尺寸
- 直观的操作反馈和错误提示

### 系统集成
- 通过 PowerShell 安全管理系统进程
- 图形化文件选择对话框
- 服务配置自动持久化存储
- 支持固定窗口尺寸，防止意外调整

## 安装与运行

### 环境要求

- Windows 7 或更高版本
- Go 1.24.0 或更高版本
- Node.js 16 或更高版本
- Wails3 CLI 工具

### 安装步骤

1. 克隆项目代码：
   ```bash
   git clone <repository-url>
   cd ExMan
   ```

2. 安装前端依赖：
   ```bash
   cd frontend
   npm install
   cd ..
   ```

3. 运行开发模式：
   ```bash
   wails3 dev
   ```

4. 构建生产版本：
   ```bash
   wails3 build
   ```

### 运行说明

- 开发模式：使用 `wails3 dev` 命令启动开发服务器，支持热重载
- 生产模式：构建后的可执行文件位于 `build/bin` 目录

## 开发指南

### 项目结构

```
ExMan/
├── main.go                 # 应用入口点
├── service/                # 服务管理层
│   ├── service_manager.go  # 服务管理器实现
│   └── system_service.go   # 系统服务（文件选择等）
├── model/                  # 数据模型
│   └── service.go          # 服务模型定义
├── event/                  # 事件处理
│   └── event.go
├── utils/                  # 工具函数
│   ├── path.go             # 路径处理
│   ├── uuid.go             # UUID生成
│   └── system/             # 系统级操作
│       └── process.go      # 进程管理
└── frontend/               # 前端代码
    ├── src/
    │   └── App.vue         # 主页面组件
    └── package.json        # 前端依赖配置
```

### 开发流程

1. 修改前端代码：在 `frontend/src/` 目录下修改 Vue 组件
2. 修改后端代码：直接编辑 `.go` 文件
3. 实时预览：运行 `wails3 dev` 命令启动开发服务器
4. 构建发布：运行 `wails3 build` 命令生成生产版本

### 代码规范

- Go 代码遵循标准 Go 语言规范
- Vue 代码使用 Composition API 风格
- 组件命名采用 PascalCase
- 变量命名采用 camelCase

## 核心组件

### 后端结构
- `main.go`: 应用程序入口点
- `service/`: 服务管理层
  - `service_manager.go`: 服务管理核心逻辑
  - `system_service.go`: 系统级功能（如文件选择）
- `model/`: 数据模型定义
- `event/`: 事件处理机制
- `utils/`: 工具函数集合
  - `path.go`: 路径处理
  - `uuid.go`: UUID 生成
  - `system/process.go`: 进程管理

### 前端结构
- `App.vue`: 主界面组件
- TDesign Vue Next: UI 组件库
- Vue3 Composition API: 状态管理

## 项目特点

1. **跨平台兼容性**: 基于 Wails3 框架，实现前后端一体化开发
2. **实时监控**: 定时检查服务状态确保信息准确性
3. **安全操作**: 通过 PowerShell 安全地管理系统进程
4. **配置持久化**: 自动保存和加载服务配置到本地 JSON 文件
5. **用户友好**: 直观的操作界面和清晰的状态反馈

## 适用场景

- 开发人员本地服务管理
- 系统管理员日常维护工具
- 需要频繁启停服务的工作流程
- Windows 环境下的服务监控需求