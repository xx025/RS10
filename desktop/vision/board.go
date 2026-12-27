package vision

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/xx025/RS10/desktop/solver"
)

type Grid struct {
	Bounds, Screen image.Rectangle
	Board          solver.Board
}

func (g Grid) Center(i int) image.Point {
	r := g.Bounds
	return image.Pt(r.Min.X+(2*(i%solver.Width)+1)*r.Dx()/(2*solver.Width), r.Min.Y+(2*(i/solver.Width)+1)*r.Dy()/(2*solver.Height))
}

func longest(counts []int, threshold int) (start, end int) {
	first := 0
	for i, n := range counts {
		if n < threshold {
			first = i + 1
			continue
		}
		if i+1-first > end-start {
			start, end = first, i+1
		}
	}
	return
}

func green(p []byte) bool {
	return int(p[1]) > int(p[0])+34 && int(p[1]) > int(p[2])+10 && p[1] > 60
}

// Use projections of the table background to locate the grid. Only the
// recognition model assigns digits to occupied cells.
func locate(img *image.NRGBA) (Grid, error) {
	size := img.Bounds()
	rows, cols := make([]int, size.Dy()), make([]int, size.Dx())
	for y := range rows {
		line := img.Pix[y*img.Stride:]
		for x := range cols {
			if green(line[4*x:]) {
				rows[y]++
			}
		}
	}
	top, bottom := longest(rows, max(1, size.Dx()/10))
	for y := top; y < bottom; y++ {
		line := img.Pix[y*img.Stride:]
		for x := range cols {
			if green(line[4*x:]) {
				cols[x]++
			}
		}
	}
	left, right := longest(cols, max(1, (bottom-top)/9))
	w, h := right-left, bottom-top
	if w < 250 || h*100 < w*148 || h*100 > w*168 {
		return Grid{}, errors.New("未定位到绿色 16 × 10 棋盘，请打开对局并关闭弹窗。")
	}
	// Equal pitch in both axes, trimming the narrow outside rim.
	pitch := min(float64(w)/10.0, float64(h)/16)
	dx, dy := int(pitch*5), int(pitch*8)
	center := image.Pt((left+right)/2, (top+bottom)/2)
	return Grid{Screen: size, Bounds: image.Rect(-dx, -dy, dx, dy).Add(center)}, nil
}

func Read(ctx context.Context, src image.Image) (Grid, error) {
	return ReadWithProgress(ctx, src, nil)
}

func ReadWithProgress(ctx context.Context, src image.Image, report func(done, total int)) (Grid, error) {
	img := image.NewNRGBA(image.Rect(0, 0, src.Bounds().Dx(), src.Bounds().Dy()))
	draw.Draw(img, img.Bounds(), src, src.Bounds().Min, draw.Src)
	grid, err := locate(img)
	if err != nil {
		return Grid{}, err
	}
	var input bytes.Buffer
	var cells []int
	shapes := make([]glyph, 0, len(grid.Board))
	for i := range grid.Board {
		tile, blank, valid := grid.tile(img, i, 29)
		if blank {
			continue
		}
		if !valid {
			return Grid{}, fmt.Errorf("第 %d 行第 %d 列画面不完整，请待画面稳定后重试。", i/10+1, i%10+1)
		}
		input.Write(tile[:])
		shapes = append(shapes, centeredGlyph(tile))
		cells = append(cells, i)
	}
	if len(cells) == 0 {
		return grid, nil
	}
	results, err := recognize(ctx, &input, report)
	if err != nil {
		return Grid{}, err
	}
	input.Reset()
	var uncertainCells []int
	var votes [len(grid.Board)]int
	for j, i := range cells {
		p := results[j]
		votes[i] = neighborDigit(j, shapes, results)
		if (p.reliable() && votes[i] == 0) || (votes[i] != 0 && votes[i] == p.digit) {
			grid.Board[i] = byte(p.digit)
			continue
		}
		// Retry just this cell at two other scales on the same screenshot.
		for _, scale := range []int{26, 34} {
			tile, blank, valid := grid.tile(img, i, scale)
			if blank || !valid {
				return Grid{}, uncertain(i)
			}
			input.Write(tile[:])
		}
		uncertainCells = append(uncertainCells, i)
	}
	if len(uncertainCells) == 0 {
		return grid, nil
	}
	retries, err := recognize(ctx, &input, nil)
	if err != nil {
		return Grid{}, err
	}
	for j, i := range uncertainCells {
		small, large := retries[2*j], retries[2*j+1]
		if votes[i] != 0 {
			if (small.reliable() && small.digit == votes[i]) || (large.reliable() && large.digit == votes[i]) {
				grid.Board[i] = byte(votes[i])
				continue
			}
			return Grid{}, uncertain(i)
		}
		if !small.reliable() || !large.reliable() || small.digit != large.digit {
			return Grid{}, uncertain(i)
		}
		grid.Board[i] = byte(small.digit)
	}
	return grid, nil
}

func (grid Grid) tile(img *image.NRGBA, i, scale int) (tile [48 * 48]byte, blank, valid bool) {
	radius := grid.Bounds.Dx() * scale / 1000
	c := grid.Center(i)
	background, white := 0, 0
	for j := range tile {
		x := c.X - radius + (2*(j%48)+1)*radius/48
		y := c.Y - radius + (2*(j/48)+1)*radius/48
		p := img.Pix[y*img.Stride+x*4:]
		tile[j] = byte((int(p[0]) + 2*int(p[1]) + int(p[2])) / 4)
		if green(p) {
			background++
		}
		if tile[j] > 192 {
			white++
		}
	}

	return tile, background*100 > 96*len(tile), white*2 >= len(tile)
}

type prediction struct {
	digit      int
	confidence float64
}

func (p prediction) reliable() bool {
	return p.digit >= 1 && p.digit <= 9 && p.confidence >= 0.90 && p.confidence <= 1.001
}
func recognize(ctx context.Context, input *bytes.Buffer, report func(int, int)) ([]prediction, error) {
	count := input.Len() / (48 * 48)
	exe, err := os.Executable()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(filepath.Dir(exe), "ocr")
	cmd := exec.CommandContext(ctx, filepath.Join(dir, "read"), filepath.Join(dir, "inference.onnx"))
	cmd.Stdin = input
	output, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, errors.New("离线 OCR 启动失败，请检查 ocr 文件夹。")
	}
	scanner := bufio.NewScanner(output)
	predictions := make([]prediction, 0, count)
	for scanner.Scan() {
		var p prediction
		if _, err := fmt.Sscan(scanner.Text(), &p.digit, &p.confidence); err != nil || len(predictions) >= count {
			output.Close()
			cmd.Wait()
			return nil, errors.New("OCR 返回数据异常。")
		}
		predictions = append(predictions, p)
		if report != nil && (len(predictions)%16 == 0 || len(predictions) == count) {
			report(len(predictions), count)
		}
	}
	output.Close()
	if err := cmd.Wait(); err != nil {
		return nil, errors.New("离线 OCR 运行失败，请检查 ocr 文件夹。")
	}
	if scanner.Err() != nil || len(predictions) != count {
		return nil, errors.New("OCR 返回数据不完整。")
	}
	return predictions, nil
}

func uncertain(i int) error {
	return fmt.Errorf("第 %d 行第 %d 列多次识别仍不确定，请重新截图。", i/10+1, i%10+1)
}
