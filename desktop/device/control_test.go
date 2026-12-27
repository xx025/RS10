package device

import (
	"encoding/binary"
	"image"
	"testing"
)

func TestControlReleaseUnderLoad(t *testing.T) {
	c := &Controller{queue: make(chan []byte, 4)}
	screen := image.Pt(1260, 2800)
	c.Press(image.Pt(630, 1400), screen)
	for i := 1; i <= 100; i++ {
		c.Move(image.Pt(i, i))
	}
	c.Release()
	c.Release()
	if len(c.queue) != 4 || c.pressed {
		t.Fatal("missing release")
	}
	for _, action := range []byte{0, 2, 2, 1} {
		packet := <-c.queue
		if len(packet) != 32 || packet[0] != 2 || packet[1] != action || binary.BigEndian.Uint16(packet[18:]) != 1260 || binary.BigEndian.Uint16(packet[20:]) != 2800 {
			t.Fatalf("invalid touch %x", packet)
		}
		if (binary.BigEndian.Uint16(packet[22:]) == 0) != (action == 1) {
			t.Fatal("incorrect pressure")
		}
	}
	c.Navigate(false)
	c.Navigate(true)
	c.Scroll(image.Pt(10, 10), screen, -1)
	for _, key := range []byte{4, 3} {
		packet := <-c.queue
		if len(packet) != 28 || packet[5] != key || packet[15] != 1 || packet[19] != key {
			t.Fatalf("invalid key %x", packet)
		}
	}
	scroll := <-c.queue
	if len(scroll) != 21 || scroll[0] != 3 || int16(binary.BigEndian.Uint16(scroll[15:])) != -2048 {
		t.Fatalf("invalid wheel %x", scroll)
	}
}
