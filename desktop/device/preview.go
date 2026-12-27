package device

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"os/exec"
	"strings"
	"time"
)

// Preview streams video through a pipe. Android limits each recording session.
func Preview(ctx context.Context, serial string, push func(image.Image, image.Point)) error {
	adbPath, err := tool("adb")
	if err != nil {
		return errors.New("无法找到 ADB。")
	}
	decoder, err := tool("ffmpeg")
	if err != nil {
		return errors.New("实时预览需要 FFmpeg。")
	}
	var screen image.Point
	// A static display may emit only one H.264 packet. Give the decoder
	// a current still to display while it waits for the next packet.
	initial, stop := context.WithTimeout(ctx, 3*time.Second)
	img, err := Frame(initial, serial)
	stop()
	if err == nil {
		screen = img.Bounds().Size()
		push(img, screen)
	} else if data, err := adbContext(ctx, "", "-s", serial, "shell", "wm size"); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			var kind string
			var size image.Point
			if n, _ := fmt.Sscanf(line, "%s size: %dx%d", &kind, &size.X, &size.Y); n == 3 && size.X > 0 && size.Y > 0 {
				screen = size
			}
		}
	}
	w, h := 432, 960
	if screen.X > 0 && screen.Y > 0 {
		w = max(16, 960*min(screen.X, screen.Y)/max(screen.X, screen.Y)/16*16)
		if screen.X > screen.Y {
			w, h = h, w
		}
	}
	for ctx.Err() == nil {
		start := time.Now()
		err := videoSession(ctx, adbPath, decoder, serial, w, h, func(frame image.Image) { push(frame, screen) })
		if err != nil || time.Since(start) < 170*time.Second {
			return errors.New("实时预览已中断，请检查手机连接后重试。")
		}
	}
	return ctx.Err()
}

func videoSession(parent context.Context, adbPath, decoder, serial string, w, h int, push func(image.Image)) error {
	ctx, cancel := context.WithTimeout(parent, 185*time.Second)
	defer cancel()
	src := exec.CommandContext(ctx, adbPath, "-s", serial, "shell", "-T", "screenrecord", "--size", fmt.Sprintf("%dx%d", w, h), "--bit-rate", "2000000", "--time-limit", "175", "--output-format=h264", "-")
	configure(src)
	video, err := src.StdoutPipe()
	if err != nil {
		return err
	}
	defer video.Close()
	dec := exec.CommandContext(ctx, decoder, "-loglevel", "error", "-probesize", "32", "-analyzeduration", "0", "-flags", "low_delay", "-threads", "1", "-f", "h264", "-i", "pipe:0", "-fps_mode", "passthrough", "-pix_fmt", "rgba", "-f", "rawvideo", "pipe:1")
	configure(dec)
	dec.Stdin = video
	frames, err := dec.StdoutPipe()
	if err != nil {
		return err
	}
	if err := dec.Start(); err != nil {
		return err
	}
	if err := src.Start(); err != nil {
		cancel()
		dec.Wait()
		return err
	}
	video.Close()
	buf := make([]byte, w*h*4)
	var next time.Time
	for {
		if _, err = io.ReadFull(frames, buf); err != nil {
			break
		}
		if time.Now().Before(next) {
			continue
		}
		next = time.Now().Add(time.Second / 20)
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		copy(img.Pix, buf)
		push(img)
	}
	decodeErr := dec.Wait()
	cancel()
	src.Wait()
	return decodeErr
}
