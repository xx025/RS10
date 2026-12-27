package device

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"math/rand/v2"
	"net"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Control runs a separate scrcpy control socket for the lifetime of a preview.
// The server unlinks its own jar. Unique names keep audio and other sessions independent.
func Control(ctx context.Context, serial string, ready func(*Controller)) error {
	adbPath, err := tool("adb")
	if err != nil {
		return err
	}
	client, err := tool("scrcpy")
	if err != nil {
		return err
	}
	server := filepath.Join(filepath.Dir(client), "scrcpy-server")
	versionCmd := exec.CommandContext(ctx, client, "--version")
	configure(versionCmd)
	out, err := versionCmd.Output()
	if err != nil {
		return err
	}
	fields := strings.Fields(string(out))
	if len(fields) < 2 || fields[0] != "scrcpy" || strings.Trim(fields[1], "0123456789.") != "" {
		return errors.New("无法识别 scrcpy 版本")
	}
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return err
	}
	defer listener.Close()
	id := fmt.Sprintf("%08x", rand.IntN(1<<30))
	socket := "localabstract:scrcpy_" + id
	jar := "/data/local/tmp/rs10-" + id + ".jar"
	port := fmt.Sprintf("tcp:%d", listener.Addr().(*net.TCPAddr).Port)
	if _, err = adbContext(ctx, "", "-s", serial, "reverse", "--no-rebind", socket, port); err != nil {
		return err
	}
	removeReverse := sync.OnceFunc(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		adbContext(cleanup, "", "-s", serial, "reverse", "--remove", socket)
	})
	defer removeReverse()
	// Clean up a partial push or failed launch before the server takes ownership.
	started := false
	defer func() {
		if !started {
			cleanup, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			adbContext(cleanup, "", "-s", serial, "shell", "rm", "-f", jar)
		}
	}()
	if _, err = adbContext(ctx, "", "-s", serial, "push", server, jar); err != nil {
		return err
	}
	session, stop := context.WithCancel(context.WithoutCancel(ctx))
	cmd := exec.CommandContext(session, adbPath, "-s", serial, "shell", "-T", "CLASSPATH="+jar, "app_process", "/",
		"com.genymobile.scrcpy.Server", fields[1], "scid="+id, "video=false", "audio=false", "control=true",
		"clipboard_autosync=false", "power_on=false", "send_device_meta=false")
	configure(cmd)
	if err = cmd.Start(); err != nil {
		stop()
		return err
	}
	done := make(chan struct{})
	go func() {
		cmd.Wait()
		listener.Close()
		close(done)
	}()
	defer func() { stop(); <-done }()
	stopAccept := context.AfterFunc(ctx, func() { listener.Close() })
	defer stopAccept()
	listener.SetDeadline(time.Now().Add(8 * time.Second))
	conn, err := listener.AcceptTCP()
	if err != nil {
		return err
	}
	listener.Close()
	started = true
	defer conn.Close()
	removeReverse()
	control := &Controller{queue: make(chan []byte, 32)}
	ready(control)
	var held []byte
	for {
		select {
		case <-done:
			return errors.New("手机控制服务已退出")
		case <-ctx.Done():
			if held != nil {
				held[1] = touchUp
				held[22], held[23] = 0, 0
				conn.SetWriteDeadline(time.Now().Add(100 * time.Millisecond))
				conn.Write(held)
			}
			return ctx.Err()
		case packet := <-control.queue:
			conn.SetWriteDeadline(time.Now().Add(500 * time.Millisecond))
			if _, err = conn.Write(packet); err != nil {
				return err
			}
			if packet[0] == 2 {
				held = packet
				if packet[1] == touchUp {
					held = nil
				}
			}
		}
	}
}

// Only the GUI thread submits events. Always reserve a slot for finger up.
type Controller struct {
	queue        chan []byte
	pressed      bool
	last, screen image.Point
}

const (
	touchDown byte = iota
	touchUp
	touchMove
)

func putPosition(dst []byte, pt, screen image.Point) {
	binary.BigEndian.PutUint32(dst, uint32(pt.X))
	binary.BigEndian.PutUint32(dst[4:], uint32(pt.Y))
	binary.BigEndian.PutUint16(dst[8:], uint16(screen.X))
	binary.BigEndian.PutUint16(dst[10:], uint16(screen.Y))
}

func (c *Controller) touch(action byte, pt image.Point) {
	packet := make([]byte, 32)
	packet[0], packet[1] = 2, action
	binary.BigEndian.PutUint64(packet[2:], ^uint64(1)) // scrcpy generic finger
	putPosition(packet[10:], pt, c.screen)
	if action != touchUp {
		packet[22], packet[23] = 255, 255
	}
	c.queue <- packet
	c.last = pt
	c.pressed = action != touchUp
}

func (c *Controller) Press(pt, screen image.Point) {
	if !c.pressed && len(c.queue) < cap(c.queue)-1 {
		c.screen = screen
		c.touch(touchDown, pt)
	}
}

func (c *Controller) Move(pt image.Point) {
	if !c.pressed || pt == c.last {
		return
	}
	if len(c.queue) >= cap(c.queue)-1 {
		c.last = pt
		return
	}
	c.touch(touchMove, pt)
}

func (c *Controller) Release() {
	if c.pressed {
		c.touch(touchUp, c.last)
	}
}

func (c *Controller) Scroll(pt, screen image.Point, delta float32) {
	if c.pressed || delta == 0 || len(c.queue) >= cap(c.queue)-1 {
		return
	}
	packet := make([]byte, 21)
	packet[0] = 3
	putPosition(packet[1:], pt, screen)
	binary.BigEndian.PutUint16(packet[15:], uint16(int16(max(-32768, min(32767, delta*2048)))))
	c.queue <- packet
}

func (c *Controller) Navigate(home bool) {
	if c.pressed || len(c.queue) >= cap(c.queue)-1 {
		return
	}
	key := byte(4) // Android BACK
	if home {
		key = 3
	}
	packet := make([]byte, 28)
	packet[5], packet[15], packet[19] = key, 1, key
	c.queue <- packet
}
