# Go Twinkle Tray

**English** | [简体中文](./README.zh-CN.md)

A Windows multi-monitor brightness & display power tray controller rewritten in **Go + [MyGo](https://github.com/egoist/mygo)** (inspired by [Twinkle Tray](https://github.com/xanderfrangos/twinkle-tray) and [rusty-twinkle-tray](https://github.com/sidit77/rusty-twinkle-tray)).

Ships as a ~12 MB standalone executable with no Node.js or Electron runtime, calling native Win32, DXVA2, DisplayConfig, and WMI APIs directly.

---

## Screenshots

<table>
  <tr>
    <td align="center"><b>Tray Flyout (Dark)</b></td>
    <td align="center"><b>Tray Flyout (Light)</b></td>
  </tr>
  <tr>
    <td align="center"><img src="./docs/screenshots/flyout_dark.png" width="320" alt="Flyout Dark"/></td>
    <td align="center"><img src="./docs/screenshots/flyout_light.png" width="320" alt="Flyout Light"/></td>
  </tr>
</table>

<p align="center">
  <img src="./docs/screenshots/settings_monitors_dark.png" width="760" alt="Monitor Settings"/><br/>
  <sub>Per-monitor overrides, remapping curves, and brightness profiles</sub>
</p>

<p align="center">
  <img src="./docs/screenshots/settings_hotkeys_dark.png" width="760" alt="Hotkey Settings"/><br/>
  <sub>Global hotkey recorder and custom bindings</sub>
</p>

---

## Features

- **Multiple Brightness Backends**
  - **DDC/CI**: Control external monitor brightness, contrast, volume, input source (HDMI / DP / USB-C / VGA / DVI), and power mode (VCP `0xD6`).
  - **Built-in Panels**: Adjust laptop displays via `\\.\LCD` IOCTL with WMI fallback.
  - **HDR / SDR White Level**: Read HDR state and control the Windows SDR content brightness slider via DisplayConfig (optionally as the primary slider).
  - **Software Gamma Fallback**: Gamma-based dimming for displays without DDC/CI, plus "Extend minimum brightness" below hardware min.
- **Fluent Tray & UI**
  - Auto-adapting light/dark tray icon for the Windows taskbar.
  - Adjust global brightness directly by scrolling the mouse wheel over the tray icon or inside the flyout.
  - Native Fluent flyout & settings window supporting Mica / Acrylic / Solid materials, dark/light themes, and English / Simplified Chinese auto-detection.
  - On-screen brightness OSD overlay.
- **Turn-Off & Input Protection**
  - Turn off displays via Windows `SC_MONITORPOWER`, DDC/CI VCP `0xD6`, or both.
  - Optional mouse-only or full keyboard+mouse input blocking while displays are off to prevent accidental wake-ups (unlock via turn-off hotkey or triple-press `Esc`).
- **Automation & Profiles**
  - NOAA solar calculation for sunrise/sunset (`sunrise+15` / `sunset-30`) and fixed-time brightness rules.
  - Idle auto-dimming (with fullscreen & media-playback skip) and optional idle memory release.
  - Multi-monitor brightness profiles accessible from the flyout bar, tray menu, hotkeys, and CLI.
- **Global Hotkeys, CLI & UDP Control**
  - Graphical hotkey recorder supporting keys like `Ctrl+CapsLock` (with low-level hook fallback) and parameterized actions (set brightness, apply profile, switch input source).
  - Single-instance Named Pipe IPC for fast CLI control.
  - Lightweight UDP remote control server with access-key authentication.

---

## CLI Usage

When a tray instance is running, CLI commands are forwarded over Named Pipe IPC; otherwise, they run offline using saved monitor ordering and overrides:

```powershell
# List detected monitors and current brightness
"Go Twinkle Tray.exe" --list

# Set brightness to 60% for all monitors (or a specific index)
"Go Twinkle Tray.exe" --set 60
"Go Twinkle Tray.exe" --monitor 0 --set 60

# Adjust brightness by delta
"Go Twinkle Tray.exe" --delta -10

# Apply a saved profile (quote names containing spaces)
"Go Twinkle Tray.exe" --profile "Night Mode"

# Turn off displays
"Go Twinkle Tray.exe" --turn-off

# Open settings / start minimized to tray
"Go Twinkle Tray.exe" --settings
"Go Twinkle Tray.exe" --tray
```

---

## UDP Protocol

When enabled (default port `27980`), send plain-text commands (prefixed with `<key> ` if an access key is configured):

```text
set <0-100>       Set brightness for all displays
delta <-100..100> Adjust brightness by delta
off               Turn off displays
on                Wake displays and release input block
```

---

## Building from Source

Requires **Go 1.27+**:

```bash
# Run unit tests and Windows cross-vet
go test -race ./...
GOOS=windows GOARCH=amd64 go vet ./...

# Build Windows executable & installer
go tool mygo build -platform windows/amd64
```

Outputs are generated in `build/windows-amd64/`:
- `Go Twinkle Tray.exe` (portable binary)
- `go-twinkle-tray-setup-1.0.0-amd64.exe` (installer)

---

## Credits

- [Twinkle Tray](https://github.com/xanderfrangos/twinkle-tray)
- [rusty-twinkle-tray](https://github.com/sidit77/rusty-twinkle-tray)
- [MyGo](https://github.com/egoist/mygo)

## License

[MIT](./LICENSE)
