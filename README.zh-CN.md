# libimobiledevice-GUI

<p align="center">
  <a href="README.md">English</a> | <b>简体中文</b>
</p>

基于 [libimobiledevice](https://github.com/libimobiledevice/libimobiledevice) 与 [ideviceinstaller](https://github.com/libimobiledevice/ideviceinstaller) 的轻量级 Windows 单文件 GUI 工具，使用 Go + Win32 原生界面（`lxn/walk`）编写，并通过 `//go:embed` 内置 Windows 预编译二进制，开箱即可连接 iPhone 安装 `.ipa`。

## 功能特性

- **轻量单文件、低内存占用**：纯 Go + 原生 Win32 界面，运行内存仅约 **10–15 MB**，总大小约 **20 MB**（已内置 `idevice_id`、`ideviceinfo`、`idevicepair`、`ideviceinstaller` 及全部依赖 DLL），无需 Python、Node.js 或 WebView 运行时。
- **中英文双语界面**：启动时自动识别 Windows 系统语言，右上角支持一键实时切换「中文 / English」。
- **内置 Apple 驱动一键安装（大陆网络优化）**：
  - 自动检测系统 `Apple Mobile Device Service` 服务状态；
  - 点击 **「安装 Apple 驱动」** 直接从苹果与微软官方 CDN 多线程并发下载（中文模式下 6 线程 Range 分块下载 + 自动重试，不依赖 GitHub），静默安装 `AppleMobileDeviceSupport64.msi` 与官方 Apple USB / 共享网络驱动，无需安装臃肿的完整 iTunes。
- **设备识别、配对与开发者模式**：
  - 自动扫描已连接的 iPhone，显示设备名称、iOS 版本、机型与 UDID；
  - 支持一键 **「配对/信任」**（`idevicepair pair`），配对成功后自动刷新设备列表；
  - 内置纯 Go **「显示开发者模式」**（通过 `com.apple.amfi.lockdown` 协议），无需下载开发者镜像即可在 iOS 16/17/18 上直接调出 **设置 → 隐私与安全性 → 开发者模式** 开关。
- **IPA 信息预览与实时安装日志**：选择 `.ipa` 后自动解析 `Info.plist`（显示应用名、Bundle ID、版本号与文件大小），安装过程实时显示进度条与命令行输出。

## 快速开始

1. 前往 [Releases](https://github.com/YiHoooong/libimobiledevice-GUI/releases) 下载最新版本的 `libimobiledevice-gui.exe`。
2. 直接双击运行（日常使用无需管理员权限）。
3. 如果电脑尚未安装 iTunes 或 Apple Devices，点击界面中的 **「安装 Apple 驱动」**，待下载完成后确认一次管理员权限（UAC）即可自动装好。
4. 用数据线连接 iPhone 并在手机上点 **「信任」**，选择 `.ipa` 文件后点击 **「安装 IPA」**。
5. *（可选，iOS 16+）* 如果手机设置里找不到「开发者模式」，在解锁状态下点击 **「显示开发者模式」**，随后打开 iPhone **设置 → 隐私与安全性 → 开发者模式** 即可看到开关。

## 从源码编译

需要本机已安装 Go（Windows）：

```powershell
go run github.com/akavel/rsrc@latest -manifest app.manifest -o rsrc.syso
go build -ldflags="-H windowsgui -s -w" -o libimobiledevice-gui.exe .
```

## 致谢

- [libimobiledevice](https://github.com/libimobiledevice/libimobiledevice) & [ideviceinstaller](https://github.com/libimobiledevice/ideviceinstaller)
- Windows 预编译二进制来源：[iFred09/libimobiledevice-windows](https://github.com/iFred09/libimobiledevice-windows)
- Apple 驱动安装流程参考：[NelloKudo/Apple-Mobile-Drivers-Installer](https://github.com/NelloKudo/Apple-Mobile-Drivers-Installer)
