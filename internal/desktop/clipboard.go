package desktop

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"

	"github.com/yang0/handraw-mark/internal/i18n"
	"github.com/yang0/handraw-mark/internal/server"
)

func isPNGBytes(b []byte) bool {
	return len(b) >= 8 && string(b[:8]) == "\x89PNG\r\n\x1a\n"
}

// buildDIBFromPNG decodes image bytes into a bottom-up 24-bit BI_RGB CF_DIB payload
// (compositing any transparent pixels onto white for legacy apps) alongside clean PNG bytes
// for modern apps reading the registered "PNG" clipboard format.
func buildDIBFromPNG(imgBytes []byte) (dib []byte, pngOut []byte, width, height int, err error) {
	if len(imgBytes) == 0 {
		return nil, nil, 0, 0, errors.New("empty image bytes")
	}
	img, _, err := image.Decode(bytes.NewReader(imgBytes))
	if err != nil {
		return nil, nil, 0, 0, fmt.Errorf("decode image for clipboard: %w", err)
	}
	bounds := img.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w <= 0 || h <= 0 {
		return nil, nil, 0, 0, fmt.Errorf("invalid image dimensions %dx%d", w, h)
	}

	if isPNGBytes(imgBytes) {
		pngOut = imgBytes
	} else {
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return nil, nil, 0, 0, fmt.Errorf("encode png for clipboard: %w", err)
		}
		pngOut = buf.Bytes()
	}

	const headerSize = 40 // BITMAPINFOHEADER
	stride := (w*3 + 3) &^ 3
	pixelBytes := stride * h
	dib = make([]byte, headerSize+pixelBytes)
	binary.LittleEndian.PutUint32(dib[0:4], headerSize)
	binary.LittleEndian.PutUint32(dib[4:8], uint32(int32(w)))
	binary.LittleEndian.PutUint32(dib[8:12], uint32(int32(h))) // positive = bottom-up
	binary.LittleEndian.PutUint16(dib[12:14], 1)               // biPlanes
	binary.LittleEndian.PutUint16(dib[14:16], 24)              // biBitCount
	binary.LittleEndian.PutUint32(dib[16:20], 0)               // BI_RGB
	binary.LittleEndian.PutUint32(dib[20:24], uint32(pixelBytes))

	switch src := img.(type) {
	case *image.RGBA:
		for y := 0; y < h; y++ {
			srcOff := src.PixOffset(bounds.Min.X, bounds.Min.Y+y)
			dstOff := headerSize + (h-1-y)*stride
			for x := 0; x < w; x++ {
				si := srcOff + x*4
				r, g, b, a := src.Pix[si], src.Pix[si+1], src.Pix[si+2], src.Pix[si+3]
				if a < 255 {
					inv := 255 - a
					if int(r)+int(inv) > 255 {
						r = 255
					} else {
						r += inv
					}
					if int(g)+int(inv) > 255 {
						g = 255
					} else {
						g += inv
					}
					if int(b)+int(inv) > 255 {
						b = 255
					} else {
						b += inv
					}
				}
				di := dstOff + x*3
				dib[di] = b
				dib[di+1] = g
				dib[di+2] = r
			}
		}
	case *image.NRGBA:
		for y := 0; y < h; y++ {
			srcOff := src.PixOffset(bounds.Min.X, bounds.Min.Y+y)
			dstOff := headerSize + (h-1-y)*stride
			for x := 0; x < w; x++ {
				si := srcOff + x*4
				r, g, b, a := src.Pix[si], src.Pix[si+1], src.Pix[si+2], src.Pix[si+3]
				if a < 255 {
					aa := uint32(a)
					inv := 255 - aa
					r = uint8((uint32(r)*aa + 255*inv + 127) / 255)
					g = uint8((uint32(g)*aa + 255*inv + 127) / 255)
					b = uint8((uint32(b)*aa + 255*inv + 127) / 255)
				}
				di := dstOff + x*3
				dib[di] = b
				dib[di+1] = g
				dib[di+2] = r
			}
		}
	default:
		for y := 0; y < h; y++ {
			dstOff := headerSize + (h-1-y)*stride
			for x := 0; x < w; x++ {
				r16, g16, b16, a16 := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
				if a16 < 0xffff {
					inv := 0xffff - a16
					r16 = min(0xffff, r16+inv)
					g16 = min(0xffff, g16+inv)
					b16 = min(0xffff, b16+inv)
				}
				di := dstOff + x*3
				dib[di] = uint8(b16 >> 8)
				dib[di+1] = uint8(g16 >> 8)
				dib[di+2] = uint8(r16 >> 8)
			}
		}
	}

	return dib, pngOut, w, h, nil
}

func isGIFBytes(b []byte) bool {
	return len(b) >= 6 && (string(b[:6]) == "GIF87a" || string(b[:6]) == "GIF89a")
}

// copyGIFBytes writes an animated GIF into a persistent temp clip directory and places it
// on the OS clipboard as a file drop (CF_HDROP on Windows, POSIX file on macOS) so chat apps,
// browsers, and Explorer paste the full animated GIF instead of flattening it to a static bitmap.
func copyGIFBytes(gifBytes []byte) error {
	clipDir := filepath.Join(os.TempDir(), "handraw-mark-clip")
	if err := os.MkdirAll(clipDir, 0o755); err != nil {
		return err
	}
	pruneOldClipFiles(clipDir, 30*time.Minute)

	stamp := strings.ReplaceAll(time.Now().Format("20060102-150405.000"), ".", "-")
	gifPath := filepath.Join(clipDir, fmt.Sprintf("handraw-mark-%s.gif", stamp))
	if err := os.WriteFile(gifPath, gifBytes, 0o644); err != nil {
		return err
	}

	switch runtime.GOOS {
	case "windows":
		if err := setClipboardFileDropWindows([]string{gifPath}); err != nil {
			return fmt.Errorf("clipboard gif copy failed: %w", err)
		}
		return nil
	case "darwin":
		escaped := strings.ReplaceAll(gifPath, `"`, `\"`)
		script := fmt.Sprintf(`set the clipboard to POSIX file "%s"`, escaped)
		cmd := exec.Command("osascript", "-e", script)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("clipboard gif copy failed: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		return nil
	default:
		cmd := exec.Command("xclip", "-selection", "clipboard", "-t", "image/gif", "-i", gifPath)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("clipboard gif copy failed: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
}

func pruneOldClipFiles(dir string, maxAge time.Duration) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	cutoff := time.Now().Add(-maxAge)
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		if info, err := ent.Info(); err == nil && info.ModTime().Before(cutoff) {
			_ = os.Remove(filepath.Join(dir, ent.Name()))
		}
	}
}

// CopyImageBytes copies PNG or animated GIF bytes directly into the system clipboard (Windows/macOS).
func CopyImageBytes(imgBytes []byte) error {
	if isGIFBytes(imgBytes) {
		return copyGIFBytes(imgBytes)
	}
	if runtime.GOOS == "windows" {
		return setClipboardPNGWindows(imgBytes)
	}

	tmp, err := os.CreateTemp("", "handraw-mark-clip-*.png")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(imgBytes); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	_ = tmp.Close()
	defer os.Remove(tmpPath)

	switch runtime.GOOS {
	case "darwin":
		script := fmt.Sprintf(`set the clipboard to (read (POSIX file "%s") as «class PNGf»)`, tmpPath)
		cmd := exec.Command("osascript", "-e", script)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("clipboard copy failed: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		return nil
	default:
		cmd := exec.Command("xclip", "-selection", "clipboard", "-t", "image/png", "-i", tmpPath)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("clipboard copy failed: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
}

// CopyText copies plain UTF-8 text into the system clipboard (Windows/macOS/Linux).
func CopyText(text string) error {
	switch runtime.GOOS {
	case "windows":
		return setClipboardTextWindows(text)
	case "darwin":
		cmd := exec.Command("pbcopy")
		cmd.Stdin = strings.NewReader(text)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("clipboard copy failed: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		return nil
	default:
		cmd := exec.Command("xclip", "-selection", "clipboard")
		cmd.Stdin = strings.NewReader(text)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("clipboard copy failed: %v (%s)", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
}

// ReadClipboardImages reads image bitmap data or copied image files from the OS clipboard as clean PNGs.
func ReadClipboardImages(lang string) ([]server.ClipboardImage, error) {
	ns := i18n.Get(lang)
	switch runtime.GOOS {
	case "windows":
		tmp, err := os.CreateTemp("", "handraw-mark-paste-*.png")
		if err != nil {
			return nil, err
		}
		tmpPath := tmp.Name()
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		defer os.Remove(tmpPath)

		escaped := strings.ReplaceAll(tmpPath, "'", "''")
		script := fmt.Sprintf(`
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
if ([System.Windows.Forms.Clipboard]::ContainsFileDropList()) {
  $files = [System.Windows.Forms.Clipboard]::GetFileDropList()
  $hasGif = $false
  foreach ($f in $files) {
    if ($f -match '\.gif$') { $hasGif = $true; break }
  }
  if ($hasGif) {
    foreach ($f in $files) { Write-Output ('FILE:' + $f) }
    exit 0
  }
}
if ([System.Windows.Forms.Clipboard]::ContainsImage()) {
  $img = [System.Windows.Forms.Clipboard]::GetImage()
  if ($null -ne $img) {
    $img.Save('%s', [System.Drawing.Imaging.ImageFormat]::Png)
    $img.Dispose()
    Write-Output 'IMG:%s'
    exit 0
  }
}
if ([System.Windows.Forms.Clipboard]::ContainsFileDropList()) {
  $files = [System.Windows.Forms.Clipboard]::GetFileDropList()
  foreach ($f in $files) {
    Write-Output ('FILE:' + $f)
  }
  exit 0
}
if ([System.Windows.Forms.Clipboard]::ContainsText()) {
  $txt = ([System.Windows.Forms.Clipboard]::GetText()).Trim().Trim('"')
  if ($txt -and (Test-Path -LiteralPath $txt -PathType Leaf)) {
    Write-Output ('FILE:' + $txt)
    exit 0
  }
}
Write-Output 'EMPTY'
`, escaped, escaped)

		cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-STA", "-WindowStyle", "Hidden", "-Command", script)
		hideCmdWindow(cmd)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("%s: %v", ns.ClipboardReadFailed, err)
		}
		lines := strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n")
		var res []server.ClipboardImage
		stamp := time.Now().Format("15-04-05")
		for _, raw := range lines {
			line := strings.TrimSpace(raw)
			if line == "" || line == "EMPTY" {
				continue
			}
			if strings.HasPrefix(line, "IMG:") {
				p := strings.TrimSpace(strings.TrimPrefix(line, "IMG:"))
				b, rErr := os.ReadFile(p)
				if rErr == nil && len(b) > 0 {
					res = append(res, server.ClipboardImage{
						Title: ns.ClipboardTitlePrefix + stamp,
						PNG:   b,
					})
				}
			} else if strings.HasPrefix(line, "FILE:") {
				p := strings.TrimSpace(strings.TrimPrefix(line, "FILE:"))
				pngBytes, cErr := loadLocalImageAsPNG(p)
				if cErr == nil && len(pngBytes) > 0 {
					base := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
					if base == "" {
						base = ns.ClipboardTitlePrefix + stamp
					}
					res = append(res, server.ClipboardImage{
						Title: base,
						PNG:   pngBytes,
					})
				}
			}
		}
		if len(res) == 0 {
			return nil, errors.New(ns.ClipboardEmpty)
		}
		return res, nil
	default:
		return nil, errors.New(ns.ClipboardReadFailed)
	}
}

func loadLocalImageAsPNG(path string) ([]byte, error) {
	raw, err := os.ReadFile(path)
	if err != nil || len(raw) == 0 {
		return nil, errors.New("empty file")
	}
	// Preserve animated GIFs verbatim so copying/pasting a GIF never flattens it to a static frame.
	if isGIFBytes(raw) {
		return raw, nil
	}
	// If already PNG magic header, pass straight through
	if len(raw) >= 8 && string(raw[:8]) == "\x89PNG\r\n\x1a\n" {
		return raw, nil
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// OpenBrowser opens a local/http URL in the user's default web browser.
func OpenBrowser(rawURL string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		sysRoot := os.Getenv("SystemRoot")
		if sysRoot == "" {
			sysRoot = `C:\Windows`
		}
		cmd = exec.Command(filepath.Join(sysRoot, "System32", "rundll32.exe"), "url.dll,FileProtocolHandler", rawURL)
	case "darwin":
		cmd = exec.Command("open", rawURL)
	default:
		cmd = exec.Command("xdg-open", rawURL)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// OpenFolder opens a directory, reveals a file in Explorer/Finder, or opens an http(s) URL in the default browser.
func OpenFolder(path string) error {
	if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
		return OpenBrowser(path)
	}
	clean := filepath.Clean(path)
	if abs, err := filepath.Abs(clean); err == nil {
		clean = abs
	}
	st, err := os.Stat(clean)
	if err != nil {
		return err
	}
	return openFolderPlatform(clean, st.IsDir())
}
