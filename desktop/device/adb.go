package device

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func tool(name string) (string, error) {
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	for _, folder := range []string{"platform-tools", "scrcpy", "video", ""} {
		path := filepath.Join(filepath.Dir(exe), folder, name)
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, nil
		}
	}
	return exec.LookPath(name)
}

func adb(args ...string) ([]byte, error) { return runADB("", args...) }
func runADB(input string, args ...string) ([]byte, error) {
	return adbContext(context.Background(), input, args...)
}
func adbContext(parent context.Context, input string, args ...string) ([]byte, error) {
	path, err := tool("adb")
	if err != nil {
		return nil, errors.New("未找到 ADB，请把 platform-tools 文件夹放到程序旁边。")
	}
	ctx, cancel := context.WithTimeout(parent, 25*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	configure(cmd)
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.Output()
	if err != nil {
		return nil, errors.New("ADB 连接失败，请检查数据线和手机授权后重试。")
	}
	return out, nil
}

func Devices() ([]string, error) {
	out, err := adb("devices")
	if err != nil {
		return nil, err
	}
	var ready []string
	notice := "未发现设备，请检查无线连接或 USB 授权。"
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		switch fields[1] {
		case "device":
			ready = append(ready, fields[0])
		case "unauthorized":
			notice = "请解锁手机，允许这台电脑进行 USB 调试。"
		case "no":
			notice = "没有 USB 权限，请检查 Linux 的 udev 规则。"
		case "offline":
			notice = "手机处于离线状态，请重新连接。"
		}
	}
	if len(ready) == 0 {
		return nil, errors.New(notice)
	}
	return ready, nil
}

func Phone(serial string) (image.Image, error) {
	return Frame(context.Background(), serial)
}
func Frame(ctx context.Context, serial string) (image.Image, error) {
	data, err := adbContext(ctx, "", "-s", serial, "exec-out", "screencap", "-p")
	if err != nil {
		return nil, err
	}
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, errors.New("手机未返回有效的 PNG 截图。")
	}
	return img, nil
}

// DisplayID is a short, stable label for one ADB endpoint.
func DisplayID(serial string) string {
	digest := sha256.Sum256([]byte(serial))
	return fmt.Sprintf("%X", digest[:5])
}

func Mirror(serial string) error {
	return runScrcpy(context.Background(), serial, "--window-title", "RS10 · "+DisplayID(serial))
}

func Audio(ctx context.Context, serial string) error {
	return runScrcpy(ctx, serial, "--no-window", "--no-video", "--no-control", "--audio-source=output", "--require-audio")
}

func runScrcpy(ctx context.Context, serial string, args ...string) error {
	path, err := tool("scrcpy")
	if err != nil {
		return errors.New("请将 scrcpy 解压至程序旁的 scrcpy 文件夹。")
	}
	cmd := exec.CommandContext(ctx, path, append([]string{"-s", serial}, args...)...)
	cmd.Dir = filepath.Dir(path)
	if adbPath, err := tool("adb"); err == nil {
		cmd.Env = append(os.Environ(), "ADB="+adbPath)
	}
	configure(cmd)
	if err := cmd.Run(); err != nil {
		return errors.New("投屏失败，请检查 scrcpy 和设备连接。")
	}
	return nil
}
