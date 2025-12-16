package main

import (
	"embed"
	_ "embed"
	"exman/event"
	"exman/service"
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// 注册事件
	event.EventRegister()
	// 初始化服务
	serviceManager := service.NewServiceManager()
	systemService := service.NewSystemService()
	// Create a new Wails application by providing the necessary options.
	// Variables 'Name' and 'Description' are for application metadata.
	// 'Assets' configures the asset server with the 'FS' variable pointing to the frontend files.
	// 'Bind' is a list of Go struct instances. The frontend has access to the methods of these instances.
	// 'Mac' options tailor the application when running an macOS.
	app := application.New(application.Options{
		Name:        "ExMan",
		Description: "ExMan服务管理面板",
		Services: []application.Service{
			application.NewService(systemService),
			application.NewService(serviceManager),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})
	// init event
	event.EventInit(app)

	// Create a new window with the necessary options.
	// 'Title' is the title of the window.
	// 'Mac' options tailor the window when running on macOS.
	// 'BackgroundColour' is the background colour of the window.
	// 'URL' is the URL that will be loaded into the webview.
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:         "ExMan",
		Width:         1000,
		Height:        750,
		DisableResize: false, // 禁止调整窗口大小
		// MinWidth:      1000,  // 设置最小宽度
		// MinHeight:     750,   // 设置最小高度
		// MaxWidth:      1000,  // 设置最大宽度
		// MaxHeight:     750,   // 设置最大高度
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(255, 255, 255),
		URL:              "/",
	})
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		cancelBtn := application.Button{Label: "No", IsCancel: true}
		cancelBtn.OnClick(func() {
			e.Cancel()
		})
		dialog := application.QuestionDialog().
			SetTitle("关闭窗口").
			SetMessage("确定要关闭此窗口吗？").
			AddButtons([]*application.Button{&cancelBtn}).SetIcon(app.Config().Icon).
			AttachToWindow(window)
		dialog.Show()
	})
	// Run the application. This blocks until the application has been exited.
	err := app.Run()

	// If an error occurred while running the application, log it and exit.
	if err != nil {
		log.Fatal(err)
	}
}
