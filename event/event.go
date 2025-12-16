package event

import (
	"github.com/wailsapp/wails/v3/pkg/application"
)

var app *application.App

// EventRegister registers the event with the application
func EventRegister() {
	application.RegisterEvent[string]("OnServicesChange") // Register the event with the application
}

func EventInit(application *application.App) {
	app = application

}

func EmitServicesChange() {
	app.Event.Emit("OnServicesChange", "")
}
