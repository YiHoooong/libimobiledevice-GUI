# libimobiledevice-GUI

A lightweight, single-file Windows GUI for [libimobiledevice](https://github.com/libimobiledevice/libimobiledevice) & `ideviceinstaller` built with Go and native Win32 (`lxn/walk`), with embedded Windows binaries for out-of-the-box iPhone `.ipa` installation.

基于 [libimobiledevice](https://github.com/libimobiledevice/libimobiledevice) 与 `ideviceinstaller` 的轻量级 Windows 单文件 GUI 工具（Go + Win32 原生界面），内置 Windows 预编译二进制，开箱即用。

## Features / 功能
- **Bilingual UI (English / 简体中文)**: Auto-detects Windows UI language with an instant one-click language switch button.
- **Single-file Executable**: Embeds `idevice_id`, `ideviceinfo`, `idevicepair`, `ideviceinstaller` and required DLLs via `//go:embed` (~15 MB total, ~10–15 MB RAM).
- **Device Detection, Pairing & Developer Mode**: Lists connected iPhones (device name, iOS version, model, UDID), supports one-click `idevicepair pair`, and includes a pure-Go **Reveal Developer Mode** button (`com.apple.amfi.lockdown`) to unhide the Developer Mode toggle on iOS 16/17/18 without downloading DeveloperDiskImage.
- **One-Click Apple Driver Installer**: Detects `Apple Mobile Device Service` status and can download & install `AppleMobileDeviceSupport64.msi` + official Microsoft Apple USB/Ethernet drivers directly from Apple & Microsoft CDNs (multi-threaded range download with auto-retry, no GitHub dependency, no full iTunes needed).
- **IPA Metadata Preview & Install**: Parses `Payload/*.app/Info.plist` (App Name, Bundle ID, Version, Size) and streams live installation progress & logs.

## Prerequisites / 运行前提
- Windows with **Apple Mobile Device Support** installed (via iTunes or Apple Devices from Microsoft Store).

## Build from Source / 从源码编译
```powershell
go run github.com/akavel/rsrc@latest -manifest app.manifest -o rsrc.syso
go build -ldflags="-H windowsgui -s -w" -o libimobiledevice-gui.exe .
```

## Credits
- [libimobiledevice](https://github.com/libimobiledevice/libimobiledevice) & [ideviceinstaller](https://github.com/libimobiledevice/ideviceinstaller)
- Prebuilt Windows binaries from [iFred09/libimobiledevice-windows](https://github.com/iFred09/libimobiledevice-windows)
- Apple driver installation workflow inspired by [NelloKudo/Apple-Mobile-Drivers-Installer](https://github.com/NelloKudo/Apple-Mobile-Drivers-Installer)
