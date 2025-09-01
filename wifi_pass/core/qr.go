package core

import (
	"fmt"

	qrcode "github.com/skip2/go-qrcode"
)

// GenerateQR generates a QR code string for Wi-Fi connection
func GenerateQR(profile *WifiProfile) (string, error) {
	if profile.Password == "" {
		return "", fmt.Errorf("cannot generate QR code: password is empty")
	}

	qrString := fmt.Sprintf("WIFI:T:WPA;S:%s;P:%s;;", profile.SSID, profile.Password)
	qr, err := qrcode.New(qrString, qrcode.Medium)
	if err != nil {
		return "", fmt.Errorf("failed to create QR code: %v", err)
	}

	qr.DisableBorder = false
	return qr.ToSmallString(false), nil
}

// GenerateQRBytes generates QR code as PNG bytes for file export
func GenerateQRBytes(profile *WifiProfile) ([]byte, error) {
	if profile.Password == "" {
		return nil, fmt.Errorf("cannot generate QR code: password is empty")
	}

	qrString := fmt.Sprintf("WIFI:T:WPA;S:%s;P:%s;;", profile.SSID, profile.Password)
	return qrcode.Encode(qrString, qrcode.Medium, 256)
}
