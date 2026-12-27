package device

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"image"
	"net/netip"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"
)

type Pairing struct {
	Image        image.Image
	name, secret string
	DeviceID     string
}

func NewPairing() (*Pairing, error) {
	var random [17]byte
	if _, err := rand.Read(random[:]); err != nil {
		return nil, err
	}
	p := &Pairing{name: "studio-" + hex.EncodeToString(random[:5]), secret: hex.EncodeToString(random[5:])}
	qr, err := qrcode.New("WIFI:T:ADB;S:"+p.name+";P:"+p.secret+";;", qrcode.Medium)
	if err != nil {
		return nil, err
	}
	p.Image = qr.Image(-7)
	return p, nil
}

// Ignore other phones advertising a pairing server on the same network.
func pairingAddress(data []byte, name string) string {
	for _, line := range strings.Split(string(data), "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || f[0] != name || strings.TrimSuffix(f[1], ".") != "_adb-tls-pairing._tcp" {
			continue
		}
		if a, err := netip.ParseAddrPort(f[2]); err == nil && a.Port() != 0 {
			return a.String()
		}
	}
	return ""
}

func (p *Pairing) Wait(ctx context.Context) (string, error) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		data, err := adbContext(ctx, "", "mdns", "services")
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if err != nil {
			return "", errors.New("设备发现失败，请使用配对码。")
		}
		if addr := pairingAddress(data, p.name); addr != "" {
			reply, err := adbContext(ctx, p.secret+"\n", "pair", addr)
			if err != nil || !strings.Contains(string(reply), "Successfully paired") {
				return "", errors.New("扫码配对失败，请重新生成二维码或使用配对码。")
			}
			if _, suffix, ok := strings.Cut(string(reply), "[guid="); ok {
				p.DeviceID, _, _ = strings.Cut(suffix, "]")
			}
			return netip.MustParseAddrPort(addr).Addr().String(), nil
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-ticker.C:
		}
	}
}
