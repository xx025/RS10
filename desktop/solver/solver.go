package solver

import (
	"fmt"
	"strings"
	"unicode"
)

const Width = 10
const Height = 16

type Board [Width * Height]byte
type Move struct{ From, To int }
type Plan struct {
	Moves []Move
	Score int
}

func Parse(s string) (Board, error) {
	var board Board
	n := 0
	for _, c := range s {
		if unicode.IsSpace(c) || strings.ContainsRune(",，[]", c) {
			continue
		}
		if c < '0' || c > '9' {
			return Board{}, fmt.Errorf("发现无效字符 %q，请输入数字。", c)
		}
		if n < len(board) {
			board[n] = byte(c - '0')
		}
		n++
	}
	if n != len(board) {
		return Board{}, fmt.Errorf("已输入 %d 格，需要 160 格。", n)
	}
	return board, nil
}

func (m Move) String() string {
	return fmt.Sprintf("(%d, %d) → (%d, %d)", m.From/Width+1, m.From%Width+1, m.To/Width+1, m.To%Width+1)
}

func (b *Board) Clear(m Move) int {
	left, right := m.From%Width, m.To%Width
	count := 0
	for y := m.From / Width; y <= m.To/Width; y++ {
		for x := min(left, right); x <= max(left, right); x++ {
			i := y*Width + x
			if b[i] != 0 {
				count++
				b[i] = 0
			}
		}
	}
	return count
}

// Each valid rectangle has a nonempty diagonal. Accumulate column sums
// for each row band, stopping once a span exceeds the target.
func (b *Board) candidates(dst []Move) []Move {
	dst = dst[:0]
	for top := 0; top < Height; top++ {
		var sums [Width]int
		for bottom := top; bottom < Height; bottom++ {
			for x := range Width {
				sums[x] += int(b[bottom*Width+x])
			}
			for left := 0; left < Width; left++ {
				if sums[left] == 0 {
					continue
				}
				total := 0
				for right := left; right < Width; right++ {
					total += sums[right]
					if total > 10 {
						break
					}
					if total != 10 {
						continue
					}
					a, c := top*Width+left, bottom*Width+right
					if b[a] != 0 && b[c] != 0 {
						dst = append(dst, Move{a, c})
					} else {
						a, c = top*Width+right, bottom*Width+left
						if b[a] != 0 && b[c] != 0 {
							dst = append(dst, Move{a, c})
						}
					}
					break
				}
			}
		}
	}
	return dst
}
