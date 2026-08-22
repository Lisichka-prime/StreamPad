package main

import (
	"github.com/Lisichka-prime/StreamPad/internal/api"
	"github.com/Lisichka-prime/StreamPad/internal/process"

	"github.com/labstack/echo/v4"
)

func main() {

	e := echo.New()

	manager := process.NewManager()
	manager.Start()

	handler := api.NewProcessHandler(manager)

	e.GET("/api/processes", handler.GetProcesses)
	e.GET("/api/applications", handler.GetApplications)
	e.POST("/api/process/:pid/minimize", handler.Minimize)
	e.POST("/api/process/:pid/restore", handler.Restore)
	e.POST("/api/process/:pid/close", handler.Close)
	e.POST("/api/process/:pid/focus", handler.Focus)
	e.Static("/assets", "../../frontend/dist/assets")

	e.File("/", "../../frontend/dist/index.html")

	e.Logger.Fatal(e.Start("0.0.0.0:8080"))

}
