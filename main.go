package main

import (
	// embed 把托盘图标打包进二进制，运行时不再依赖外部文件。
	_ "embed"
	// log 用于打印启动错误。
	"log"
	// time 用于把弹菜单的动作推迟一点（原因见下方的注释）。
	"time"

	// application 提供 Wails v3 的应用、菜单与托盘能力。
	"github.com/wailsapp/wails/v3/pkg/application"
)

// trayLabelPrefix 是托盘文字的前缀：界面上始终带着框架名，一眼能认出这是 Wails 的 demo。
const trayLabelPrefix = "Wails · "

// trayIcon 是 44×44 的黑色三横杠图片。
// macOS 上它会被当作「模板图」：系统按深浅色自动把它渲染成白色或黑色。
//
//go:embed assets/tray.png
var trayIcon []byte

func main() {
	// 这个 demo 没有窗口，只活在菜单栏里。
	app := application.New(application.Options{
		Name:        "Wails 托盘菜单演示",
		Description: "左键和右键弹出不同的菜单",
		Mac: application.MacOptions{
			// Accessory：不出现在 Dock 里，也不抢焦点，典型的后台工具形态。
			ActivationPolicy: application.ActivationPolicyAccessory,
		},
	})

	// 创建托盘图标，并给它一个初始标题。
	tray := app.SystemTray.New()
	tray.SetTemplateIcon(trayIcon)
	tray.SetLabel(trayLabelPrefix + "托盘")

	// 两个菜单分别是左键和右键要弹的内容。
	leftMenu := buildLeftMenu(tray)
	rightMenu := buildRightMenu(app, tray)

	// 关键点：单击回调里先换成对应菜单，再打开它；右键同理。
	// 不设回调时 Wails 只会对两种点击弹同一个菜单，想区分左右键就必须自己接管。
	//
	// 这里用 time.AfterFunc 延迟 200ms，而不是直接 tray.OpenMenu()：
	// 直接调用时菜单会在同一次点击的抬起事件里被立刻关掉，表现为「闪一下就没」。
	// AfterFunc 是非阻塞的，不会卡住主线程，这也是它比 time.Sleep 可靠的原因。
	tray.OnClick(func() {
		tray.SetMenu(leftMenu)
		time.AfterFunc(200*time.Millisecond, tray.OpenMenu)
	})
	tray.OnRightClick(func() {
		tray.SetMenu(rightMenu)
		time.AfterFunc(200*time.Millisecond, tray.OpenMenu)
	})

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// buildLeftMenu 左键菜单：三个切换托盘标题的选项。
func buildLeftMenu(tray *application.SystemTray) *application.Menu {
	menu := application.NewMenu()

	// 每项点击后改托盘标题，这样能直接看到「哪个菜单被点了」。
	menu.Add("左键 · 今天").OnClick(func(*application.Context) {
		tray.SetLabel(trayLabelPrefix + "今天")
	})
	menu.Add("左键 · 明天").OnClick(func(*application.Context) {
		tray.SetLabel(trayLabelPrefix + "明天")
	})
	// 分隔线把「选项」和「收尾动作」分开。
	menu.AddSeparator()
	menu.Add("左键 · 清空标题").OnClick(func(*application.Context) {
		// 清空标题时仍保留框架名，方便对照是哪个框架的 demo。
		tray.SetLabel("Wails")
	})

	return menu
}

// buildRightMenu 右键菜单：打开文档、关于、退出。
func buildRightMenu(app *application.App, tray *application.SystemTray) *application.Menu {
	menu := application.NewMenu()

	// 用系统浏览器打开 Wails 文档。
	menu.Add("Wails 文档").OnClick(func(*application.Context) {
		_ = app.Browser.OpenURL("https://v3.wails.io")
	})
	// 原生信息框：没有窗口时也能弹。
	menu.Add("关于").OnClick(func(*application.Context) {
		app.Dialog.Info().
			SetTitle("托盘菜单演示").
			SetMessage("左键弹一个菜单，右键弹另一个菜单。").
			Show()
	})
	menu.AddSeparator()
	// 托盘应用没有窗口可关，退出必须显式调用 Quit。
	menu.Add("退出").OnClick(func(*application.Context) {
		app.Quit()
	})

	return menu
}