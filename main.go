package main

import (
	"log"
	"os"

	"devbox/internal/devtools"
	"devbox/internal/projectdir"
	"devbox/internal/proxy"
	"devbox/internal/runtimeenv"
	"devbox/internal/shellenv"
	"devbox/internal/systeminfo"
	desktop "devbox/internal/ui"
	"devbox/internal/workspaceterminal"

	"github.com/egoist/mygo"
)

var uvEntriesChanged = mygo.NewEvent[string]("uvEntriesChanged")
var toolEntriesChanged = mygo.NewEvent[devtools.ToolEntriesChange]("toolEntriesChanged")

func main() {
	if handled, err := proxy.HandleSystemRouteCommand(os.Args); handled {
		if err != nil {
			log.Fatal(err)
		}
		return
	}

	proxyService := &proxy.Service{}
	proxyRuntime := proxy.NewRuntime(proxyService)
	toolsService, stopTools := devtools.NewService(proxyRuntime, func(change devtools.ToolEntriesChange) {
		for _, window := range mygo.Windows() {
			_ = toolEntriesChanged.Emit(window, change)
			if change.Tool == "uv" {
				_ = uvEntriesChanged.Emit(window, change.Project)
			}
		}
	})
	systemService := &systeminfo.Service{}
	envService := &runtimeenv.Service{}
	terminalService := &workspaceterminal.Service{}
	shellService := shellenv.NewService(envService)
	mygo.App.OnQuit(func() {
		shellenv.Stop(shellService)
		stopTools()
	})

	guard := newQuitGuard(quitBlocker{
		canCloseWindow: func() bool { return devtools.CanCloseWindow(toolsService) },
		canQuit:        func() bool { return devtools.PrepareQuit(toolsService) },
		onQuitCanceled: func() { devtools.ResumeAfterCanceledQuit(toolsService) },
		title:          "正在安装开发工具",
		message:        "请等待安装结束后再退出。如果系统正在请求授权，请完成或关闭授权窗口。",
	}, quitBlocker{
		canCloseWindow: func() bool { return true },
		canQuit:        func() bool { return shellenv.PrepareQuit(shellService) },
		onQuitCanceled: func() { shellenv.ResumeAfterCanceledQuit(shellService) },
	})
	mygo.App.OnBeforeQuit(guard.beforeQuit)
	mygo.App.OnQuitCanceled(guard.quitCanceled)

	mygo.BindAs("SystemService", systemService)
	mygo.BindAs("EnvironmentService", envService)
	mygo.BindAs("ShellEnvService", shellService)
	mygo.BindAs("ProxyService", proxyService)
	mygo.BindAs("DevToolsService", toolsService)
	mygo.BindAs("ProjectDialog", projectdir.Service{})
	mygo.BindAs("WorkspaceTerminalService", terminalService)

	mygo.App.WhenReady(func() {
		options := mygo.WindowOptions{
			Title:           "devbox",
			Width:           1280,
			Height:          720,
			UseContentSize:  true,
			MinWidth:        480,
			MinHeight:       360,
			BackgroundColor: "light-dark(#f6f7f9, #0f1115)",
			// The frontend: devUrl during `mygo dev`, frontendDist
			// embedded by `mygo build` otherwise (see mygo.config.ts).
			URL: "/",
		}
		if len(os.Args) == 2 && os.Args[1] == "--native-preview" {
			options.Title = "Devbox 原生预览"
			options.URL = ""
			options.Content = desktop.Content(proxyService, systemService, envService, terminalService, toolsService, shellService)
		}
		window := mygo.NewWindow(options)
		window.OnClose(func(event *mygo.CloseEvent) {
			guard.windowClose(window, event)
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
