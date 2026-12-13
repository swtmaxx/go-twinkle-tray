package i18n

import (
	"fmt"
	"os"
	"strings"
	"sync/atomic"
)

type Lang string

const (
	LangZH Lang = "zh"
	LangEN Lang = "en"
)

var activeLang atomic.Value

func init() {
	activeLang.Store(LangZH)
}

func SetLanguage(pref string) {
	switch strings.ToLower(strings.TrimSpace(pref)) {
	case "en":
		activeLang.Store(LangEN)
	case "zh":
		activeLang.Store(LangZH)
	default:
		activeLang.Store(detectSystemLang())
	}
}

func Current() Lang {
	if v, ok := activeLang.Load().(Lang); ok {
		return v
	}
	return LangZH
}

func detectEnvLang() Lang {
	for _, k := range []string{"LC_ALL", "LANG", "LANGUAGE"} {
		if v := strings.ToLower(os.Getenv(k)); v != "" {
			if strings.HasPrefix(v, "zh") {
				return LangZH
			}
			if strings.HasPrefix(v, "en") {
				return LangEN
			}
		}
	}
	return LangZH
}

type pair struct {
	zh string
	en string
}

var dict = map[string]pair{
	"app.title":                    {"Go Twinkle Tray", "Go Twinkle Tray"},
	"tray.open_panel":              {"打开亮度面板", "Open brightness panel"},
	"tray.settings":                {"设置", "Settings"},
	"tray.turn_off":                {"关闭显示器", "Turn off displays"},
	"tray.refresh":                 {"刷新显示器", "Refresh displays"},
	"tray.night_light":             {"切换夜间模式", "Toggle Night Light"},
	"tray.exit":                    {"退出", "Exit"},
	"flyout.title":                 {"显示器亮度", "Monitor Brightness"},
	"flyout.link":                  {"联动调节", "Link displays"},
	"flyout.turn_off":              {"关闭屏幕", "Turn off displays"},
	"flyout.refresh":               {"刷新", "Refresh"},
	"flyout.settings":              {"设置", "Settings"},
	"flyout.no_monitors":           {"未检测到可控显示器", "No controllable displays detected"},
	"flyout.brightness":            {"亮度", "Brightness"},
	"flyout.contrast":              {"对比度", "Contrast"},
	"flyout.volume":                {"音量", "Volume"},
	"flyout.input":                 {"输入源", "Input Source"},
	"flyout.power":                 {"电源", "Power"},
	"flyout.hdr":                   {"HDR 已启用", "HDR Enabled"},
	"flyout.sdr_white":             {"SDR 白点", "SDR White"},
	"flyout.software":              {"软件亮度", "Software"},
	"osd.input.unlocked":           {"已恢复外设输入", "Input unlocked"},
	"osd.brightness":               {"亮度", "Brightness"},
	"tab.general":                  {"常规", "General"},
	"tab.monitors":                 {"显示器", "Monitors"},
	"tab.ddc":                      {"DDC/CI 与关屏", "DDC/CI & Power"},
	"tab.automation":               {"自动化", "Automation"},
	"tab.hotkeys":                  {"快捷键", "Hotkeys"},
	"tab.advanced":                 {"高级与网络", "Advanced"},
	"settings.language":            {"界面语言", "Language"},
	"settings.lang.system":         {"跟随系统", "System"},
	"settings.lang.zh":             {"中文", "中文"},
	"settings.lang.en":             {"English", "English"},
	"settings.theme":               {"主题外观", "Theme"},
	"settings.theme.system":        {"跟随系统", "System"},
	"settings.theme.dark":          {"深色", "Dark"},
	"settings.theme.light":         {"浅色", "Light"},
	"settings.autostart":           {"开机自动启动", "Start with Windows"},
	"settings.restore":             {"启动或唤醒后恢复上次亮度", "Restore last brightness on startup/wake"},
	"settings.osd":                 {"显示屏幕亮度提示 (OSD)", "Show on-screen display (OSD)"},
	"settings.kill_idle":           {"空闲时释放后台资源", "Reduce memory when idle"},
	"settings.turnoff.mode":        {"关屏方式", "Turn-off mode"},
	"settings.turnoff.windows":     {"Windows 息屏", "Windows"},
	"settings.turnoff.ddc":         {"DDC/CI 关屏", "DDC/CI"},
	"settings.turnoff.both":        {"两者同时", "Both"},
	"settings.ddc.power_val":       {"DDC 关屏写入值 (VCP 0xD6)", "DDC power-off value (VCP 0xD6)"},
	"settings.blockinput":          {"关屏时屏蔽外设输入", "Block input when displays are turned off"},
	"settings.blockinput.desc":     {"防止误触鼠标或键盘唤醒屏幕。可用关屏快捷键或连按 3 次 Esc 解锁。", "Prevents accidental mouse/keyboard input from waking displays. Unlock via turn-off hotkey or Esc x3."},
	"settings.blockinput.mode":     {"外设屏蔽范围", "Input block scope"},
	"settings.blockinput.all":      {"全部屏蔽（键盘+鼠标）", "All (Keyboard + Mouse)"},
	"settings.blockinput.mouse":    {"仅屏蔽鼠标", "Mouse only"},
	"settings.software_fallback":   {"无 DDC 时自动回退软件亮度 (Gamma)", "Fallback to software Gamma when DDC unavailable"},
	"settings.disable_highlevel":   {"禁用 HighLevel DDC API（仅用底层）", "Disable HighLevel DDC API"},
	"settings.disable_hdr":         {"禁用 HDR / SDR 白点读取", "Disable HDR / SDR white detection"},
	"settings.hotkeys.enable":      {"启用全局快捷键", "Enable global hotkeys"},
	"settings.hotkeys.step":        {"快捷键调节步进 (%)", "Hotkey step (%)"},
	"settings.hotkeys.inc":         {"提高亮度快捷键", "Increase brightness hotkey"},
	"settings.hotkeys.dec":         {"降低亮度快捷键", "Decrease brightness hotkey"},
	"settings.hotkeys.off":         {"关闭显示器快捷键", "Turn off displays hotkey"},
	"settings.scroll.enable":       {"启用托盘图标滚轮调亮度", "Adjust brightness with tray scroll"},
	"settings.scroll.step":         {"滚轮步进 (%)", "Tray scroll step (%)"},
	"settings.scroll.invert":       {"反转滚轮方向", "Invert scroll direction"},
	"settings.auto.enable":         {"启用定时亮度调节", "Enable scheduled brightness"},
	"settings.auto.idle":            {"启用空闲自动调暗", "Enable idle auto-dimming"},
	"settings.auto.idle_fullscreen": {"全屏应用时跳过空闲调暗", "Skip idle dimming in fullscreen apps"},
	"settings.auto.idle_min":        {"空闲触发时间（分钟）", "Idle timeout (minutes)"},
	"settings.auto.idle_pct":       {"空闲目标亮度 (%)", "Idle target brightness (%)"},
	"settings.udp.enable":          {"启用 UDP 远程控制服务", "Enable UDP remote control"},
	"settings.udp.port":            {"UDP 监听端口", "UDP port"},
	"settings.udp.remote":          {"允许局域网远程连接", "Allow LAN connections"},
	"settings.udp.key":             {"UDP 访问密钥", "UDP access key"},
	"settings.monitor.hidden":         {"在面板中隐藏", "Hide from panel"},
	"settings.monitor.software":       {"软件亮度作为主滑块", "Use software brightness as primary"},
	"settings.monitor.sdr_primary":    {"SDR 白点作为主滑块", "Use SDR white level as primary"},
	"settings.monitor.invert":         {"反转滑块方向", "Invert slider"},
	"settings.monitor.min":            {"最低亮度映射 (%)", "Min brightness (%)"},
	"settings.monitor.max":            {"最高亮度映射 (%)", "Max brightness (%)"},
	"settings.monitor.range":          {"亮度输出范围 (%)", "Brightness output range (%)"},
	"settings.monitor.remap":          {"分段映射曲线 (输入:输出)", "Brightness remap breakpoints (in:out)"},
	"settings.monitor.remap_ph":       {"例如 0:10,50:40,100:100", "e.g. 0:10,50:40,100:100"},
	"settings.monitor.move_up":        {"上移显示顺序", "Move monitor up"},
	"settings.monitor.move_down":      {"下移显示顺序", "Move monitor down"},
	"settings.save_ok":                {"设置已保存", "Settings saved"},
	"settings.err.invalid_range":      {"输出范围无效：最低值须小于最高值（0~100）", "Invalid range: min must be less than max (0-100)"},
	"settings.err.invalid_coords":     {"经纬度无效（纬度 -90~90，经度 -180~180）", "Invalid coordinates (lat -90..90, lon -180..180)"},
	"settings.err.invalid_rule":       {"时间格式或亮度无效（如 22:00 / sunset-15，亮度 0~100）", "Invalid rule time or brightness (0-100)"},
	"settings.err.invalid_number":     {"请输入有效的整数范围", "Please enter a valid number within range"},
	"settings.err.invalid_port":       {"UDP 端口须在 1~65535 之间", "UDP port must be between 1 and 65535"},
	"settings.err.hotkey_mod":         {"非功能键请配合 Ctrl / Alt / Shift / Win 使用", "Non-function keys require Ctrl, Alt, Shift, or Win"},
	"profile.displays_count":          {"%d 台显示器", "%d display(s)"},
	"settings.autostart.priority":     {"使用更高的开机启动优先级（需管理员权限）", "Run at startup with high priority (Admin)"},
	"settings.material":               {"弹出面板材质", "Panel material"},
	"settings.material.acrylic":       {"亚克力", "Acrylic"},
	"settings.material.mica":          {"云母", "Mica"},
	"settings.material.solid":         {"纯色", "Solid"},
	"settings.animate":                {"启用原生窗口动画", "Enable native animations"},
	"settings.taskbar_gap":            {"托盘与屏幕边缘间距 (px)", "Tray gap from screen edge (px)"},
	"settings.taskbar_override":       {"手动指定托盘位置", "Override taskbar position"},
	"settings.kill_idle_min":          {"空闲释放阈值（分钟）", "Idle memory release (minutes)"},
	"settings.section.troubleshoot":   {"疑难排查与诊断", "Troubleshooting & Diagnostics"},
	"settings.adv.restart":            {"重启应用", "Restart App"},
	"settings.adv.open_config":        {"打开配置目录", "Open Config Folder"},
	"settings.adv.reset":              {"恢复默认设置", "Reset Defaults"},
	"settings.adv.logging":            {"启用详细日志记录", "Enable diagnostic logging"},
	"settings.adv.console":            {"显示诊断控制台日志", "Show console output"},
	"settings.adv.disable_mouse":      {"禁用面板鼠标滚轮事件", "Disable flyout mouse wheel"},
	"settings.adv.disable_wmi":        {"禁用 WMI / 内屏亮度检测", "Disable WMI internal display"},
	"settings.adv.disable_win32":      {"禁用 Win32 DisplayConfig 检测", "Disable Win32 DisplayConfig"},
	"settings.adv.disable_apple":      {"禁用 Apple Studio Display 支持", "Disable Apple Studio Display"},
	"settings.adv.disable_throttle":   {"禁用硬件写入节流", "Disable hardware write throttling"},
	"settings.adv.disable_refresh":    {"禁用热插拔自动刷新", "Disable auto monitor refresh"},
	"settings.adv.disable_apply":      {"禁用自动重应用亮度", "Disable auto brightness reapply"},
	"settings.monitor.extend_min":     {"扩展最低亮度（低于硬件最低时叠加软件调暗）", "Extend minimum brightness (software gamma below min)"},
	"settings.monitor.normalize":      {"归一化滑块亮度范围", "Normalize slider brightness"},
	"settings.monitor.hide_contrast":  {"隐藏对比度控制", "Hide contrast slider"},
	"settings.monitor.hide_volume":    {"隐藏音量控制", "Hide volume slider"},
	"settings.monitor.hide_input":     {"隐藏输入源切换", "Hide input source buttons"},
	"settings.monitor.link_levels":    {"默认联动调节所有显示器", "Link brightness across all displays"},
	"settings.ddc.vcp_wait":           {"DDC/CI VCP 检测等待时间 (ms)", "DDC/CI VCP wait time (ms)"},
	"settings.auto.idle_media":        {"播放媒体时跳过空闲调暗", "Skip idle dimming when media is playing"},
	"settings.auto.idle_restore":      {"空闲恢复延迟（秒）", "Idle restore delay (seconds)"},
	"settings.auto.hw_restore":        {"硬件恢复延迟（秒）", "Hardware restore delay (seconds)"},
	"settings.auto.wake_restore":      {"睡眠唤醒恢复延迟（秒）", "Wake restore delay (seconds)"},
	"settings.auto.restart_wake":      {"睡眠唤醒后重新枚举并重载", "Restart watchers on wake"},
	"settings.auto.lockscreen":        {"锁屏时禁用亮度调节", "Disable adjustments on lock screen"},
	"settings.auto.lightsensor":       {"启用环境光传感器自动调节", "Enable ambient light sensor"},
	"settings.hotkeys.break_link":     {"使用快捷键时断开多屏联动", "Break linked levels on hotkey"},
	"settings.hotkeys.act.set":        {"设为固定亮度", "Set Brightness"},
	"settings.hotkeys.act.apply_prof": {"应用指定预设", "Apply Profile"},
	"settings.hotkeys.act.input":      {"切换输入源", "Set Input"},
	"settings.hotkeys.arg":            {"参数（亮度值 / 预设名 / 0x11）", "Arg (0-100 / Profile / 0x11)"},
	"settings.scroll.flyout_step":     {"面板内滚轮步进 (%)", "Flyout scroll step (%)"},
	"settings.section.updates":        {"软件更新", "Software Update"},
	"settings.update.current":         {"当前版本", "Current version"},
	"settings.update.check":           {"检查更新", "Check for updates"},
	"settings.update.checking":        {"正在检查更新...", "Checking for updates..."},
	"settings.update.uptodate":        {"已是最新版本", "Up to date"},
	"settings.update.available":       {"发现新版本 v%s", "Update available: v%s"},
	"settings.update.downloading":     {"正在下载安装包...", "Downloading installer..."},
	"settings.update.install":         {"下载并安装更新", "Download & Install"},
	"settings.update.open_release":    {"打开发布页", "Release page"},
	"settings.update.failed":          {"检查失败：%s", "Check failed: %s"},
	"settings.update.dl_failed":       {"下载失败：%s", "Download failed: %s"},
	"settings.adv.skip_reapply":       {"跳过自动恢复的应用进程（逗号分隔）", "Skip reapply for foreground apps (comma-separated)"},
	"settings.adv.skip_reapply_ph":    {"例如 game.exe,obs64.exe", "e.g. game.exe,obs64.exe"},
	"btn.save":                        {"保存", "Save"},
	"btn.add":                         {"添加", "Add"},
	"btn.open_flyout":                 {"快捷面板", "Flyout"},
	"flyout.more":                     {"更多控制", "More controls"},
	"flyout.night_light":              {"夜间模式", "Night Light"},
	"flyout.turn_off_tip":             {"关闭所有显示器", "Turn off all displays"},
	"flyout.refresh_tip":              {"刷新显示器", "Refresh displays"},
	"flyout.settings_tip":             {"打开设置", "Open settings"},
	"flyout.link_tip":                 {"同步调节所有显示器", "Sync all displays"},
	"flyout.no_monitors_sub":          {"请检查显示器连接，或在设置中开启软件亮度回退", "Check display connections or enable software brightness fallback in Settings"},
	"settings.section.appearance":     {"外观与语言", "Appearance & Language"},
	"settings.section.behavior":       {"启动与反馈", "Startup & Feedback"},
	"settings.section.power":          {"关屏行为", "Display Power"},
	"settings.section.inputblock":     {"关屏防误触", "Input Protection"},
	"settings.section.ddc":            {"DDC/CI 兼容性", "DDC/CI Compatibility"},
	"settings.section.schedule":       {"定时与空闲调暗", "Schedule & Idle Dimming"},
	"settings.section.solar":          {"太阳位置与日出日落", "Solar Coordinates (Sunrise / Sunset)"},
	"settings.section.rules":          {"定时亮度规则", "Scheduled Brightness Rules"},
	"settings.section.global_hk":      {"全局快捷键", "Global Hotkeys"},
	"settings.section.custom_hk":      {"自定义快捷键绑定", "Custom Hotkey Bindings"},
	"settings.section.tray_scroll":    {"托盘图标滚轮", "Tray Icon Scroll"},
	"settings.section.udp":            {"UDP 远程控制", "UDP Remote Control"},
	"settings.auto.lat":               {"纬度 (Latitude)", "Latitude"},
	"settings.auto.lon":               {"经度 (Longitude)", "Longitude"},
	"settings.auto.solar_preview":     {"今日参考", "Today"},
	"settings.auto.sunrise":           {"日出", "Sunrise"},
	"settings.auto.sunset":            {"日落", "Sunset"},
	"settings.auto.rule_time":         {"时间或太阳事件 (如 22:00 / sunset-15)", "Time or solar event (e.g. 22:00 / sunset-15)"},
	"settings.auto.rule_pct":          {"目标亮度 (%)", "Target (%)"},
	"settings.hotkeys.desc":           {"点击右侧按钮并按下组合键即可录制，Esc 取消，Backspace 清除", "Click a recorder and press keys (Esc cancels, Backspace clears)"},
	"settings.hotkeys.press":          {"请按快捷键...", "Press keys..."},
	"settings.hotkeys.action":         {"动作", "Action"},
	"settings.hotkeys.target":         {"目标显示器（留空为全部）", "Target display (blank = all)"},
	"settings.hotkeys.target_ph":      {"留空为全部", "All (or name)"},
	"settings.hotkeys.act.up":         {"增加亮度", "Brightness +"},
	"settings.hotkeys.act.down":       {"降低亮度", "Brightness -"},
	"settings.hotkeys.act.off":        {"关闭屏幕", "Turn Off"},
	"settings.hotkeys.act.night":      {"切换夜间模式", "Night Light"},
	"settings.hotkeys.act.profile":    {"切换下一预设", "Next Profile"},
	"settings.monitor.custom_name":    {"自定义显示名称", "Custom display name"},
	"settings.monitor.custom_name_ph": {"留空使用默认名称", "Leave blank for default"},
	"settings.monitors.count":         {"已识别 %d 台显示器", "%d display(s) detected"},
	"profile.title":                   {"亮度预设", "Profiles"},
	"profile.name_ph":                 {"输入预设名称（如：办公 / 夜间）", "Profile name (e.g. Work / Night)"},
	"profile.capture":                 {"保存当前亮度为预设", "Save current as profile"},
	"profile.apply":                   {"应用", "Apply"},
	"profile.delete":                  {"删除", "Delete"},
	"profile.empty":                   {"暂无已保存的预设", "No profiles saved yet"},
}

func T(key string) string {
	p, ok := dict[key]
	if !ok {
		return key
	}
	if Current() == LangEN {
		return p.en
	}
	return p.zh
}

func Tf(key string, args ...any) string {
	return fmt.Sprintf(T(key), args...)
}
