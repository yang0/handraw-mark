package stickers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"

	"github.com/yang0/handraw-mark/internal/targets"
)

type StickerItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`
}

type StickerPack struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Builtin  bool          `json:"builtin"`
	Items    []StickerItem `json:"items"`
	Created  string        `json:"createdAt,omitempty"`
}

type packManifest struct {
	ID      string        `json:"id"`
	Name    string        `json:"name"`
	Items   []StickerItem `json:"items"`
	Created string        `json:"createdAt"`
}

func CustomRootDir() string {
	return filepath.Join(targets.ConfigDir(), "stickers")
}

// BuildGridPrompt produces an optimized sprite-sheet prompt for gpt-image-2.6
// so generated icons/emojis sit in a clean cols x rows grid on pure white for lossless auto-slicing.
func BuildGridPrompt(topic string, cols, rows int) string {
	if cols < 1 {
		cols = 3
	}
	if rows < 1 {
		rows = 3
	}
	total := cols * rows
	topic = strings.TrimSpace(topic)
	if topic == "" {
		topic = "cute expressive hand-drawn UI annotation icons and emojis"
	}
	return fmt.Sprintf(
		"A clean %dx%d sprite sheet grid containing exactly %d distinct hand-drawn sticker illustrations of: %s. "+
			"Each sticker is centered neatly inside its own equal-sized invisible grid cell with generous white margin around every sticker, "+
			"strictly NO grid lines, NO borders, NO frames, NO text labels or numbers. "+
			"Warm hand-inked marker outline with charming pastel watercolor fills, consistent kawaii sketchbook illustration style, "+
			"pure flat solid #FFFFFF white background, crisp high-resolution vector-like sticker cutouts.",
		cols, rows, total, topic,
	)
}

// SliceSpriteSheet divides a sprite sheet image into cols x rows tiles, optionally removes solid
// light/corner background via border flood-fill with soft anti-aliased edges, trims empty padding,
// and returns individual crisp PNG images.
func SliceSpriteSheet(sheetBytes []byte, cols, rows int, padRatio float64, removeBG bool) ([][]byte, error) {
	if cols < 1 || cols > 8 || rows < 1 || rows > 8 {
		return nil, fmt.Errorf("行列数必须在 1~8 之间（当前 %dx%d）", cols, rows)
	}
	if padRatio < 0 {
		padRatio = 0
	}
	if padRatio > 0.2 {
		padRatio = 0.2
	}
	src, _, err := image.Decode(bytes.NewReader(sheetBytes))
	if err != nil {
		return nil, fmt.Errorf("decode sprite sheet: %w", err)
	}
	b := src.Bounds()
	totalW := b.Dx()
	totalH := b.Dy()
	if totalW < cols*16 || totalH < rows*16 {
		return nil, errors.New("合图分辨率过小，无法裁剪")
	}

	cellW := float64(totalW) / float64(cols)
	cellH := float64(totalH) / float64(rows)
	var out [][]byte

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			x0 := b.Min.X + int(math.Round(float64(c)*cellW+cellW*padRatio))
			y0 := b.Min.Y + int(math.Round(float64(r)*cellH+cellH*padRatio))
			x1 := b.Min.X + int(math.Round(float64(c+1)*cellW-cellW*padRatio))
			y1 := b.Min.Y + int(math.Round(float64(r+1)*cellH-cellH*padRatio))
			if x1 <= x0+8 || y1 <= y0+8 {
				continue
			}

			tile := extractRGBA(src, image.Rect(x0, y0, x1, y1))
			if removeBG {
				floodRemoveBackground(tile)
			}
			trimmed, empty := trimTransparent(tile, 0.06)
			if empty {
				continue
			}

			var buf bytes.Buffer
			if err := png.Encode(&buf, trimmed); err != nil {
				return nil, err
			}
			out = append(out, buf.Bytes())
		}
	}
	if len(out) == 0 {
		return nil, errors.New("未裁剪出有效内容，请调整行列或关闭去底色重试")
	}
	return out, nil
}

func extractRGBA(src image.Image, rect image.Rectangle) *image.RGBA {
	w, h := rect.Dx(), rect.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, y, color.NRGBAModel.Convert(src.At(rect.Min.X+x, rect.Min.Y+y)))
		}
	}
	return dst
}

// floodRemoveBackground removes uniform border background (white/cream/pastel) via 4-connected BFS
// starting from all edge pixels so internal white highlights inside stickers stay intact!
func floodRemoveBackground(img *image.RGBA) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	if w < 4 || h < 4 {
		return
	}
	// Sample average background color from the 4 corners
	corners := []image.Point{{1, 1}, {w - 2, 1}, {1, h - 2}, {w - 2, h - 2}}
	var sumR, sumG, sumB int
	var opaqueCorners int
	for _, pt := range corners {
		c := img.RGBAAt(pt.X, pt.Y)
		if c.A < 30 {
			// Already transparent background
			return
		}
		sumR += int(c.R)
		sumG += int(c.G)
		sumB += int(c.B)
		opaqueCorners++
	}
	if opaqueCorners == 0 {
		return
	}
	bgR := float64(sumR) / float64(opaqueCorners)
	bgG := float64(sumG) / float64(opaqueCorners)
	bgB := float64(sumB) / float64(opaqueCorners)

	colorDist := func(c color.RGBA) float64 {
		dr := float64(c.R) - bgR
		dg := float64(c.G) - bgG
		db := float64(c.B) - bgB
		return math.Sqrt(dr*dr + dg*dg + db*db)
	}

	const hardThresh = 24.0
	const softThresh = 48.0

	visited := make([]bool, w*h)
	queue := make([]int, 0, (w+h)*2)
	push := func(x, y int) {
		idx := y*w + x
		if visited[idx] {
			return
		}
		c := img.RGBAAt(x, y)
		if colorDist(c) <= hardThresh {
			visited[idx] = true
			queue = append(queue, idx)
		}
	}

	for x := 0; x < w; x++ {
		push(x, 0)
		push(x, h-1)
	}
	for y := 0; y < h; y++ {
		push(0, y)
		push(w-1, y)
	}

	for head := 0; head < len(queue); head++ {
		idx := queue[head]
		x, y := idx%w, idx/w
		img.SetRGBA(x, y, color.RGBA{0, 0, 0, 0})

		if x > 0 {
			push(x-1, y)
		}
		if x+1 < w {
			push(x+1, y)
		}
		if y > 0 {
			push(x, y-1)
		}
		if y+1 < h {
			push(x, y+1)
		}
	}

	// Soft 1px feathering on pixels adjacent to removed background for smooth anti-aliased edges
	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			idx := y*w + x
			if visited[idx] {
				continue
			}
			if !(visited[idx-1] || visited[idx+1] || visited[idx-w] || visited[idx+w]) {
				continue
			}
			c := img.RGBAAt(x, y)
			d := colorDist(c)
			if d < softThresh {
				alpha := uint8(math.Round(float64(c.A) * ((d - hardThresh) / (softThresh - hardThresh))))
				img.SetRGBA(x, y, color.RGBA{c.R, c.G, c.B, alpha})
			}
		}
	}
}

func trimTransparent(img *image.RGBA, marginRatio float64) (*image.RGBA, bool) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	minX, minY := w, h
	maxX, maxY := -1, -1
	opaqueCount := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if img.RGBAAt(x, y).A > 20 {
				opaqueCount++
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if opaqueCount < 25 || maxX < minX || maxY < minY {
		return nil, true
	}
	cw := maxX - minX + 1
	ch := maxY - minY + 1
	pad := int(math.Round(float64(max(cw, ch)) * marginRatio))
	if pad < 4 {
		pad = 4
	}
	outW := cw + pad*2
	outH := ch + pad*2
	dst := image.NewRGBA(image.Rect(0, 0, outW, outH))
	for y := 0; y < ch; y++ {
		for x := 0; x < cw; x++ {
			dst.SetRGBA(x+pad, y+pad, img.RGBAAt(minX+x, minY+y))
		}
	}
	return dst, false
}

var slugRe = regexp.MustCompile(`[^a-zA-Z0-9\p{Han}_-]+`)

func SaveCustomPack(packName string, tiles [][]byte) (*StickerPack, error) {
	if len(tiles) == 0 {
		return nil, errors.New("no tiles to save")
	}
	packName = strings.TrimSpace(packName)
	if packName == "" {
		packName = "手绘贴纸包 " + time.Now().Format("1504")
	}
	now := time.Now()
	packID := fmt.Sprintf("pack-%d", now.UnixMilli())
	dir := filepath.Join(CustomRootDir(), packID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}

	items := make([]StickerItem, 0, len(tiles))
	for i, pngBytes := range tiles {
		fname := fmt.Sprintf("s-%02d.png", i+1)
		if err := os.WriteFile(filepath.Join(dir, fname), pngBytes, 0o644); err != nil {
			return nil, err
		}
		items = append(items, StickerItem{
			ID:   fmt.Sprintf("%s-%02d", packID, i+1),
			Name: fmt.Sprintf("%s #%d", packName, i+1),
			URL:  fmt.Sprintf("/api/stickers/file/%s/%s", packID, fname),
		})
	}
	mf := packManifest{
		ID:      packID,
		Name:    packName,
		Items:   items,
		Created: now.Format(time.RFC3339),
	}
	b, _ := json.MarshalIndent(&mf, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "pack.json"), b, 0o644); err != nil {
		return nil, err
	}
	return &StickerPack{
		ID:      mf.ID,
		Name:    mf.Name,
		Builtin: false,
		Items:   mf.Items,
		Created: mf.Created,
	}, nil
}

func DeleteCustomPack(packID string) error {
	clean := filepath.Clean(packID)
	if clean == "" || clean == "." || strings.Contains(clean, "..") || strings.ContainsAny(clean, `/\`) {
		return errors.New("invalid pack id")
	}
	return os.RemoveAll(filepath.Join(CustomRootDir(), clean))
}

func ReadCustomFile(packID, fileName string) ([]byte, error) {
	if strings.Contains(packID, "..") || strings.ContainsAny(packID, `/\`) ||
		strings.Contains(fileName, "..") || strings.ContainsAny(fileName, `/\`) {
		return nil, errors.New("invalid sticker path")
	}
	return os.ReadFile(filepath.Join(CustomRootDir(), packID, fileName))
}

// ListAllPacks merges embedded built-in sticker packs from webFS/stickers/ with user custom packs on disk.
func ListAllPacks(webFS fs.FS) []StickerPack {
	var packs []StickerPack

	// 1. Load built-in packs from embedded web/stickers/manifest.json
	if webFS != nil {
		if b, err := fs.ReadFile(webFS, "stickers/manifest.json"); err == nil {
			var builtins []StickerPack
			if json.Unmarshal(b, &builtins) == nil {
				for i := range builtins {
					builtins[i].Builtin = true
				}
				packs = append(packs, builtins...)
			}
		}
	}

	// 2. Load custom user packs from ~/.handraw-mark/stickers/
	entries, err := os.ReadDir(CustomRootDir())
	if err == nil {
		var custom []StickerPack
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			b, err := os.ReadFile(filepath.Join(CustomRootDir(), e.Name(), "pack.json"))
			if err != nil {
				continue
			}
			var mf packManifest
			if json.Unmarshal(b, &mf) == nil && len(mf.Items) > 0 {
				custom = append(custom, StickerPack{
					ID:      mf.ID,
					Name:    mf.Name,
					Builtin: false,
					Items:   mf.Items,
					Created: mf.Created,
				})
			}
		}
		sort.Slice(custom, func(i, j int) bool { return custom[i].Created > custom[j].Created })
		packs = append(packs, custom...)
	}
	return packs
}
