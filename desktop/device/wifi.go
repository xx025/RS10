package device

import (
	"errors"
	"net/netip"
	"strings"
)

func Wireless(address, code string, pair bool) error {
	addr, err := netip.ParseAddrPort(strings.TrimSpace(address))
	if err != nil || addr.Port() == 0 || addr.Addr().IsUnspecified() || addr.Addr().IsMulticast() {
		return errors.New("请输入手机显示的 IP 地址和端口，例如 192.168.1.8:37001。")
	}
	if pair {
		code = strings.TrimSpace(code)
		if len(code) != 6 || strings.Trim(code, "0123456789") != "" {
			return errors.New("请输入 6 位数字配对码。")
		}
		data, err := runADB(code+"\n", "pair", addr.String())
		if err != nil || !strings.Contains(string(data), "Successfully paired") {
			return errors.New("配对失败，请重新打开配对弹窗，核对端口和配对码。")
		}
		return nil
	}
	data, err := adb("connect", addr.String())
	status := strings.TrimSpace(string(data))
	connected := strings.HasPrefix(status, "connected to ") || strings.HasPrefix(status, "already connected to ")
	if err != nil || !connected {
		return errors.New("连接失败，请核对无线调试主页的连接端口和网络。")
	}
	return nil
}
