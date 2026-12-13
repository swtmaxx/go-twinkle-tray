# Go Twinkle Tray

[English](./README.md) | **简体中文**

使用 **Go + [MyGo](https://github.com/egoist/mygo)** 重写的 Windows 多显示器亮度与电源托盘控制工具（参考 [Twinkle Tray](https://github.com/xanderfrangos/twinkle-tray) 与 [rusty-twinkle-tray](https://github.com/sidit77/rusty-twinkle-tray)）。

单文件可执行程序（约 12 MB），无需 Node.js / Electron 运行时，直接调用 Win32 / DXVA2 / DisplayConfig / WMI 原生接口。

---

## 界面预览

<table>
  <tr>
    <td align="center"><b>托盘弹出面板（深色）</b></td>
    <td align="center"><b>托盘弹出面板（浅色）</b></td>
  </tr>
  <tr>
    <td align="center"><img src="./docs/screenshots/flyout_dark.png" width="320" alt="Flyout Dark"/></td>
    <td align="center"><img src="./docs/screenshots/flyout_light.png" width="320" alt="Flyout Light"/></td>
  </tr>
</table>

<p align="center">
  <img src="./docs/screenshots/settings_monitors_dark.png" width="760" alt="Monitor Settings"/><br/>
  <sub>显示器设置与亮度预设管理</sub>
</p>

<p align="center">
  <img src="./docs/screenshots/settings_hotkeys_dark.png" width="760" alt="Hotkey Settings"/><br/>
  <sub>全局快捷键录制与自定义绑定</sub>
</p>

---

## 核心特性

- **多种亮度后端支持**
  - **DDC/CI**：支持外接显示器亮度、对比度、音量、输入源（HDMI / DP / USB-C / VGA / DVI）与电源控制（VCP `0xD6`）
  - **内屏亮度**：笔记本内屏优先通过 `\\.\LCD` IOCTL 与 WMI 调节
  - **HDR / SDR 白点**：支持读取 HDR 状态并调节 Windows SDR 内容亮度滑块（DisplayConfig），支持设为主滑块
  - **软件 Gamma 回退**：无硬件 DDC 时回退软件 Gamma 调暗，支持低于硬件最低亮度的「扩展最低亮度」
- **托盘与 Fluent 界面**
  - 托盘图标自动适配 Windows 深色/浅色任务栏
  - 托盘图标上直接滚动鼠标滚轮调节全局亮度
  - 现代 Fluent 风格弹出面板与设置窗口（支持 Mica / Acrylic / 纯色材质、深浅色与中英文自动切换）
  - 屏幕亮度提示 OSD
- **关屏与外设防误触**
  - 支持 Windows 息屏 / DDC/CI 关屏 / 两者同时
  - 可选关屏时屏蔽鼠标或全部键鼠输入，防止误触唤醒屏幕（支持关屏热键或连按 3 次 `Esc` 解锁）
- **自动化与预设**
  - 基于 NOAA 天文算法的日出/日落（`sunrise+15` / `sunset-30`）与定时亮度规则
  - 空闲自动调暗（支持全屏应用/媒体播放跳过）与空闲释放内存
  - 多屏亮度预设（Profiles），支持托盘右键菜单、面板快捷栏、快捷键循环切换与命令行调用
- **全局热键、CLI 与 UDP 远程控制**
  - 图形化快捷键录制器（支持 `Ctrl+CapsLock` 等非字符键与自定义带参绑定：设置固定亮度、应用指定预设、切换输入源）
  - Windows Named Pipe IPC 单实例命令行控制
  - 轻量 UDP 控制服务（支持访问密钥鉴权与局域网控制）

---

## 命令行用法 (CLI)

当主程序已在托盘运行时，CLI 通过 Named Pipe 直接控制主程序；未运行时自动以离线模式执行并按配置映射亮度：

```powershell
# 列出所有已识别显示器及当前亮度
"Go Twinkle Tray.exe" --list

# 设置所有显示器（或指定索引）亮度为 60%
"Go Twinkle Tray.exe" --set 60
"Go Twinkle Tray.exe" --monitor 0 --set 60

# 按步进增减亮度
"Go Twinkle Tray.exe" --delta -10

# 应用指定亮度预设（若名称包含空格请加引号）
"Go Twinkle Tray.exe" --profile "夜间模式"

# 关闭显示器
"Go Twinkle Tray.exe" --turn-off

# 打开设置窗口 / 仅在托盘运行
"Go Twinkle Tray.exe" --settings
"Go Twinkle Tray.exe" --tray
```

---

## UDP 远程控制协议

启用 UDP 服务后（默认端口 `27980`），可发送文本指令（若设置了访问密钥，则以 `<key> ` 作为前缀）：

```text
set <0-100>       设置所有显示器亮度
delta <-100..100> 按步进增减亮度
off               关闭显示器
on                唤醒显示器并解除输入屏蔽
```

---

## 本地构建

环境要求：**Go 1.27+**

```bash
# 运行测试与 Windows 交叉静态检查
go test -race ./...
GOOS=windows GOARCH=amd64 go vet ./...

# 打包 Windows 可执行文件与安装包
go tool mygo build -platform windows/amd64
```

构建产物位于 `build/windows-amd64/`：
- `Go Twinkle Tray.exe`（便携单文件）
- `go-twinkle-tray-setup-1.0.0-amd64.exe`（安装程序）

---

## 致谢

- [Twinkle Tray](https://github.com/xanderfrangos/twinkle-tray)
- [rusty-twinkle-tray](https://github.com/sidit77/rusty-twinkle-tray)
- [MyGo](https://github.com/egoist/mygo)

## License

[MIT](./LICENSE)
