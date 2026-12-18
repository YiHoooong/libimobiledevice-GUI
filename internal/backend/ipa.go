package backend

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"howett.net/plist"
)

type IPAInfo struct {
	Path         string
	AppName      string
	BundleID     string
	ShortVersion string
	Version      string
	SizeMB       float64
}

func ParseIPAInfo(ipaPath string) (*IPAInfo, error) {
	st, err := os.Stat(ipaPath)
	if err != nil {
		return nil, fmt.Errorf("IPA file not found: %w", err)
	}

	info := &IPAInfo{
		Path:     ipaPath,
		AppName:  strings.TrimSuffix(filepath.Base(ipaPath), filepath.Ext(ipaPath)),
		BundleID: "",
		SizeMB:   float64(st.Size()) / (1024 * 1024),
	}

	zr, err := zip.OpenReader(ipaPath)
	if err != nil {
		return info, fmt.Errorf("failed to open IPA archive: %w", err)
	}
	defer zr.Close()

	for _, f := range zr.File {
		parts := strings.Split(f.Name, "/")
		if len(parts) == 3 && parts[0] == "Payload" && strings.HasSuffix(parts[1], ".app") && parts[2] == "Info.plist" {
			rc, err := f.Open()
			if err != nil {
				return info, err
			}
			raw, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return info, err
			}

			var data map[string]any
			if _, err := plist.Unmarshal(raw, &data); err != nil {
				return info, err
			}
			if v, ok := data["CFBundleDisplayName"].(string); ok && v != "" {
				info.AppName = v
			} else if v, ok := data["CFBundleName"].(string); ok && v != "" {
				info.AppName = v
			}
			if v, ok := data["CFBundleIdentifier"].(string); ok && v != "" {
				info.BundleID = v
			}
			if v, ok := data["CFBundleShortVersionString"].(string); ok {
				info.ShortVersion = v
			}
			if v, ok := data["CFBundleVersion"].(string); ok {
				info.Version = v
			}
			return info, nil
		}
	}

	return info, nil
}
