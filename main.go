// AirLink 是 Windows 上的纯局域网投屏接收器。
package main

import (
	"airlink/internal/brand"
	"airlink/internal/desktop"
	"airlink/internal/diagnostic"
	"airlink/internal/kit"
	"bytes"
	"github.com/egoist/mygo"
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
)

func main() {
	mygo.App.SetName(brand.Name)
	mygo.App.SetVersion(desktop.Version)
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	var win *mygo.Window
	mygo.App.OnSecondInstance(func(_ []string, _ string) {
		if win != nil {
			win.Restore()
			win.Focus()
		}
	})
	base, e := os.UserCacheDir()
	var root string
	if e == nil {
		root, e = kit.Prepare(base)
	}
	var app *desktop.Desktop
	if e == nil {
		diagnostic.Start(filepath.Join(base, "AirLink"))
		diagnostic.Event("START")
		defer diagnostic.Event("CLOSE")
		app = desktop.Launch(root)
		defer app.Close()
	} else {
		app = desktop.Unavailable()
	}
	mygo.App.WhenReady(func() {
		win = app.NewWindow(brand.WindowTitle)
		_ = win.SetIcon(desktop.LogoPNG())
	})
	if err := mygo.App.Run(); err != nil {
		message := bytes.ReplaceAll([]byte(err.Error()), []byte{0}, nil)
		windows.MessageBox(0, windows.StringToUTF16Ptr("窗口启动失败\n"+string(message)), windows.StringToUTF16Ptr("AirLink"), 0x10)
	}
}
