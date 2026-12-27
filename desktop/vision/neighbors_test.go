package vision

import "testing"

func TestNeighborDigit(t *testing.T) {
	shapes := make([]glyph, 7)
	results := make([]prediction, len(shapes))
	for i := range shapes {
		shapes[i][0] = 1
		results[i] = prediction{6, 0.998}
	}
	if neighborDigit(0, shapes[:5], results[:5]) != 0 {
		t.Fatal("cell counted itself as a fifth sample")
	}
	results[0] = prediction{6, 0.823693}
	if neighborDigit(0, shapes, results) != 6 {
		t.Fatal("expected same-board confirmation")
	}
	results[6] = prediction{8, 0.999}
	if neighborDigit(0, shapes, results) != 0 {
		t.Fatal("ambiguous shape should abstain")
	}
	results[6].confidence = 0.95
	results[5].confidence = 0.95
	if neighborDigit(0, shapes, results) != 0 {
		t.Fatal("weak samples must not vote")
	}
}
