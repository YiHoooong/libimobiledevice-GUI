package backend

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"encoding/pem"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"howett.net/plist"
)

const (
	usbmuxdAddr   = "127.0.0.1:27015"
	lockdownPort  = 62078
	amfiService   = "com.apple.amfi.lockdown"
	usbmuxProtoV1 = 1
	usbmuxMsgPlist = 8
)

type pairRecord struct {
	HostID            string `plist:"HostID"`
	SystemBUID        string `plist:"SystemBUID"`
	HostCertificate   []byte `plist:"HostCertificate"`
	HostPrivateKey    []byte `plist:"HostPrivateKey"`
	DeviceCertificate []byte `plist:"DeviceCertificate"`
	RootCertificate   []byte `plist:"RootCertificate"`
}

func htons(port uint16) uint16 {
	return (port >> 8) | (port << 8)
}

func normalizeUDID(u string) string {
	return strings.ToLower(strings.ReplaceAll(strings.TrimSpace(u), "-", ""))
}

func dialUsbmuxd() (net.Conn, error) {
	conn, err := net.DialTimeout("tcp", usbmuxdAddr, 5*time.Second)
	if err != nil {
		return nil, fmt.Errorf("cannot connect to usbmuxd (%s): %w", usbmuxdAddr, err)
	}
	_ = conn.SetDeadline(time.Now().Add(15 * time.Second))
	return conn, nil
}

func usbmuxSendPlist(conn net.Conn, tag uint32, payload map[string]any) error {
	body, err := plist.Marshal(payload, plist.XMLFormat)
	if err != nil {
		return err
	}
	hdr := make([]byte, 16)
	binary.LittleEndian.PutUint32(hdr[0:4], uint32(16+len(body)))
	binary.LittleEndian.PutUint32(hdr[4:8], usbmuxProtoV1)
	binary.LittleEndian.PutUint32(hdr[8:12], usbmuxMsgPlist)
	binary.LittleEndian.PutUint32(hdr[12:16], tag)

	if _, err := conn.Write(hdr); err != nil {
		return err
	}
	_, err = conn.Write(body)
	return err
}

func usbmuxRecvPlist(conn net.Conn) (map[string]any, error) {
	hdr := make([]byte, 16)
	if _, err := io.ReadFull(conn, hdr); err != nil {
		return nil, err
	}
	totalLen := binary.LittleEndian.Uint32(hdr[0:4])
	if totalLen < 16 || totalLen > 16*1024*1024 {
		return nil, fmt.Errorf("invalid usbmuxd packet length: %d", totalLen)
	}
	body := make([]byte, totalLen-16)
	if _, err := io.ReadFull(conn, body); err != nil {
		return nil, err
	}
	var out map[string]any
	if _, err := plist.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func lockdownSendPlist(conn net.Conn, payload map[string]any) error {
	body, err := plist.Marshal(payload, plist.XMLFormat)
	if err != nil {
		return err
	}
	hdr := make([]byte, 4)
	binary.BigEndian.PutUint32(hdr, uint32(len(body)))
	if _, err := conn.Write(hdr); err != nil {
		return err
	}
	_, err = conn.Write(body)
	return err
}

func lockdownRecvPlist(conn net.Conn) (map[string]any, error) {
	hdr := make([]byte, 4)
	if _, err := io.ReadFull(conn, hdr); err != nil {
		return nil, err
	}
	bodyLen := binary.BigEndian.Uint32(hdr)
	if bodyLen == 0 || bodyLen > 16*1024*1024 {
		return nil, fmt.Errorf("invalid lockdown packet length: %d", bodyLen)
	}
	body := make([]byte, bodyLen)
	if _, err := io.ReadFull(conn, body); err != nil {
		return nil, err
	}
	var out map[string]any
	if _, err := plist.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func findUsbmuxDeviceID(udid string) (uint64, string, error) {
	conn, err := dialUsbmuxd()
	if err != nil {
		return 0, "", err
	}
	defer conn.Close()

	req := map[string]any{
		"MessageType":         "ListDevices",
		"ClientVersionString": "libimobiledevice-gui",
		"ProgName":            "libimobiledevice-gui",
	}
	if err := usbmuxSendPlist(conn, 1, req); err != nil {
		return 0, "", err
	}
	resp, err := usbmuxRecvPlist(conn)
	if err != nil {
		return 0, "", err
	}

	target := normalizeUDID(udid)
	list, _ := resp["DeviceList"].([]any)
	for _, item := range list {
		devMap, ok := item.(map[string]any)
		if !ok {
			continue
		}
		props, _ := devMap["Properties"].(map[string]any)
		serial, _ := props["SerialNumber"].(string)
		connType, _ := props["ConnectionType"].(string)
		if normalizeUDID(serial) == target && (connType == "" || connType == "USB") {
			if id, ok := toUint64(devMap["DeviceID"]); ok {
				return id, serial, nil
			}
		}
	}
	return 0, "", fmt.Errorf("device %s not found on USB (usbmuxd)", udid)
}

func readPairRecord(udid string) (*pairRecord, error) {
	// 1. Try reading via usbmuxd ReadPairRecord
	if conn, err := dialUsbmuxd(); err == nil {
		defer conn.Close()
		req := map[string]any{
			"MessageType":         "ReadPairRecord",
			"PairRecordID":        udid,
			"ClientVersionString": "libimobiledevice-gui",
			"ProgName":            "libimobiledevice-gui",
		}
		if err := usbmuxSendPlist(conn, 1, req); err == nil {
			if resp, err := usbmuxRecvPlist(conn); err == nil {
				if raw, ok := resp["PairRecordData"].([]byte); ok && len(raw) > 0 {
					var pr pairRecord
					if _, err := plist.Unmarshal(raw, &pr); err == nil {
						return &pr, nil
					}
				}
			}
		}
	}

	// 2. Fallback to Windows Apple Lockdown directory
	lockdownPath := filepath.Join(`C:\ProgramData\Apple\Lockdown`, udid+".plist")
	raw, err := os.ReadFile(lockdownPath)
	if err != nil {
		return nil, fmt.Errorf("pairing record not found (please pair/trust this iPhone first): %w", err)
	}
	var pr pairRecord
	if _, err := plist.Unmarshal(raw, &pr); err != nil {
		return nil, fmt.Errorf("failed to parse pairing record: %w", err)
	}
	return &pr, nil
}

func connectUsbmuxPort(deviceID uint64, port uint16) (net.Conn, error) {
	conn, err := dialUsbmuxd()
	if err != nil {
		return nil, err
	}
	req := map[string]any{
		"MessageType":         "Connect",
		"DeviceID":            deviceID,
		"PortNumber":          uint64(htons(port)),
		"ClientVersionString": "libimobiledevice-gui",
		"ProgName":            "libimobiledevice-gui",
	}
	if err := usbmuxSendPlist(conn, 1, req); err != nil {
		conn.Close()
		return nil, err
	}
	resp, err := usbmuxRecvPlist(conn)
	if err != nil {
		conn.Close()
		return nil, err
	}
	if num, ok := toUint64(resp["Number"]); !ok || num != 0 {
		conn.Close()
		return nil, fmt.Errorf("usbmuxd connect port %d failed (code=%v)", port, resp["Number"])
	}
	return conn, nil
}

func makeDeviceTLSConfig(pr *pairRecord) (*tls.Config, error) {
	cert, err := tls.X509KeyPair(pr.HostCertificate, pr.HostPrivateKey)
	if err != nil {
		// Fallback for older libimobiledevice/idevicepair certs that trigger
		// "x509: unsupported time format" in Go's strict x509.ParseCertificate.
		cert, err = parseLenientTLSKeyPair(pr.HostCertificate, pr.HostPrivateKey)
		if err != nil {
			return nil, fmt.Errorf("invalid host certificate/key in pairing record: %w", err)
		}
	}
	return &tls.Config{
		Certificates:       []tls.Certificate{cert},
		InsecureSkipVerify: true,
		MinVersion:         tls.VersionTLS12,
	}, nil
}

func parseLenientTLSKeyPair(certPEM, keyPEM []byte) (tls.Certificate, error) {
	var cert tls.Certificate
	rest := certPEM
	for {
		var blk *pem.Block
		blk, rest = pem.Decode(rest)
		if blk == nil {
			break
		}
		if blk.Type == "CERTIFICATE" {
			cert.Certificate = append(cert.Certificate, blk.Bytes)
		}
	}
	if len(cert.Certificate) == 0 {
		return cert, fmt.Errorf("no CERTIFICATE PEM block found")
	}

	var keyBlk *pem.Block
	rest = keyPEM
	for {
		var blk *pem.Block
		blk, rest = pem.Decode(rest)
		if blk == nil {
			break
		}
		if strings.Contains(blk.Type, "PRIVATE KEY") {
			keyBlk = blk
			break
		}
	}
	if keyBlk == nil {
		return cert, fmt.Errorf("no PRIVATE KEY PEM block found")
	}

	var priv crypto.Signer
	if k, err := x509.ParsePKCS1PrivateKey(keyBlk.Bytes); err == nil {
		priv = k
	} else if k, err := x509.ParsePKCS8PrivateKey(keyBlk.Bytes); err == nil {
		if s, ok := k.(crypto.Signer); ok {
			priv = s
		}
	} else if k, err := x509.ParseECPrivateKey(keyBlk.Bytes); err == nil {
		priv = k
	}
	if priv == nil {
		return cert, fmt.Errorf("unsupported private key format")
	}
	cert.PrivateKey = priv

	pubAlg := x509.UnknownPublicKeyAlgorithm
	sigAlg := x509.UnknownSignatureAlgorithm
	switch priv.(type) {
	case *rsa.PrivateKey:
		pubAlg = x509.RSA
		sigAlg = x509.SHA256WithRSA
	case *ecdsa.PrivateKey:
		pubAlg = x509.ECDSA
		sigAlg = x509.ECDSAWithSHA256
	}

	// Provide a synthetic Leaf so crypto/tls uses the exact original DER bytes on the wire
	// without re-running strict x509.ParseCertificate on malformed legacy timestamps.
	cert.Leaf = &x509.Certificate{
		Raw:                cert.Certificate[0],
		Version:            3,
		PublicKey:          priv.Public(),
		PublicKeyAlgorithm: pubAlg,
		SignatureAlgorithm: sigAlg,
		KeyUsage:           x509.KeyUsageDigitalSignature,
	}
	return cert, nil
}

func toUint64(v any) (uint64, bool) {
	switch n := v.(type) {
	case uint64:
		return n, true
	case int64:
		if n >= 0 {
			return uint64(n), true
		}
	case uint32:
		return uint64(n), true
	case int:
		if n >= 0 {
			return uint64(n), true
		}
	}
	return 0, false
}

// RevealDeveloperMode sends action=0 to com.apple.amfi.lockdown on iOS 16/17/18
// so that Settings -> Privacy & Security -> Developer Mode becomes visible.
func (b *Backend) RevealDeveloperMode(udid string) error {
	deviceID, realSerial, err := findUsbmuxDeviceID(udid)
	if err != nil {
		return err
	}

	pr, err := readPairRecord(realSerial)
	if err != nil && realSerial != udid {
		pr, err = readPairRecord(udid)
	}
	if err != nil {
		return err
	}

	tlsCfg, err := makeDeviceTLSConfig(pr)
	if err != nil {
		return err
	}

	// 1. Connect to lockdownd
	lockConn, err := connectUsbmuxPort(deviceID, lockdownPort)
	if err != nil {
		return fmt.Errorf("connect lockdownd failed: %w", err)
	}
	defer lockConn.Close()

	// 2. StartSession
	startSessReq := map[string]any{
		"Label":      "libimobiledevice-gui",
		"Request":    "StartSession",
		"HostID":     pr.HostID,
		"SystemBUID": pr.SystemBUID,
	}
	if err := lockdownSendPlist(lockConn, startSessReq); err != nil {
		return fmt.Errorf("StartSession send failed: %w", err)
	}
	sessResp, err := lockdownRecvPlist(lockConn)
	if err != nil {
		return fmt.Errorf("StartSession recv failed: %w", err)
	}
	if e, ok := sessResp["Error"].(string); ok && e != "" {
		return fmt.Errorf("StartSession error: %s", e)
	}

	sessionID, _ := sessResp["SessionID"].(string)
	if enableSSL, _ := sessResp["EnableSessionSSL"].(bool); enableSSL {
		tlsConn := tls.Client(lockConn, tlsCfg.Clone())
		if err := tlsConn.Handshake(); err != nil {
			return fmt.Errorf("lockdownd TLS handshake failed: %w", err)
		}
		lockConn = tlsConn
	}
	if sessionID != "" {
		defer func() {
			_ = lockdownSendPlist(lockConn, map[string]any{
				"Label":     "libimobiledevice-gui",
				"Request":   "StopSession",
				"SessionID": sessionID,
			})
		}()
	}

	// 3. StartService com.apple.amfi.lockdown
	svcReq := map[string]any{
		"Label":   "libimobiledevice-gui",
		"Request": "StartService",
		"Service": amfiService,
	}
	if err := lockdownSendPlist(lockConn, svcReq); err != nil {
		return fmt.Errorf("StartService(%s) send failed: %w", amfiService, err)
	}
	svcResp, err := lockdownRecvPlist(lockConn)
	if err != nil {
		return fmt.Errorf("StartService(%s) recv failed: %w", amfiService, err)
	}
	if e, ok := svcResp["Error"].(string); ok && e != "" {
		return fmt.Errorf("StartService(%s) error: %s (requires iOS 16+ and unlocked device)", amfiService, e)
	}

	portVal, ok := toUint64(svcResp["Port"])
	if !ok || portVal == 0 || portVal > 65535 {
		return fmt.Errorf("invalid service port returned by lockdownd: %v", svcResp["Port"])
	}
	svcSSL, _ := svcResp["EnableServiceSSL"].(bool)

	// 4. Connect to com.apple.amfi.lockdown and send {"action": 0} (RevealDeveloperMode)
	amfiConn, err := connectUsbmuxPort(deviceID, uint16(portVal))
	if err != nil {
		return fmt.Errorf("connect %s (port %d) failed: %w", amfiService, portVal, err)
	}
	defer amfiConn.Close()

	if svcSSL {
		tlsConn := tls.Client(amfiConn, tlsCfg.Clone())
		if err := tlsConn.Handshake(); err != nil {
			return fmt.Errorf("AMFI TLS handshake failed: %w", err)
		}
		amfiConn = tlsConn
	}

	if err := lockdownSendPlist(amfiConn, map[string]any{"action": 0}); err != nil {
		return fmt.Errorf("send RevealDeveloperMode failed: %w", err)
	}
	amfiResp, err := lockdownRecvPlist(amfiConn)
	if err != nil {
		return fmt.Errorf("recv RevealDeveloperMode failed: %w", err)
	}
	if e, ok := amfiResp["Error"].(string); ok && e != "" {
		return fmt.Errorf("AMFI error: %s", e)
	}
	if success, ok := amfiResp["success"].(bool); ok && !success {
		return fmt.Errorf("AMFI returned failure: %v", amfiResp)
	}
	return nil
}
