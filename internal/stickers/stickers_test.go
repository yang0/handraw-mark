package stickers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/yang0/handraw-mark/internal/aigen"
)

func TestSliceSpriteSheetWithBackgroundRemoval(t *testing.T) {
	// Create a synthetic 2x2 white-background sprite sheet with 4 distinct colored circles
	img := image.NewRGBA(image.Rect(0, 0, 200, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 200; x++ {
			img.SetRGBA(x, y, color.RGBA{255, 255, 255, 255})
		}
	}
	centers := [][2]int{{50, 50}, {150, 50}, {50, 150}, {150, 150}}
	colors := []color.RGBA{
		{201, 59, 43, 255},
		{37, 99, 235, 255},
		{31, 122, 77, 255},
		{217, 119, 6, 255},
	}
	for i, c := range centers {
		for dy := -24; dy <= 24; dy++ {
			for dx := -24; dx <= 24; dx++ {
				if dx*dx+dy*dy <= 24*24 {
					img.SetRGBA(c[0]+dx, c[1]+dy, colors[i])
				}
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode sheet: %v", err)
	}

	tiles, err := SliceSpriteSheet(buf.Bytes(), 2, 2, 0.02, true)
	if err != nil {
		t.Fatalf("SliceSpriteSheet: %v", err)
	}
	if len(tiles) != 4 {
		t.Fatalf("expected 4 sliced tiles, got %d", len(tiles))
	}
	decoded, err := png.Decode(bytes.NewReader(tiles[0]))
	if err != nil {
		t.Fatalf("decode tile 0: %v", err)
	}
	// Corner pixel of trimmed tile should be transparent
	_, _, _, a := decoded.At(0, 0).RGBA()
	if a != 0 {
		t.Fatalf("expected transparent corner pixel after flood removal, got alpha=%d", a)
	}
}

func TestGenerateBuiltinStickers(t *testing.T) {
	outDir := os.Getenv("GEN_BUILTIN_STICKERS_DIR")
	if outDir == "" {
		return
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	specs := []struct {
		id     string
		name   string
		prompt string
		labels []string
	}{
		{
			id:   "builtin-icons",
			name: "手绘常用标注 Icon",
			prompt: "A clean 3x3 sprite sheet grid of 9 distinct hand-drawn annotation icons on pure flat solid #FFFFFF white background, strictly NO grid lines, NO borders, NO text: " +
				"Row 1: thumbs up, bright flame, glowing lightbulb. " +
				"Row 2: green checkmark badge, warning triangle exclamation, launching rocket. " +
				"Row 3: cute red heart, golden sparkling star, bullseye target with arrow. " +
				"Warm sketchbook marker ink outlines with vibrant pastel watercolor fills, generous white padding around every icon.",
			labels: []string{"点赞", "重点火热", "灵感灯泡", "已完成", "注意警告", "火箭加速", "喜欢收藏", "精选星星", "精准目标"},
		},
		{
			id:   "builtin-emoji",
			name: "手绘柴犬萌表情包",
			prompt: "A clean 3x3 sprite sheet grid of 9 distinct cute hand-drawn Shiba Inu dog reaction emoji stickers on pure flat solid #FFFFFF white background, strictly NO grid lines, NO borders, NO text: " +
				"Row 1: happy laughing face, holding a little red heart, curious thinking with question mark. " +
				"Row 2: amazed starry eyes, cheering fist pump, blushing shy smile. " +
				"Row 3: nervous sweat drop, cool sunglasses smirk, giving an OK paw sign. " +
				"Charming kawaii sketchbook marker ink outlines with warm pastel watercolor shading, generous white padding around every character.",
			labels: []string{"开心大笑", "比心点赞", "好奇思考", "星星眼震撼", "加油打气", "害羞微笑", "擦汗尴尬", "酷炫墨镜", "OK没问题"},
		},
	}

	var packs []StickerPack
	for _, sp := range specs {
		var sheet []byte
		var err error
		if artDir := os.Getenv("GEN_BUILTIN_STICKERS_PREVIEW"); artDir != "" {
			if cached, rErr := os.ReadFile(filepath.Join(artDir, sp.id+"-sheet.png")); rErr == nil && len(cached) > 0 {
				sheet = cached
				t.Logf("Reusing cached sprite sheet for %s", sp.name)
			}
		}
		if len(sheet) == 0 {
			t.Logf("Generating sprite sheet for %s ...", sp.name)
			sheet, err = aigen.GenerateImage(context.Background(), aigen.DefaultConfig(), sp.prompt, "1024x1024")
			if err != nil {
				t.Fatalf("GenerateImage %s: %v", sp.id, err)
			}
			if artDir := os.Getenv("GEN_BUILTIN_STICKERS_PREVIEW"); artDir != "" {
				_ = os.WriteFile(filepath.Join(artDir, sp.id+"-sheet.png"), sheet, 0o644)
			}
		}
		tiles, err := SliceSpriteSheet(sheet, 3, 3, 0.02, true)
		if err != nil {
			t.Fatalf("SliceSpriteSheet %s: %v", sp.id, err)
		}
		t.Logf("Sliced %d tiles for %s", len(tiles), sp.id)

		subDir := filepath.Join(outDir, sp.id)
		if err := os.MkdirAll(subDir, 0o755); err != nil {
			t.Fatalf("mkdir subdir: %v", err)
		}
		var items []StickerItem
		for i, pngBytes := range tiles {
			fname := fmt.Sprintf("%02d.png", i+1)
			if err := os.WriteFile(filepath.Join(subDir, fname), pngBytes, 0o644); err != nil {
				t.Fatalf("write tile: %v", err)
			}
			lbl := fmt.Sprintf("%s %d", sp.name, i+1)
			if i < len(sp.labels) {
				lbl = sp.labels[i]
			}
			items = append(items, StickerItem{
				ID:   fmt.Sprintf("%s-%02d", sp.id, i+1),
				Name: lbl,
				URL:  fmt.Sprintf("/stickers/%s/%s", sp.id, fname),
			})
		}
		packs = append(packs, StickerPack{
			ID:      sp.id,
			Name:    sp.name,
			Builtin: true,
			Items:   items,
		})
	}

	b, _ := json.MarshalIndent(packs, "", "  ")
	if err := os.WriteFile(filepath.Join(outDir, "manifest.json"), b, 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
}
