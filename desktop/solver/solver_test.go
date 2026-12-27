package solver

import (
	"strings"
	"testing"
)

func TestReplay(t *testing.T) {
	b, err := Parse("0190000000" + strings.Repeat("0", 150))
	if err != nil {
		t.Fatal(err)
	}
	plan, err := replay(b, []byte("0 1 0 2"))
	if err != nil || plan.Score != 2 {
		t.Fatal(plan, err)
	}
	for _, line := range []string{"0 0 0 2", "0 1 0 2\n0 1 0 2", "0 1 0 1", "0 1 0 10", ""} {
		if _, err := replay(b, []byte(line)); err == nil {
			t.Fatal(line)
		}
	}
}
