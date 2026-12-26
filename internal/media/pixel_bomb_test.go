package media

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"testing"
)

type noopStorage struct{}

func (noopStorage) Upload(_ context.Context, path string, _ []byte, _ string) (string, error) {
	return "/uploads/" + path, nil
}

// buildFakePNGHeader creates a tiny PNG header declaring arbitrary width x height
// without allocating pixel data, simulating a decompression-bomb attack.
func buildFakePNGHeader(width, height uint32) []byte {
	var buf bytes.Buffer
	// PNG signature
	buf.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	// IHDR chunk (length 13)
	_ = binary.Write(&buf, binary.BigEndian, uint32(13))
	ihdr := bytes.NewBuffer(nil)
	ihdr.WriteString("IHDR")
	_ = binary.Write(ihdr, binary.BigEndian, width)
	_ = binary.Write(ihdr, binary.BigEndian, height)
	ihdr.Write([]byte{8, 2, 0, 0, 0}) // bit depth 8, RGB, deflate, filter 0, no interlace
	buf.Write(ihdr.Bytes())
	_ = binary.Write(&buf, binary.BigEndian, crc32.ChecksumIEEE(ihdr.Bytes()))
	return buf.Bytes()
}

func TestOptimizeAndUpload_RejectsPixelBomb(t *testing.T) {
	svc := NewService(noopStorage{})
	// 10000 x 10000 = 100M pixels > MaxImagePixels (40M)
	bomb := buildFakePNGHeader(10000, 10000)

	_, err := svc.OptimizeAndUpload(context.Background(), bytes.NewReader(bomb), "bomb.png", int64(len(bomb)))
	if !errors.Is(err, ErrInvalidImage) {
		t.Fatalf("expected ErrInvalidImage for pixel bomb, got %v", err)
	}
}

func TestOptimizeAndUpload_RejectsOversizedReader(t *testing.T) {
	svc := NewService(noopStorage{})
	oversized := bytes.Repeat([]byte("a"), MaxUploadBytes+10)

	_, err := svc.OptimizeAndUpload(context.Background(), bytes.NewReader(oversized), "huge.png", int64(len(oversized)))
	if !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("expected ErrFileTooLarge, got %v", err)
	}
}
