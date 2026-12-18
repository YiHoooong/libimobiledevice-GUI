package backend

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unicode/utf8"
	"unsafe"
)

const (
	appleITunesURL = "https://www.apple.com/itunes/download/win64"
	msAppleUSBURL  = "https://catalog.s.download.windowsupdate.com/d/msdownload/update/driver/drvs/2020/11/01d96dfd-2f6f-46f7-8bc3-fd82088996d2_a31ff7000e504855b3fa124bf27b3fe5bc4d0893.cab"
	msAppleNetURL  = "https://catalog.s.download.windowsupdate.com/c/msdownload/update/driver/drvs/2017/11/netaapl_7503681835e08ce761c52858949731761e1fa5a1.cab"
)

type DriverStatus struct {
	Installed bool
	Running   bool
}

// CheckAppleDriverStatus checks if Apple Mobile Device Service is installed and running.
func CheckAppleDriverStatus() DriverStatus {
	cmd := exec.Command("sc", "query", "Apple Mobile Device Service")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.CombinedOutput()
	text := string(out)
	if err != nil {
		// Also check if Apple Devices (UWP/MS Store) installs AppleMobileDeviceProcess or similar
		return DriverStatus{Installed: false, Running: false}
	}
	installed := strings.Contains(text, "Apple Mobile Device Service")
	running := strings.Contains(text, "RUNNING")
	return DriverStatus{Installed: installed, Running: running}
}

// InstallAppleDrivers downloads AppleMobileDeviceSupport64.msi (from iTunes) and Microsoft Apple USB/Ethernet drivers,
// then triggers a single UAC elevation to install them cleanly.
func InstallAppleDrivers(
	cnOptimized bool,
	onOutput func(string),
	onProgress func(int),
) error {
	log := func(s string) {
		if onOutput != nil {
			onOutput(s)
		}
	}
	prog := func(p int) {
		if onProgress != nil {
			onProgress(p)
		}
	}

	tempDir := filepath.Join(os.TempDir(), "libimobiledevice-gui-drivers")
	_ = os.RemoveAll(tempDir)
	if err := os.MkdirAll(tempDir, 0o755); err != nil {
		return fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tempDir)

	client := &http.Client{
		Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			ResponseHeaderTimeout: 20 * time.Second,
			TLSHandshakeTimeout:   15 * time.Second,
			IdleConnTimeout:       60 * time.Second,
			MaxIdleConnsPerHost:   8,
		},
	}

	// 1. Download iTunes64Setup.exe (0% -> 70%)
	itunesPath := filepath.Join(tempDir, "iTunes64Setup.exe")
	workers := 4
	if cnOptimized {
		workers = 6
		log("[Driver] China direct-connection optimization enabled (6-thread range download + auto-retry).")
	}
	log("[Driver] Downloading Apple iTunes64Setup.exe (~193 MB) to extract AppleMobileDeviceSupport64.msi...")
	if err := downloadWithRange(client, appleITunesURL, itunesPath, workers, func(done, total int64, speedMBs float64) {
		if total > 0 {
			pct := int(float64(done) / float64(total) * 70.0)
			prog(pct)
		}
	}, log); err != nil {
		return fmt.Errorf("download iTunes64Setup.exe failed: %w", err)
	}
	prog(70)

	// 2. Download Microsoft Apple USB & Ethernet drivers (70% -> 80%)
	usbCab := filepath.Join(tempDir, "AppleUSB.cab")
	netCab := filepath.Join(tempDir, "AppleNet.cab")

	log("[Driver] Downloading Microsoft Apple USB Driver (87 KB)...")
	if err := downloadSimpleWithRetry(client, msAppleUSBURL, usbCab, 3); err != nil {
		return fmt.Errorf("download Apple USB driver failed: %w", err)
	}
	prog(75)

	log("[Driver] Downloading Microsoft Apple Mobile Device Ethernet Driver (1.8 MB)...")
	if err := downloadSimpleWithRetry(client, msAppleNetURL, netCab, 3); err != nil {
		return fmt.Errorf("download Apple Ethernet driver failed: %w", err)
	}
	prog(80)

	// 3. Extract iTunes64Setup.exe /extract and expand .cab files (80% -> 90%)
	log("[Driver] Extracting AppleMobileDeviceSupport64.msi from iTunes64Setup.exe...")
	extractCmd := exec.Command(itunesPath, "/extract")
	extractCmd.Dir = tempDir
	extractCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if out, err := extractCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("extract iTunes failed: %v (%s)", err, strings.TrimSpace(string(out)))
	}
	msiPath := filepath.Join(tempDir, "AppleMobileDeviceSupport64.msi")
	if _, err := os.Stat(msiPath); err != nil {
		return fmt.Errorf("AppleMobileDeviceSupport64.msi not found after extraction")
	}
	prog(85)

	log("[Driver] Expanding Microsoft .cab driver packages...")
	for _, cab := range []string{usbCab, netCab} {
		expCmd := exec.Command("expand.exe", "-F:*", cab, tempDir)
		expCmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if out, err := expCmd.CombinedOutput(); err != nil {
			return fmt.Errorf("expand %s failed: %v (%s)", filepath.Base(cab), err, strings.TrimSpace(string(out)))
		}
	}
	prog(90)

	// 4. Write elevated install script and run with UAC (90% -> 100%)
	logFile := filepath.Join(tempDir, "install.log")
	batPath := filepath.Join(tempDir, "install_drivers.cmd")
	batContent := strings.Join([]string{
		"@echo off",
		"chcp 65001 >nul",
		"cd /d \"%~dp0\"",
		"echo [1/3] Installing AppleMobileDeviceSupport64.msi... > \"%~dp0install.log\"",
		"msiexec /i \"%~dp0AppleMobileDeviceSupport64.msi\" /qn /norestart >> \"%~dp0install.log\" 2>&1",
		"echo [2/3] Installing Apple USB and Ethernet INF drivers... >> \"%~dp0install.log\"",
		"for %%f in (\"%~dp0*.inf\") do (",
		"  pnputil /add-driver \"%%f\" /install >> \"%~dp0install.log\" 2>&1",
		")",
		"echo [3/3] Starting Apple Mobile Device Service... >> \"%~dp0install.log\"",
		"net start \"Apple Mobile Device Service\" >> \"%~dp0install.log\" 2>&1",
		"exit /b 0",
		"",
	}, "\r\n")
	if err := os.WriteFile(batPath, []byte(batContent), 0o755); err != nil {
		return fmt.Errorf("write install script failed: %w", err)
	}

	log("[Driver] Requesting Administrator permission (UAC) to install AppleMobileDeviceSupport64.msi and drivers...")
	if err := runElevatedAndWait("cmd.exe", fmt.Sprintf(`/c "%s"`, batPath), tempDir); err != nil {
		return fmt.Errorf("elevated driver install failed: %w", err)
	}

	if rawLog, err := os.ReadFile(logFile); err == nil {
		for _, line := range strings.Split(decodeWindowsText(rawLog), "\n") {
			t := strings.TrimSpace(line)
			if t != "" {
				log("  " + t)
			}
		}
	}

	prog(100)
	return nil
}

func downloadSimpleWithRetry(client *http.Client, url, dest string, retries int) error {
	var lastErr error
	for attempt := 1; attempt <= retries; attempt++ {
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}
		f, err := os.Create(dest)
		if err != nil {
			resp.Body.Close()
			return err
		}
		_, copyErr := io.Copy(f, resp.Body)
		resp.Body.Close()
		f.Close()
		if copyErr == nil {
			return nil
		}
		lastErr = copyErr
		time.Sleep(time.Duration(attempt) * time.Second)
	}
	return lastErr
}

func downloadWithRange(
	client *http.Client,
	rawURL, dest string,
	workers int,
	onProgress func(done, total int64, speedMBs float64),
	log func(string),
) error {
	// Resolve redirects and inspect Content-Length & Accept-Ranges
	headReq, err := http.NewRequest(http.MethodHead, rawURL, nil)
	if err != nil {
		return err
	}
	headReq.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
	headResp, err := client.Do(headReq)
	if err != nil {
		return err
	}
	finalURL := headResp.Request.URL.String()
	totalSize := headResp.ContentLength
	acceptRanges := strings.EqualFold(headResp.Header.Get("Accept-Ranges"), "bytes")
	headResp.Body.Close()

	if totalSize <= 0 || !acceptRanges || workers <= 1 {
		// Fallback to single-stream download with progress
		return downloadSingleWithProgress(client, finalURL, dest, totalSize, onProgress)
	}

	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	if err := f.Truncate(totalSize); err != nil {
		f.Close()
		return err
	}
	f.Close()

	chunkSize := totalSize / int64(workers)
	var downloaded atomic.Int64
	var wg sync.WaitGroup
	errCh := make(chan error, workers)

	startTime := time.Now()
	stopTicker := make(chan struct{})
	go func() {
		ticker := time.NewTicker(400 * time.Millisecond)
		defer ticker.Stop()
		lastLog := time.Now()
		for {
			select {
			case <-stopTicker:
				return
			case <-ticker.C:
				done := downloaded.Load()
				elapsed := time.Since(startTime).Seconds()
				speed := 0.0
				if elapsed > 0 {
					speed = float64(done) / (1024 * 1024) / elapsed
				}
				if onProgress != nil {
					onProgress(done, totalSize, speed)
				}
				if time.Since(lastLog) >= 2*time.Second {
					lastLog = time.Now()
					pct := float64(done) / float64(totalSize) * 100
					log(fmt.Sprintf("  Downloading: %.1f%% (%.1f / %.1f MB, %.2f MB/s)",
						pct, float64(done)/(1024*1024), float64(totalSize)/(1024*1024), speed))
				}
			}
		}
	}()

	for i := 0; i < workers; i++ {
		start := int64(i) * chunkSize
		end := start + chunkSize - 1
		if i == workers-1 {
			end = totalSize - 1
		}
		wg.Add(1)
		go func(s, e int64) {
			defer wg.Done()
			if err := downloadChunkWithRetry(client, finalURL, dest, s, e, &downloaded, 3); err != nil {
				errCh <- err
			}
		}(start, end)
	}

	wg.Wait()
	close(stopTicker)
	close(errCh)

	for err := range errCh {
		if err != nil {
			return err
		}
	}
	if onProgress != nil {
		elapsed := time.Since(startTime).Seconds()
		speed := 0.0
		if elapsed > 0 {
			speed = float64(totalSize) / (1024 * 1024) / elapsed
		}
		onProgress(totalSize, totalSize, speed)
	}
	return nil
}

func downloadChunkWithRetry(
	client *http.Client,
	url, dest string,
	start, end int64,
	counter *atomic.Int64,
	retries int,
) error {
	var lastErr error
	for attempt := 1; attempt <= retries; attempt++ {
		var writtenThisAttempt int64
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", start, end))

		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}
		if resp.StatusCode != http.StatusPartialContent && resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		f, err := os.OpenFile(dest, os.O_WRONLY, 0o644)
		if err != nil {
			resp.Body.Close()
			return err
		}

		buf := make([]byte, 64*1024)
		offset := start
		var readErr error
		for {
			n, rerr := resp.Body.Read(buf)
			if n > 0 {
				if _, werr := f.WriteAt(buf[:n], offset); werr != nil {
					readErr = werr
					break
				}
				offset += int64(n)
				writtenThisAttempt += int64(n)
				counter.Add(int64(n))
			}
			if rerr == io.EOF {
				break
			}
			if rerr != nil {
				readErr = rerr
				break
			}
		}
		f.Close()
		resp.Body.Close()

		if readErr == nil && offset == end+1 {
			return nil
		}
		// Roll back counter for this failed attempt
		counter.Add(-writtenThisAttempt)
		if readErr != nil {
			lastErr = readErr
		} else {
			lastErr = fmt.Errorf("incomplete chunk: got %d bytes", writtenThisAttempt)
		}
		time.Sleep(time.Duration(attempt) * time.Second)
	}
	return lastErr
}

func downloadSingleWithProgress(
	client *http.Client,
	url, dest string,
	total int64,
	onProgress func(done, total int64, speedMBs float64),
) error {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64)")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if total <= 0 {
		total = resp.ContentLength
	}
	f, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer f.Close()

	buf := make([]byte, 64*1024)
	var done int64
	start := time.Now()
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				return werr
			}
			done += int64(n)
			if onProgress != nil {
				elapsed := time.Since(start).Seconds()
				speed := 0.0
				if elapsed > 0 {
					speed = float64(done) / (1024 * 1024) / elapsed
				}
				onProgress(done, total, speed)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return rerr
		}
	}
	return nil
}

// Windows ShellExecuteExW for UAC elevation
type shellExecuteInfo struct {
	cbSize         uint32
	fMask          uint32
	hwnd           uintptr
	lpVerb         *uint16
	lpFile         *uint16
	lpParameters   *uint16
	lpDirectory    *uint16
	nShow          int32
	hInstApp       uintptr
	lpIDList       uintptr
	lpClass        *uint16
	hkeyClass      uintptr
	dwHotKey       uint32
	hIconOrMonitor uintptr
	hProcess       syscall.Handle
}

func runElevatedAndWait(file, params, dir string) error {
	shell32 := syscall.NewLazyDLL("shell32.dll")
	procShellExecuteEx := shell32.NewProc("ShellExecuteExW")

	verbPtr, err := syscall.UTF16PtrFromString("runas")
	if err != nil {
		return err
	}
	filePtr, err := syscall.UTF16PtrFromString(file)
	if err != nil {
		return err
	}
	paramsPtr, err := syscall.UTF16PtrFromString(params)
	if err != nil {
		return err
	}
	dirPtr, err := syscall.UTF16PtrFromString(dir)
	if err != nil {
		return err
	}

	const (
		seeMaskNoCloseProcess = 0x00000040
		swHide                = 0
	)

	sei := shellExecuteInfo{
		cbSize:       uint32(unsafe.Sizeof(shellExecuteInfo{})),
		fMask:        seeMaskNoCloseProcess,
		lpVerb:       verbPtr,
		lpFile:       filePtr,
		lpParameters: paramsPtr,
		lpDirectory:  dirPtr,
		nShow:        swHide,
	}

	ret, _, callErr := procShellExecuteEx.Call(uintptr(unsafe.Pointer(&sei)))
	if ret == 0 {
		return fmt.Errorf("UAC canceled or ShellExecuteExW failed: %v", callErr)
	}
	if sei.hProcess != 0 {
		defer syscall.CloseHandle(sei.hProcess)
		_, _ = syscall.WaitForSingleObject(sei.hProcess, syscall.INFINITE)
	}
	return nil
}

// decodeWindowsText returns UTF-8 text; if b is not valid UTF-8, decodes it from the Windows ANSI/OEM code page.
func decodeWindowsText(b []byte) string {
	if len(b) == 0 || utf8.Valid(b) {
		return string(b)
	}
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	mb2wc := kernel32.NewProc("MultiByteToWideChar")
	const cpACP = 0
	n, _, _ := mb2wc.Call(
		uintptr(cpACP),
		0,
		uintptr(unsafe.Pointer(&b[0])),
		uintptr(len(b)),
		0,
		0,
	)
	if n == 0 {
		return string(b)
	}
	wbuf := make([]uint16, n)
	r, _, _ := mb2wc.Call(
		uintptr(cpACP),
		0,
		uintptr(unsafe.Pointer(&b[0])),
		uintptr(len(b)),
		uintptr(unsafe.Pointer(&wbuf[0])),
		n,
	)
	if r == 0 {
		return string(b)
	}
	return syscall.UTF16ToString(wbuf[:r])
}
