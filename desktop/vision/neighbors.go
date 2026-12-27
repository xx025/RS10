package vision

import "math"

type glyph [48 * 48]float32

// Center on the dark strokes, then normalize ink intensity for cosine similarity.
func centeredGlyph(tile [48 * 48]byte) glyph {
	var xSum, ySum, count int
	for i, pixel := range tile {
		if pixel < 135 {
			xSum += i % 48
			ySum += i / 48
			count++
		}
	}
	var result glyph
	if count == 0 {
		return result
	}
	dx := 23.5 - float64(xSum)/float64(count)
	dy := 23.5 - float64(ySum)/float64(count)
	left, top := int(math.Floor(dx)), int(math.Floor(dy))
	fx, fy := float32(dx-float64(left)), float32(dy-float64(top))
	for i, pixel := range tile {
		ink := float32(255 - pixel)
		for row, wy := range [2]float32{1 - fy, fy} {
			for col, wx := range [2]float32{1 - fx, fx} {
				x, y := i%48+left+col, i/48+top+row
				if x >= 0 && x < 48 && y >= 0 && y < 48 {
					result[y*48+x] += ink * wx * wy
				}
			}
		}
	}
	var norm float64
	for _, v := range result {
		norm += float64(v * v)
	}
	if norm > 0 {
		scale := float32(1 / math.Sqrt(norm))
		for i := range result {
			result[i] *= scale
		}
	}
	return result
}

// Only original OCR predictions may vote. A tie or a close rival abstains.
func neighborDigit(index int, shapes []glyph, predictions []prediction) int {
	var best [10][5]float32
	for j, p := range predictions {
		if j == index || !p.reliable() || p.confidence < 0.99 {
			continue
		}
		var score float32
		for k, v := range shapes[index] {
			score += v * shapes[j][k]
		}
		top := &best[p.digit]
		for k := range top {
			if score > top[k] {
				score, top[k] = top[k], score
			}
		}
	}
	for digit, scores := range best {
		if scores[4] < 0.97 {
			continue
		}
		for other, rival := range best {
			if other != digit && scores[4]-rival[0] < 0.03 {
				return 0
			}
		}
		return digit
	}
	return 0
}
