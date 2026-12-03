## 简介

一个只有菜单栏图标、没有窗口的 Wails v3 应用：**左键点托盘图标弹出一个菜单，右键点弹出另一个菜单**。

## 快速开始

### 环境要求

- Go 1.26+
- macOS（托盘 API 在 macOS 上最完整）

### 运行

```bash
go run .
```

也可以：

```bash
pnpm start
```

启动后看菜单栏右侧，会多出一个「三横杠」图标加文字「Wails · 托盘」。

左键点它，弹出「左键 · 今天 / 左键 · 明天 / — / 左键 · 清空标题」，点前三项会改托盘旁边的文字，前缀「Wails · 」一直保留，只有点「清空标题」时才剩一个「Wails」。

右键点它，弹出「Wails 文档 / 关于 / — / 退出」。

## 注意事项

- 这是纯托盘应用，没有窗口，也不在 Dock 里出现（`ActivationPolicyAccessory`）。关掉它的唯一方式是右键菜单里的「退出」，或者 `pkill -x go-wails3-tray-left-right-menu-demo`。
- 想改左右键的配合方式，改 `main.go` 里 `tray.OnClick` 与 `tray.OnRightClick` 两个回调即可。
- 托盘图标是 44×44 的纯黑 PNG，用 `SetTemplateIcon` 设置。macOS 会把它当模板图，按系统深浅色自动反白，所以图标本身必须是单色带透明通道。
- 在 macOS 上调试时，播放中/录音中的其他应用会让菜单栏图标位置左右移动，用截图坐标点图标容易点空，最好肉眼确认位置。

## 教程

### 1. 背景：Wails 的托盘为什么必须自己接管点击

Wails v3 的 `SystemTray` 有一份「智能默认行为」：如果没有设置任何点击回调，它会缓存一份菜单，左键和右键都弹这同一份。

想要左右键弹不同菜单，就不能依赖默认行为，而是：

1. `OnClick` 里把左键菜单 `SetMenu` 上去
2. `OnRightClick` 里把右键菜单 `SetMenu` 上去
3. 各自再调一次 `OpenMenu()`

`SetMenu` 只是换掉缓存，不会自己弹；`OpenMenu` 才是真正弹出。

### 2. 为什么延迟 200ms

一开始直接在回调里 `OpenMenu()`，结果是菜单「闪一下就没」——因为 `OpenMenu` 在 macOS 上是通过合成一次鼠标按下事件来进入原生菜单跟踪的，而此刻真实点击的「抬起」事件还没到，抬起一到就把刚弹出来的菜单关掉了。

解决办法是把弹出动作推迟到这次点击彻底结束之后：

```go
tray.OnClick(func() {
	tray.SetMenu(leftMenu)
	time.AfterFunc(200*time.Millisecond, tray.OpenMenu)
})
```

必须是 `time.AfterFunc` 这种非阻塞延迟。换成 `time.Sleep` 会阻塞主线程，界面事件循环停住，菜单同样弹不出来。

### 3. 没有窗口的应用怎么创建

```go
app := application.New(application.Options{
	Name: "托盘菜单演示",
	Mac: application.MacOptions{
		ActivationPolicy: application.ActivationPolicyAccessory,
	},
})
```

`ActivationPolicyAccessory` 让进程以「辅助应用」身份运行：不进 Dock、不抢焦点，适合纯菜单栏工具。不设它的话，进程会被当成普通 App，Dock 里会出现一个孤零零的图标。

另外这个 demo 没有调用 `app.Window.New()`，所以整个应用只有托盘这一处界面。

### 4. 菜单项是怎么做的

```go
menu := application.NewMenu()
menu.Add("左键 · 今天").OnClick(func(*application.Context) {
	tray.SetLabel("今天")
})
menu.AddSeparator()
```

`Add` 返回 `*MenuItem`，链式 `OnClick` 挂回调；`AddSeparator()` 插分隔线。左键菜单的每一项都在改 `tray.SetLabel`，这样点完立刻能看到效果——托盘文字从「Wails · 托盘」变成「Wails · 今天」。

右键菜单里演示了另外两种常见动作：`app.Browser.OpenURL` 打开文档，`app.Dialog.Info()` 弹原生对话框，以及用 `app.Quit()` 退出进程。