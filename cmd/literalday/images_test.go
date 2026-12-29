package main

import (
	"bytes"
	"image"
	"image/png"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

func TestThumbnail(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1200, 600))
	for i := range img.Pix {
		img.Pix[i] = byte(rand.IntN(256))
	}
	var src bytes.Buffer
	if err := png.Encode(&src, img); err != nil {
		t.Fatal(err)
	}
	small, ok := thumbnail(src.Bytes())
	if !ok {
		t.Fatal("large picture was not scaled")
	}
	file := filepath.Join(t.TempDir(), "a.jpg")
	if err := os.WriteFile(file, small, 0o644); err != nil {
		t.Fatal(err)
	}
	if w, h, ok := imageSize(file); !ok || w != thumbWidth || h != thumbWidth/2 {
		t.Fatalf("size %dx%d %v", w, h, ok)
	}
	if _, ok := thumbnail([]byte("small")); ok {
		t.Fatal("small data was scaled")
	}
}
