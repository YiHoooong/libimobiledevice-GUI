package main

import (
	"fmt"
	"sync"

	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"

	"libimobiledevice-gui/internal/backend"
	"libimobiledevice-gui/internal/i18n"
)

type App struct {
	mw          *walk.MainWindow
	deviceGroup *walk.GroupBox
	deviceLbl   *walk.Label
	deviceCombo *walk.ComboBox
	refreshBtn  *walk.PushButton
	pairBtn     *walk.PushButton
	devModeBtn  *walk.PushButton
	driverBtn   *walk.PushButton
	driverLbl   *walk.Label
	langBtn     *walk.PushButton
	ipaGroup    *walk.GroupBox
	ipaEdit     *walk.LineEdit
	browseBtn   *walk.PushButton
	ipaMetaLbl  *walk.Label
	progressBar *walk.ProgressBar
	installBtn  *walk.PushButton
	logGroup    *walk.GroupBox
	logEdit     *walk.TextEdit
	clearLogBtn *walk.PushButton

	be          *backend.Backend
	mu          sync.Mutex
	lang        i18n.Lang
	tr          i18n.Strings
	devices     []backend.DeviceInfo
	selectedIPA *backend.IPAInfo
	ipaParseErr error
	busy        bool
}

func main() {
	lang := i18n.DetectSystemLang()
	tr := i18n.Get(lang)

	be, err := backend.New()
	if err != nil {
		walk.MsgBox(nil, tr.TitleInitFail, err.Error(), walk.MsgBoxIconError)
		return
	}

	app := &App{
		be:   be,
		lang: lang,
		tr:   tr,
	}

	mw := MainWindow{
		AssignTo: &app.mw,
		Title:    tr.WindowTitle,
		MinSize:  Size{Width: 660, Height: 500},
		Size:     Size{Width: 740, Height: 560},
		Layout:   VBox{Margins: Margins{Left: 12, Top: 12, Right: 12, Bottom: 12}, Spacing: 10},
		Children: []Widget{
			GroupBox{
				AssignTo: &app.deviceGroup,
				Title:    tr.GroupDevice,
				Layout:   VBox{Margins: Margins{Left: 10, Top: 8, Right: 10, Bottom: 8}, Spacing: 6},
				Children: []Widget{
					Composite{
						Layout: HBox{MarginsZero: true, Spacing: 8},
						Children: []Widget{
							Label{
								AssignTo: &app.deviceLbl,
								Text:     tr.ConnectedDevice,
							},
							ComboBox{
								AssignTo: &app.deviceCombo,
								Model:    []string{},
							},
							PushButton{
								AssignTo:  &app.refreshBtn,
								Text:      tr.BtnRefresh,
								OnClicked: app.onRefreshDevices,
							},
							PushButton{
								AssignTo:  &app.pairBtn,
								Text:      tr.BtnPair,
								OnClicked: app.onPairDevice,
							},
							PushButton{
								AssignTo:  &app.langBtn,
								Text:      tr.BtnLangSwitch,
								OnClicked: app.onToggleLang,
							},
						},
					},
					Composite{
						Layout: HBox{MarginsZero: true, Spacing: 8},
						Children: []Widget{
							Label{
								AssignTo: &app.driverLbl,
								Text:     "",
							},
							HSpacer{},
							PushButton{
								AssignTo:  &app.devModeBtn,
								Text:      tr.BtnDevMode,
								OnClicked: app.onRevealDevMode,
							},
							PushButton{
								AssignTo:  &app.driverBtn,
								Text:      tr.BtnInstallDriver,
								OnClicked: app.onInstallDrivers,
							},
						},
					},
				},
			},
			GroupBox{
				AssignTo: &app.ipaGroup,
				Title:    tr.GroupIPA,
				Layout:   VBox{Margins: Margins{Left: 10, Top: 8, Right: 10, Bottom: 8}, Spacing: 8},
				Children: []Widget{
					Composite{
						Layout: HBox{MarginsZero: true, Spacing: 8},
						Children: []Widget{
							LineEdit{
								AssignTo: &app.ipaEdit,
								ReadOnly: true,
								Text:     tr.NoIPASelected,
							},
							PushButton{
								AssignTo:  &app.browseBtn,
								Text:      tr.BtnChooseIPA,
								OnClicked: app.onChooseIPA,
							},
						},
					},
					Label{
						AssignTo: &app.ipaMetaLbl,
						Text:     tr.IPAMetaEmpty,
					},
					Composite{
						Layout: HBox{MarginsZero: true, Spacing: 8},
						Children: []Widget{
							ProgressBar{
								AssignTo: &app.progressBar,
								MinValue: 0,
								MaxValue: 100,
							},
							PushButton{
								AssignTo:  &app.installBtn,
								Text:      tr.BtnInstall,
								OnClicked: app.onInstallIPA,
							},
						},
					},
				},
			},
			GroupBox{
				AssignTo: &app.logGroup,
				Title:    tr.GroupLog,
				Layout:   VBox{Margins: Margins{Left: 10, Top: 8, Right: 10, Bottom: 8}, Spacing: 6},
				Children: []Widget{
					TextEdit{
						AssignTo: &app.logEdit,
						ReadOnly: true,
						VScroll:  true,
						Font:     Font{Family: "Consolas", PointSize: 9},
					},
					Composite{
						Layout: HBox{MarginsZero: true},
						Children: []Widget{
							HSpacer{},
							PushButton{
								AssignTo: &app.clearLogBtn,
								Text:     tr.BtnClearLog,
								OnClicked: func() {
									_ = app.logEdit.SetText("")
								},
							},
						},
					},
				},
			},
		},
	}

	if err := mw.Create(); err != nil {
		walk.MsgBox(nil, tr.TitleWindowFail, err.Error(), walk.MsgBoxIconError)
		return
	}

	app.appendLog(app.tr.LogReadyTools + app.be.BinDir)
	app.refreshDriverStatus()
	app.onRefreshDevices()
	app.mw.Run()
}

func (a *App) currentStrings() i18n.Strings {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.tr
}

func (a *App) onToggleLang() {
	a.mu.Lock()
	if a.lang == i18n.ZH {
		a.lang = i18n.EN
	} else {
		a.lang = i18n.ZH
	}
	a.tr = i18n.Get(a.lang)
	tr := a.tr
	ipa := a.selectedIPA
	ipaErr := a.ipaParseErr
	a.mu.Unlock()

	_ = a.mw.SetTitle(tr.WindowTitle)
	_ = a.deviceGroup.SetTitle(tr.GroupDevice)
	_ = a.deviceLbl.SetText(tr.ConnectedDevice)
	_ = a.refreshBtn.SetText(tr.BtnRefresh)
	_ = a.pairBtn.SetText(tr.BtnPair)
	_ = a.devModeBtn.SetText(tr.BtnDevMode)
	_ = a.driverBtn.SetText(tr.BtnInstallDriver)
	_ = a.langBtn.SetText(tr.BtnLangSwitch)
	a.refreshDriverStatus()
	_ = a.ipaGroup.SetTitle(tr.GroupIPA)
	_ = a.browseBtn.SetText(tr.BtnChooseIPA)
	_ = a.installBtn.SetText(tr.BtnInstall)
	_ = a.logGroup.SetTitle(tr.GroupLog)
	_ = a.clearLogBtn.SetText(tr.BtnClearLog)

	if ipa == nil {
		_ = a.ipaEdit.SetText(tr.NoIPASelected)
		_ = a.ipaMetaLbl.SetText(tr.IPAMetaEmpty)
	} else if ipaErr != nil {
		_ = a.ipaMetaLbl.SetText(tr.IPAParseFail + ipaErr.Error())
	} else {
		_ = a.ipaMetaLbl.SetText(formatIPAMeta(ipa, tr))
	}
}

func formatIPAMeta(info *backend.IPAInfo, tr i18n.Strings) string {
	bundleID := info.BundleID
	if bundleID == "" {
		bundleID = tr.Unknown
	}
	ver := info.ShortVersion
	if ver == "" {
		ver = info.Version
	}
	if ver == "" {
		ver = tr.Unknown
	}
	return fmt.Sprintf(tr.IPAMetaFmt, info.AppName, bundleID, ver, info.SizeMB)
}

func (a *App) appendLog(line string) {
	a.mw.Synchronize(func() {
		a.logEdit.AppendText(line + "\r\n")
	})
}

func (a *App) setBusy(busy bool) {
	a.mu.Lock()
	a.busy = busy
	a.mu.Unlock()
	a.mw.Synchronize(func() {
		en := !busy
		a.refreshBtn.SetEnabled(en)
		a.pairBtn.SetEnabled(en)
		a.devModeBtn.SetEnabled(en)
		a.driverBtn.SetEnabled(en)
		a.browseBtn.SetEnabled(en)
		a.installBtn.SetEnabled(en)
	})
}

func (a *App) isBusy() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.busy
}

func (a *App) selectedDevice() *backend.DeviceInfo {
	idx := a.deviceCombo.CurrentIndex()
	a.mu.Lock()
	defer a.mu.Unlock()
	if idx >= 0 && idx < len(a.devices) {
		d := a.devices[idx]
		return &d
	}
	return nil
}

func (a *App) onRefreshDevices() {
	if a.isBusy() {
		return
	}
	tr := a.currentStrings()
	a.setBusy(true)
	a.appendLog(tr.LogScanning)

	go func() {
		defer a.setBusy(false)
		devices, err := a.be.ListDevices()
		tr := a.currentStrings()
		if err != nil {
			a.appendLog(tr.LogScanFailed + err.Error())
			return
		}

		a.mu.Lock()
		a.devices = devices
		a.mu.Unlock()

		labels := make([]string, len(devices))
		for i, d := range devices {
			labels[i] = d.DisplayLabel()
		}

		a.mw.Synchronize(func() {
			_ = a.deviceCombo.SetModel(labels)
			if len(labels) > 0 {
				_ = a.deviceCombo.SetCurrentIndex(0)
			}
		})

		if len(devices) > 0 {
			a.appendLog(fmt.Sprintf(tr.LogFoundDevices, len(devices)))
		} else {
			a.appendLog(tr.LogNoDevices)
		}
	}()
}

func (a *App) onPairDevice() {
	if a.isBusy() {
		return
	}
	tr := a.currentStrings()
	dev := a.selectedDevice()
	if dev == nil {
		walk.MsgBox(a.mw, tr.TitleWarning, tr.MsgSelectDevice, walk.MsgBoxIconWarning)
		return
	}

	a.setBusy(true)
	a.appendLog(fmt.Sprintf(tr.LogPairing, dev.UDID))

	go func() {
		ok, rawMsg := a.be.PairDevice(dev.UDID)
		a.setBusy(false)
		tr := a.currentStrings()
		msg := rawMsg
		if msg == "" {
			if ok {
				msg = tr.PairOKDefault
			} else {
				msg = tr.PairFailDefault
			}
		}
		a.appendLog("[Pair] " + msg)
		a.mw.Synchronize(func() {
			if ok {
				walk.MsgBox(a.mw, tr.TitlePairSuccess, msg, walk.MsgBoxIconInformation)
			} else {
				walk.MsgBox(a.mw, tr.TitlePairWarning, msg, walk.MsgBoxIconWarning)
			}
		})
		if ok {
			a.onRefreshDevices()
		}
	}()
}

func (a *App) onChooseIPA() {
	tr := a.currentStrings()
	dlg := new(walk.FileDialog)
	dlg.Title = tr.DialogChooseIPA
	dlg.Filter = tr.DialogFilterIPA

	ok, err := dlg.ShowOpen(a.mw)
	if err != nil || !ok {
		return
	}

	_ = a.ipaEdit.SetText(dlg.FilePath)
	info, err := backend.ParseIPAInfo(dlg.FilePath)
	a.mu.Lock()
	a.selectedIPA = info
	a.ipaParseErr = err
	a.mu.Unlock()

	if err != nil {
		_ = a.ipaMetaLbl.SetText(tr.IPAParseFail + err.Error())
		a.appendLog(tr.LogIPAParseWarn + err.Error())
		return
	}

	meta := formatIPAMeta(info, tr)
	_ = a.ipaMetaLbl.SetText(meta)
	a.appendLog(tr.LogIPALoaded + meta)
}

func (a *App) onInstallIPA() {
	if a.isBusy() {
		return
	}
	tr := a.currentStrings()
	dev := a.selectedDevice()
	if dev == nil {
		walk.MsgBox(a.mw, tr.TitleWarning, tr.MsgSelectDevice, walk.MsgBoxIconWarning)
		return
	}

	a.mu.Lock()
	ipa := a.selectedIPA
	a.mu.Unlock()
	if ipa == nil {
		walk.MsgBox(a.mw, tr.TitleWarning, tr.MsgSelectIPA, walk.MsgBoxIconWarning)
		return
	}

	a.setBusy(true)
	a.mw.Synchronize(func() {
		a.progressBar.SetValue(0)
	})
	a.appendLog(fmt.Sprintf(tr.LogInstallStart, ipa.AppName, dev.DisplayLabel()))

	go func() {
		defer a.setBusy(false)
		ok, rawMsg := a.be.InstallIPA(
			dev.UDID,
			ipa.Path,
			func(line string) {
				a.appendLog("  " + line)
			},
			func(pct int) {
				a.mw.Synchronize(func() {
					a.progressBar.SetValue(pct)
				})
			},
		)
		tr := a.currentStrings()
		var msg string
		if ok {
			msg = tr.InstallOKDefault
		} else {
			msg = tr.InstallFailPrefix + rawMsg
		}
		a.appendLog("[Install] " + msg)
		a.mw.Synchronize(func() {
			if ok {
				walk.MsgBox(a.mw, tr.TitleInstallOK, msg, walk.MsgBoxIconInformation)
			} else {
				walk.MsgBox(a.mw, tr.TitleInstallFail, msg, walk.MsgBoxIconError)
			}
		})
	}()
}

func (a *App) refreshDriverStatus() {
	go func() {
		st := backend.CheckAppleDriverStatus()
		tr := a.currentStrings()
		text := tr.DriverStatusMiss
		if st.Installed && st.Running {
			text = tr.DriverStatusOK
		} else if st.Installed {
			text = tr.DriverStatusStop
		}
		a.mw.Synchronize(func() {
			_ = a.driverLbl.SetText(text)
		})
	}()
}

func (a *App) onInstallDrivers() {
	if a.isBusy() {
		return
	}
	a.mu.Lock()
	tr := a.tr
	cnOptimized := a.lang == i18n.ZH
	a.mu.Unlock()

	if walk.MsgBox(a.mw, tr.DriverConfirmTitle, tr.DriverConfirmMsg, walk.MsgBoxYesNo|walk.MsgBoxIconQuestion) != walk.DlgCmdYes {
		return
	}

	a.setBusy(true)
	a.mw.Synchronize(func() {
		a.progressBar.SetValue(0)
	})

	go func() {
		err := backend.InstallAppleDrivers(
			cnOptimized,
			func(line string) {
				a.appendLog(line)
			},
			func(pct int) {
				a.mw.Synchronize(func() {
					a.progressBar.SetValue(pct)
				})
			},
		)
		a.setBusy(false)
		a.refreshDriverStatus()

		tr := a.currentStrings()
		if err != nil {
			msg := tr.DriverFailPrefix + err.Error()
			a.appendLog("[Driver] " + msg)
			a.mw.Synchronize(func() {
				walk.MsgBox(a.mw, tr.DriverFailTitle, msg, walk.MsgBoxIconError)
			})
			return
		}

		a.appendLog("[Driver] " + tr.DriverDoneMsg)
		a.mw.Synchronize(func() {
			walk.MsgBox(a.mw, tr.DriverDoneTitle, tr.DriverDoneMsg, walk.MsgBoxIconInformation)
		})
		a.onRefreshDevices()
	}()
}

func (a *App) onRevealDevMode() {
	if a.isBusy() {
		return
	}
	tr := a.currentStrings()
	dev := a.selectedDevice()
	if dev == nil {
		walk.MsgBox(a.mw, tr.TitleWarning, tr.MsgSelectDevice, walk.MsgBoxIconWarning)
		return
	}

	a.setBusy(true)
	a.appendLog(fmt.Sprintf(tr.LogDevModeStart, dev.DisplayLabel()))

	go func() {
		defer a.setBusy(false)
		err := a.be.RevealDeveloperMode(dev.UDID)
		tr := a.currentStrings()
		if err != nil {
			msg := tr.DevModeFailPrefix + err.Error()
			a.appendLog("[DevMode] " + msg)
			a.mw.Synchronize(func() {
				walk.MsgBox(a.mw, tr.DevModeFailTitle, msg, walk.MsgBoxIconError)
			})
			return
		}
		a.appendLog("[DevMode] " + tr.DevModeOKMsg)
		a.mw.Synchronize(func() {
			walk.MsgBox(a.mw, tr.DevModeOKTitle, tr.DevModeOKMsg, walk.MsgBoxIconInformation)
		})
	}()
}
