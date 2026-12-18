# libimobiledevice-GUI

<p align="center">
  <b>English</b> | <a href="README.zh-CN.md">简体中文</a>
</p>

A lightweight, single-file Windows GUI for [libimobiledevice](https://github.com/libimobiledevice/libimobiledevice) & [ideviceinstaller](https://github.com/libimobiledevice/ideviceinstaller), built with Go and native Win32 (`lxn/walk`). It embeds prebuilt Windows binaries via `//go:embed` for out-of-the-box iPhone `.ipa` installation.

## Features

- **Lightweight & Single-File**: Built with Go + native Win32 (~10–15 MB RAM, ~20 MB total including embedded `idevice_id`, `ideviceinfo`, `idevicepair`, `ideviceinstaller`, and DLLs). No Python, Node.js, or WebView runtime required.
- **Bilingual UI (English / 简体中文)**: Automatically detects your Windows UI language on startup and supports one-click live switching in the top bar.
- **Built-in Apple Driver Installer**: Detects `Apple Mobile Device Service` status and provides a one-click **Install Apple Drivers** button that downloads `AppleMobileDeviceSupport64.msi` (from Apple's official CDN) and Apple USB / Ethernet drivers (from Microsoft Update Catalog) with multi-threaded range downloads and auto-retry — no full iTunes installation needed.
- **Device Detection, Pairing & Developer Mode**:
  - Lists connected iPhones with device name, iOS version, model, and UDID.
  - One-click **Pair / Trust** (`idevicepair pair`) with automatic device list refresh.
  - Pure-Go **Reveal Dev Mode** (`com.apple.amfi.lockdown`) to unhide **Settings → Privacy & Security → Developer Mode** on iOS 16/17/18 without downloading DeveloperDiskImage.
- **IPA Preview & Installation**: Parses `Payload/*.app/Info.plist` (App Name, Bundle ID, Version, File Size) before installing and streams real-time progress & logs.

## Quick Start

1. Download `libimobiledevice-gui.exe` from [Releases](https://github.com/YiHoooong/libimobiledevice-GUI/releases).
2. Double-click to run (no Administrator privileges required for normal use).
3. If your PC does not have Apple drivers installed yet (iTunes / Apple Devices), click **Install Apple Drivers** inside the app and approve the single UAC prompt.
4. Connect your iPhone via USB, tap **Trust** on the iPhone, select an `.ipa` file, and click **Install IPA**.
5. *(Optional, iOS 16+)* If **Developer Mode** is hidden in iPhone Settings, click **Reveal Dev Mode** while the iPhone is unlocked, then open **Settings → Privacy & Security → Developer Mode**.

## Build from Source

Requires Go (Windows):

```powershell
go run github.com/akavel/rsrc@latest -manifest app.manifest -o rsrc.syso
go build -ldflags="-H windowsgui -s -w" -o libimobiledevice-gui.exe .
```

## Credits

- [libimobiledevice](https://github.com/libimobiledevice/libimobiledevice) & [ideviceinstaller](https://github.com/libimobiledevice/ideviceinstaller)
- Prebuilt Windows binaries from [iFred09/libimobiledevice-windows](https://github.com/iFred09/libimobiledevice-windows)
- Apple driver installation workflow inspired by [NelloKudo/Apple-Mobile-Drivers-Installer](https://github.com/NelloKudo/Apple-Mobile-Drivers-Installer)
