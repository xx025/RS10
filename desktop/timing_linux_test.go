package main

import (
	"context"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xx025/RS10/desktop/device"
)

func TestPaceSelection(t *testing.T) {
	for i, p := range paces {
		if p.nearest() != i {
			t.Fatalf("pace %d maps to %d", i, p.nearest())
		}
	}
	custom := pace{dragMS: 100, pauseMS: 40, jitterLimit: 0}
	if paces[custom.nearest()].dragMS != 120 {
		t.Fatal("expected closest pace to include the pause")
	}
}

func TestTimingJitter(t *testing.T) {
	curve := timingCurve{}
	settings := defaultTiming()
	// 14 + 71, 41 + 28, 15 + 82 (mod 100).
	for step, want := range []int{85, 69, 97} {
		if got := curve.mixed(step); got != want {
			t.Fatalf("mixed(%d) = %d, want %d", step, got, want)
		}
	}
	if digitPair(piDigits, 99) != 91 || digitPair(eDigits, 99) != 47 {
		t.Fatal("wrong digit wraparound")
	}
	largest := 0
	for step := range 100 {
		ms := curve.sample(step, settings.dragMS, settings.jitterLimit, minDragMS, maxDragMS)
		largest = max(largest, ms)
		if ms < 45 || ms > 135 {
			t.Fatalf("default drag = %d ms", ms)
		}
		for _, base := range []int{minDragMS, maxDragMS} {
			if ms := curve.sample(step, base, 50, minDragMS, maxDragMS); ms < minDragMS || ms > maxDragMS {
				t.Fatalf("drag outside slider range: %d ms", ms)
			}
		}
		if curve.sample(step, 90, 0, minDragMS, maxDragMS) != 90 {
			t.Fatal("disabled jitter changed drag duration")
		}
	}
	if largest <= 99 {
		t.Fatal("jitter still capped at 10%")
	}
}

func TestPauseOnlyBetweenMoves(t *testing.T) {
	settings := defaultTiming()
	settings.pauseMS = maxPauseMS
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if err := settings.waitBeforeMove(ctx, 0, timingCurve{}); err != nil {
		t.Fatal(err)
	}
	if err := settings.waitBeforeMove(ctx, 1, timingCurve{}); err != context.DeadlineExceeded {
		t.Fatalf("pause ignored cancellation: %v", err)
	}
}

func TestPhoneTiming(t *testing.T) {
	settings := defaultTiming()
	if settings.budget != 8*time.Second || settings.dragMS != 90 {
		t.Fatal(settings)
	}
	if budget, ok := parseBudget("1.25"); !ok || budget != 1250*time.Millisecond {
		t.Fatal(budget)
	}
	for _, invalid := range []string{"0", "-1", "NaN", "Inf", ""} {
		if _, ok := parseBudget(invalid); ok {
			t.Fatal(invalid)
		}
	}
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	log := filepath.Join(dir, "commands")
	t.Setenv("LOG", log)
	if err := os.WriteFile(filepath.Join(dir, "adb"), []byte("#!/bin/sh\necho \"$4\" >> \"$LOG\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, ms := range []int{20, 30, 50, 70, 90, 1000} {
		if err := device.Drag(context.Background(), "test", "window", image.Pt(10, 20), image.Pt(30, 40), ms); err != nil {
			t.Fatal(err)
		}
	}
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	for _, ms := range []string{"20", "30", "50", "70", "90", "1000"} {
		if !strings.Contains(string(data), "input swipe 10 20 30 40 "+ms+";") {
			t.Fatal(string(data))
		}
	}
}
