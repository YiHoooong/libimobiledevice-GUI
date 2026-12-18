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
	BtnRefresh        string
	BtnPair           string
	BtnLangSwitch     string
	GroupIPA          string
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
	BtnRefresh:        "Refresh",
	BtnPair:           "Pair / Trust",
	BtnLangSwitch:     "中文",
	GroupIPA:          "2. Select & Install IPA",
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
	BtnRefresh:        "刷新设备",
	BtnPair:           "配对/信任",
	BtnLangSwitch:     "English",
	GroupIPA:          "2. 选择并安装 IPA",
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
