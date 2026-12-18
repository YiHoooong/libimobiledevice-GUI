package backend

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	"libimobiledevice-gui/assets"
)

var progressRe = regexp.MustCompile(`(\d{1,3})%`)

type DeviceInfo struct {
	UDID        string
	Name        string
	ProductType string
	IOSVersion  string
}

func (d DeviceInfo) DisplayLabel() string {
	parts := []string{d.Name}
	if d.IOSVersion != "" {
		parts = append(parts, "iOS "+d.IOSVersion)
	}
	if d.ProductType != "" {
		parts = append(parts, d.ProductType)
	}
	shortUDID := d.UDID
	if len(shortUDID) > 14 {
		shortUDID = shortUDID[:8] + "..." + shortUDID[len(shortUDID)-4:]
	}
	return fmt.Sprintf("%s (%s)", strings.Join(parts, " · "), shortUDID)
}

type Backend struct {
	BinDir string
}

// New extracts embedded libimobiledevice binaries to a versioned cache directory and returns a ready Backend.
func New() (*Backend, error) {
	sum := sha256.Sum256(assets.ToolsZip)
	tag := hex.EncodeToString(sum[:4])
	binDir := filepath.Join(os.TempDir(), "libimobiledevice-gui-bin-"+tag)

	if err := ensureExtracted(binDir, assets.ToolsZip); err != nil {
		return nil, fmt.Errorf("failed to extract embedded libimobiledevice tools: %w", err)
	}
	return &Backend{BinDir: binDir}, nil
}

func ensureExtracted(destDir string, zipBytes []byte) error {
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	zr, err := zip.NewReader(bytes.NewReader(zipBytes), int64(len(zipBytes)))
	if err != nil {
		return err
	}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		targetPath := filepath.Join(destDir, filepath.Base(f.Name))
		if st, err := os.Stat(targetPath); err == nil && uint64(st.Size()) == f.UncompressedSize64 {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		out, err := os.OpenFile(targetPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
		if err != nil {
			rc.Close()
			return err
		}
		_, copyErr := io.Copy(out, rc)
		rc.Close()
		out.Close()
		if copyErr != nil {
			return copyErr
		}
	}
	return nil
}

func (b *Backend) toolPath(name string) string {
	return filepath.Join(b.BinDir, name+".exe")
}

func (b *Backend) makeCmd(tool string, args ...string) *exec.Cmd {
	cmd := exec.Command(b.toolPath(tool), args...)
	cmd.Dir = b.BinDir
	cmd.Env = append(os.Environ(), "PATH="+b.BinDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd
}

func (b *Backend) ListDevices() ([]DeviceInfo, error) {
	cmd := b.makeCmd("idevice_id", "-l")
	out, err := cmd.CombinedOutput()
	text := strings.TrimSpace(string(out))
	if err != nil && text == "" {
		return nil, fmt.Errorf("idevice_id failed: %w", err)
	}

	seen := map[string]bool{}
	var udids []string
	for _, line := range strings.Split(text, "\n") {
		u := strings.TrimSpace(line)
		if u != "" && !seen[u] && !strings.HasPrefix(u, "ERROR:") {
			seen[u] = true
			udids = append(udids, u)
		}
	}

	devices := make([]DeviceInfo, 0, len(udids))
	for _, udid := range udids {
		dev := DeviceInfo{
			UDID: udid,
			Name: "Unknown iPhone",
		}
		infoCmd := b.makeCmd("ideviceinfo", "-u", udid)
		if infoOut, infoErr := infoCmd.Output(); infoErr == nil {
			kv := parseKeyValue(string(infoOut))
			if v := kv["DeviceName"]; v != "" {
				dev.Name = v
			}
			dev.ProductType = kv["ProductType"]
			dev.IOSVersion = kv["ProductVersion"]
		}
		devices = append(devices, dev)
	}
	return devices, nil
}

func parseKeyValue(output string) map[string]string {
	m := make(map[string]string)
	for _, line := range strings.Split(output, "\n") {
		if idx := strings.IndexByte(line, ':'); idx > 0 {
			k := strings.TrimSpace(line[:idx])
			v := strings.TrimSpace(line[idx+1:])
			m[k] = v
		}
	}
	return m
}

func (b *Backend) PairDevice(udid string) (bool, string) {
	cmd := b.makeCmd("idevicepair", "-u", udid, "pair")
	out, err := cmd.CombinedOutput()
	msg := strings.TrimSpace(string(out))
	if err == nil {
		return true, msg
	}
	return false, msg
}

func (b *Backend) InstallIPA(
	udid string,
	ipaPath string,
	onOutput func(string),
	onProgress func(int),
) (bool, string) {
	cmd := b.makeCmd("ideviceinstaller", "-u", udid, "-i", ipaPath)
	if onOutput != nil {
		onOutput(fmt.Sprintf("$ ideviceinstaller.exe -u %s -i \"%s\"", udid, ipaPath))
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return false, fmt.Sprintf("failed to create output pipe: %v", err)
	}
	cmd.Stderr = cmd.Stdout

	if err := cmd.Start(); err != nil {
		return false, fmt.Sprintf("failed to start ideviceinstaller: %v", err)
	}

	var lastLine string
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		lastLine = line
		if onOutput != nil {
			onOutput(line)
		}
		if onProgress != nil {
			if m := progressRe.FindStringSubmatch(line); len(m) == 2 {
				if pct, convErr := strconv.Atoi(m[1]); convErr == nil {
					if pct < 0 {
						pct = 0
					}
					if pct > 100 {
						pct = 100
					}
					onProgress(pct)
				}
			}
		}
	}

	if err := cmd.Wait(); err != nil {
		if lastLine != "" {
			return false, lastLine
		}
		return false, err.Error()
	}

	if onProgress != nil {
		onProgress(100)
	}
	return true, ""
}
