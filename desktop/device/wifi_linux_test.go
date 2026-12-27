package device

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWireless(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	fake := `#!/bin/sh
case "$1" in
 pair)
  test "$#" = 2 || exit 1
  read code
  test "$code" = 012345 || exit 1
  echo "Enter pairing code: Successfully paired to $2";;
 connect)
  case "$2" in
   *:39317) echo "connected to $2";;
   *) echo "failed to connect";;
  esac;;
 devices) echo "List of devices attached"; echo "192.168.1.8:39317 device";;
esac`
	if err := os.WriteFile(filepath.Join(dir, "adb"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	if err := Wireless("192.168.1.8:37001", "012345", true); err != nil {
		t.Fatal(err)
	}
	if err := Wireless("192.168.1.8:39317", "", false); err != nil {
		t.Fatal(err)
	}
	if Wireless("192.168.1.8:37001", "", false) == nil || Wireless("192.168.1.8:39317", "123", true) == nil || Wireless("bad", "", false) == nil {
		t.Fatal("invalid input accepted")
	}
	ids, err := Devices()
	if err != nil || len(ids) != 1 || ids[0] != "192.168.1.8:39317" {
		t.Fatal(ids, err)
	}
}

func TestPairingDiscovery(t *testing.T) {
	p, err := NewPairing()
	if err != nil || p.Image.Bounds().Dx() < 200 {
		t.Fatal(err)
	}
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("SERVICE", p.name)
	t.Setenv("PAIR_SECRET", p.secret)
	fake := `#!/bin/sh
case "$1" in
 mdns)
  echo "studio-other _adb-tls-pairing._tcp. 192.168.1.20:37001"
  echo "$SERVICE _adb-tls-connect._tcp. 192.168.1.8:39317"
  echo "$SERVICE _adb-tls-pairing._tcp. 192.168.1.8:37001";;
 pair)
  test "$#" = 2 && test "$2" = 192.168.1.8:37001 || exit 1
  read code
  test "$code" = "$PAIR_SECRET" || exit 1
  echo "Successfully paired to $2 [guid=adb-example]";;
esac`
	if err := os.WriteFile(filepath.Join(dir, "adb"), []byte(fake), 0700); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ip, err := p.Wait(ctx)
	if err != nil || ip != "192.168.1.8" || p.DeviceID != "adb-example" {
		t.Fatal(ip, err)
	}
	cancel()
	if _, err := p.Wait(ctx); err != context.Canceled {
		t.Fatal(err)
	}
}
