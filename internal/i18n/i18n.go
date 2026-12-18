package i18n

import "syscall"

type Lang string

const (
	EN Lang = "en"
	ZH Lang = "zh"
)

type Strings struct {
	WindowTitle       string
	GroupDevice       string
	ConnectedDevice   string
	BtnRefresh         string
	BtnPair            string
	BtnDevMode         string
	BtnInstallDriver   string
	BtnLangSwitch     string
	DriverStatusOK    string
	DriverStatusStop  string
	DriverStatusMiss  string
	DriverConfirmTitle string
	DriverConfirmMsg  string
	DriverDoneTitle   string
	DriverDoneMsg     string
	DriverFailTitle    string
	DriverFailPrefix   string
	LogDevModeStart    string
	DevModeOKTitle     string
	DevModeOKMsg       string
	DevModeFailTitle   string
	DevModeFailPrefix  string
	GroupIPA           string
	NoIPASelected     string
	BtnChooseIPA      string
	IPAMetaEmpty      string
	BtnInstall        string
	GroupLog          string
	BtnClearLog       string
	LogReadyTools     string
	LogScanning       string
	LogScanFailed     string
	LogFoundDevices   string
	LogNoDevices      string
	TitleWarning      string
	MsgSelectDevice   string
	MsgSelectIPA      string
	LogPairing        string
	TitlePairSuccess  string
	TitlePairWarning  string
	DialogChooseIPA   string
	DialogFilterIPA   string
	IPAParseFail      string
	LogIPAParseWarn   string
	IPAMetaFmt        string
	LogIPALoaded      string
	LogInstallStart   string
	TitleInstallOK    string
	TitleInstallFail  string
	TitleInitFail     string
	TitleWindowFail   string
	Unknown           string
	PairOKDefault     string
	PairFailDefault   string
	InstallOKDefault  string
	InstallFailPrefix string
}

var enStrings = Strings{
	WindowTitle:       "libimobiledevice GUI — iPhone IPA Installer",
	GroupDevice:       "1. Connected iPhone",
	ConnectedDevice:   "Device:",
	BtnRefresh:         "Refresh",
	BtnPair:            "Pair / Trust",
	BtnDevMode:         "Reveal Dev Mode",
	BtnInstallDriver:   "Install Apple Drivers",
	BtnLangSwitch:     "中文",
	DriverStatusOK:    "Apple Mobile Device Service: Running",
	DriverStatusStop:  "Apple Mobile Device Service: Installed (Stopped)",
	DriverStatusMiss:  "Apple Mobile Device Service: Not Detected (Click 'Install Apple Drivers' if iPhone isn't recognized)",
	DriverConfirmTitle: "Install Apple Drivers",
	DriverConfirmMsg:  "This will download AppleMobileDeviceSupport64.msi (from Apple iTunes) and official Apple USB/Ethernet drivers (from Microsoft Update Catalog), then request Administrator permission (UAC) to install them.\n\nContinue?",
	DriverDoneTitle:   "Drivers Installed",
	DriverDoneMsg:     "Apple Mobile Device Support and USB/Ethernet drivers have been installed. Replug your iPhone if it is not detected yet.",
	DriverFailTitle:    "Driver Installation Failed",
	DriverFailPrefix:   "Driver installation failed: ",
	LogDevModeStart:    "[DevMode] Sending RevealDeveloperMode request to %s ...",
	DevModeOKTitle:     "Developer Mode Revealed",
	DevModeOKMsg:       "Success! Please open Settings -> Privacy & Security -> Developer Mode on your iPhone (reopen Settings if it was already open).",
	DevModeFailTitle:   "Reveal Developer Mode Failed",
	DevModeFailPrefix:  "Failed to reveal Developer Mode: ",
	GroupIPA:           "2. Select & Install IPA",
	NoIPASelected:     "No .ipa file selected",
	BtnChooseIPA:      "Browse IPA...",
	IPAMetaEmpty:      "App Info: -",
	BtnInstall:        "Install IPA",
	GroupLog:          "3. Output Log",
	BtnClearLog:       "Clear Log",
	LogReadyTools:     "[Ready] Embedded libimobiledevice tools: ",
	LogScanning:       "[Device] Scanning for connected iPhones...",
	LogScanFailed:     "[Error] Failed to scan devices: ",
	LogFoundDevices:   "[Device] Found %d device(s).",
	LogNoDevices:      "[Device] No iPhone detected. Make sure USB is connected and Apple Mobile Device Support (iTunes / Apple Devices) is installed.",
	TitleWarning:      "Notice",
	MsgSelectDevice:   "Please connect and select an iPhone first.",
	MsgSelectIPA:      "Please select an .ipa file first.",
	LogPairing:        "[Pair] Pairing device %s ...",
	TitlePairSuccess:  "Pairing Succeeded",
	TitlePairWarning:  "Pairing Notice",
	DialogChooseIPA:   "Select an IPA file to install",
	DialogFilterIPA:   "iOS App Package (*.ipa)|*.ipa|All Files (*.*)|*.*",
	IPAParseFail:      "Failed to parse Info.plist (you can still try installing): ",
	LogIPAParseWarn:   "[Warning] Failed to parse IPA Info.plist: ",
	IPAMetaFmt:        "App: %s  |  Bundle ID: %s  |  Version: %s  |  Size: %.2f MB",
	LogIPALoaded:      "[IPA] Loaded: ",
	LogInstallStart:   "[Install] Installing %s to %s ...",
	TitleInstallOK:    "Installation Succeeded",
	TitleInstallFail:  "Installation Failed",
	TitleInitFail:     "Initialization Failed",
	TitleWindowFail:   "Window Creation Failed",
	Unknown:           "Unknown",
	PairOKDefault:     "Device paired successfully.",
	PairFailDefault:   "Pairing failed. Please tap 'Trust This Computer' on your iPhone and try again.",
	InstallOKDefault:  "IPA installed successfully.",
	InstallFailPrefix: "Install failed: ",
}

var zhStrings = Strings{
	WindowTitle:       "libimobiledevice GUI — iPhone IPA 安装工具",
	GroupDevice:       "1. 连接 iPhone 设备",
	ConnectedDevice:   "已连接设备:",
	BtnRefresh:         "刷新设备",
	BtnPair:            "配对/信任",
	BtnDevMode:         "显示开发者模式",
	BtnInstallDriver:   "安装 Apple 驱动",
	BtnLangSwitch:     "English",
	DriverStatusOK:    "Apple 驱动服务 (Apple Mobile Device Service): 运行中",
	DriverStatusStop:  "Apple 驱动服务: 已安装（未启动）",
	DriverStatusMiss:  "未检测到 Apple 驱动服务（如无法识别 iPhone，可点击「安装 Apple 驱动」一键安装）",
	DriverConfirmTitle: "安装 Apple 驱动",
	DriverConfirmMsg:  "将直接从苹果与微软官方国内 CDN 多线程下载并安装 AppleMobileDeviceSupport64.msi 及 Apple USB/共享网络驱动（不依赖 GitHub，不安装完整 iTunes）。\n\n安装阶段会弹出一次管理员权限（UAC）确认，是否继续？",
	DriverDoneTitle:   "驱动安装完成",
	DriverDoneMsg:     "Apple Mobile Device Support 与官方 USB/共享网络驱动已安装完成。如仍未识别，可重新拔插 iPhone 或重启电脑。",
	DriverFailTitle:    "驱动安装失败",
	DriverFailPrefix:   "驱动安装失败: ",
	LogDevModeStart:    "[开发者模式] 正在向 %s 发送显示开发者模式指令...",
	DevModeOKTitle:     "已触发显示开发者模式",
	DevModeOKMsg:       "发送成功！请在 iPhone 上打开「设置 → 隐私与安全性 → 开发者模式」查看开关（若设置已在后台打开，请划掉重进）。",
	DevModeFailTitle:   "显示开发者模式失败",
	DevModeFailPrefix:  "触发失败: ",
	GroupIPA:           "2. 选择并安装 IPA",
	NoIPASelected:     "尚未选择 .ipa 文件",
	BtnChooseIPA:      "选择 IPA...",
	IPAMetaEmpty:      "应用信息: -",
	BtnInstall:        "安装 IPA",
	GroupLog:          "3. 运行日志",
	BtnClearLog:       "清空日志",
	LogReadyTools:     "[就绪] 内置 libimobiledevice 工具目录: ",
	LogScanning:       "[设备] 正在扫描已连接的 iPhone...",
	LogScanFailed:     "[错误] 扫描设备失败: ",
	LogFoundDevices:   "[设备] 检测到 %d 台设备。",
	LogNoDevices:      "[设备] 未检测到 iPhone。请确认 USB 已连接且已安装 Apple Mobile Device Support (iTunes / Apple Devices)。",
	TitleWarning:      "提示",
	MsgSelectDevice:   "请先连接并选择一台 iPhone 设备。",
	MsgSelectIPA:      "请先选择一个 .ipa 文件。",
	LogPairing:        "[配对] 正在配对设备 %s ...",
	TitlePairSuccess:  "配对成功",
	TitlePairWarning:  "配对提示",
	DialogChooseIPA:   "选择要安装的 IPA 文件",
	DialogFilterIPA:   "iOS 应用包 (*.ipa)|*.ipa|所有文件 (*.*)|*.*",
	IPAParseFail:      "应用信息解析失败（仍可尝试安装）: ",
	LogIPAParseWarn:   "[警告] 解析 IPA Info.plist 失败: ",
	IPAMetaFmt:        "应用名称: %s  |  Bundle ID: %s  |  版本: %s  |  大小: %.2f MB",
	LogIPALoaded:      "[IPA] 已加载: ",
	LogInstallStart:   "[安装] 开始安装 %s 到 %s ...",
	TitleInstallOK:    "安装成功",
	TitleInstallFail:  "安装失败",
	TitleInitFail:     "初始化失败",
	TitleWindowFail:   "窗口创建失败",
	Unknown:           "未知",
	PairOKDefault:     "配对成功。",
	PairFailDefault:   "配对失败，请在 iPhone 上点击“信任此电脑”后重试。",
	InstallOKDefault:  "IPA 安装完成。",
	InstallFailPrefix: "安装失败: ",
}

func DetectSystemLang() Lang {
	k32 := syscall.NewLazyDLL("kernel32.dll")
	proc := k32.NewProc("GetUserDefaultUILanguage")
	if err := proc.Find(); err != nil {
		return EN
	}
	r, _, _ := proc.Call()
	// Primary language ID is lower 10 bits; 0x04 is LANG_CHINESE
	if (r & 0x3ff) == 0x04 {
		return ZH
	}
	return EN
}

func Get(lang Lang) Strings {
	if lang == ZH {
		return zhStrings
	}
	return enStrings
}
