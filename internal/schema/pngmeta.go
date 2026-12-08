package schema

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
)

var pngSignature = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}

// Ancillary, private, safe-to-copy PNG chunk types (lowercase 1st/2nd/4th letters).
// Standard image viewers ignore them; handraw-mark uses them for lossless round-trip editing.
const (
	chunkScene = "hmMk" // gzip-compressed JSON of Document
	chunkRawBg = "hmBg" // original unannotated base screenshot PNG bytes
)

// IsPNG returns true if data starts with the standard 8-byte PNG signature.
func IsPNG(data []byte) bool {
	return len(data) >= len(pngSignature) && bytes.Equal(data[:len(pngSignature)], pngSignature)
}

// EmbedPNG injects the editable Document JSON and optional raw base screenshot PNG
// into renderedPNG as ancillary PNG chunks right before IEND.
func EmbedPNG(renderedPNG []byte, doc *Document, rawBasePNG []byte) ([]byte, error) {
	if !IsPNG(renderedPNG) {
		return nil, errors.New("input is not a valid PNG")
	}
	if doc == nil {
		return nil, errors.New("document is nil")
	}
	docCopy := *doc
	docCopy.Normalize()
	jsonBytes, err := json.Marshal(&docCopy)
	if err != nil {
		return nil, fmt.Errorf("marshal scene: %w", err)
	}

	var gzBuf bytes.Buffer
	gz := gzip.NewWriter(&gzBuf)
	if _, err := gz.Write(jsonBytes); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}

	var out bytes.Buffer
	out.Grow(len(renderedPNG) + gzBuf.Len() + len(rawBasePNG) + 64)
	out.Write(pngSignature)

	offset := len(pngSignature)
	inserted := false
	for offset+12 <= len(renderedPNG) {
		length := int(binary.BigEndian.Uint32(renderedPNG[offset : offset+4]))
		chunkType := string(renderedPNG[offset+4 : offset+8])
		end := offset + 12 + length
		if length < 0 || end > len(renderedPNG) {
			return nil, fmt.Errorf("corrupt PNG chunk %q at offset %d", chunkType, offset)
		}

		// Strip stale handraw-mark chunks before re-embedding.
		if chunkType == chunkScene || chunkType == chunkRawBg {
			offset = end
			continue
		}

		if chunkType == "IEND" && !inserted {
			writePNGChunk(&out, chunkScene, gzBuf.Bytes())
			if len(rawBasePNG) > 0 && IsPNG(rawBasePNG) {
				// Strip any nested hmMk/hmBg from rawBasePNG to avoid recursive bloat.
				cleanRaw, err := StripPNGMetadata(rawBasePNG)
				if err == nil {
					writePNGChunk(&out, chunkRawBg, cleanRaw)
				}
			}
			inserted = true
		}

		out.Write(renderedPNG[offset:end])
		offset = end
		if chunkType == "IEND" {
			break
		}
	}

	if !inserted {
		return nil, errors.New("PNG missing IEND chunk")
	}
	return out.Bytes(), nil
}

// ExtractPNG reads embedded handraw-mark scene metadata and optional raw base PNG.
// If the PNG does not contain handraw-mark metadata, found is false and err is nil.
func ExtractPNG(pngBytes []byte) (doc *Document, rawBasePNG []byte, found bool, err error) {
	if !IsPNG(pngBytes) {
		return nil, nil, false, errors.New("input is not a valid PNG")
	}

	offset := len(pngSignature)
	var sceneCompressed []byte
	for offset+12 <= len(pngBytes) {
		length := int(binary.BigEndian.Uint32(pngBytes[offset : offset+4]))
		chunkType := string(pngBytes[offset+4 : offset+8])
		end := offset + 12 + length
		if length < 0 || end > len(pngBytes) {
			return nil, nil, false, fmt.Errorf("corrupt PNG chunk %q at offset %d", chunkType, offset)
		}
		data := pngBytes[offset+8 : offset+8+length]
		switch chunkType {
		case chunkScene:
			sceneCompressed = data
		case chunkRawBg:
			rawBasePNG = append([]byte(nil), data...)
		}
		offset = end
		if chunkType == "IEND" {
			break
		}
	}

	if len(sceneCompressed) == 0 {
		return nil, nil, false, nil
	}

	zr, err := gzip.NewReader(bytes.NewReader(sceneCompressed))
	if err != nil {
		return nil, nil, false, fmt.Errorf("decompress scene chunk: %w", err)
	}
	defer zr.Close()
	jsonBytes, err := io.ReadAll(zr)
	if err != nil {
		return nil, nil, false, fmt.Errorf("read scene chunk: %w", err)
	}
	var parsed Document
	if err := json.Unmarshal(jsonBytes, &parsed); err != nil {
		return nil, nil, false, fmt.Errorf("unmarshal scene chunk: %w", err)
	}
	parsed.Normalize()
	return &parsed, rawBasePNG, true, nil
}

// StripPNGMetadata removes hmMk and hmBg chunks from a PNG.
func StripPNGMetadata(pngBytes []byte) ([]byte, error) {
	if !IsPNG(pngBytes) {
		return nil, errors.New("input is not a valid PNG")
	}
	var out bytes.Buffer
	out.Grow(len(pngBytes))
	out.Write(pngSignature)
	offset := len(pngSignature)
	for offset+12 <= len(pngBytes) {
		length := int(binary.BigEndian.Uint32(pngBytes[offset : offset+4]))
		chunkType := string(pngBytes[offset+4 : offset+8])
		end := offset + 12 + length
		if length < 0 || end > len(pngBytes) {
			return nil, fmt.Errorf("corrupt PNG chunk %q", chunkType)
		}
		if chunkType != chunkScene && chunkType != chunkRawBg {
			out.Write(pngBytes[offset:end])
		}
		offset = end
		if chunkType == "IEND" {
			break
		}
	}
	return out.Bytes(), nil
}

func writePNGChunk(w *bytes.Buffer, chunkType string, data []byte) {
	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], uint32(len(data)))
	w.Write(lenBuf[:])
	w.WriteString(chunkType)
	w.Write(data)

	h := crc32.NewIEEE()
	_, _ = h.Write([]byte(chunkType))
	_, _ = h.Write(data)
	var crcBuf [4]byte
	binary.BigEndian.PutUint32(crcBuf[:], h.Sum32())
	w.Write(crcBuf[:])
}
