package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
)

const (
	// bigImage is the size from which a card image is worth a smaller copy.
	bigImage = 100 << 10
	// thumbWidth is the width of that copy, enough for a card on a dense screen.
	thumbWidth = 480
)

// imageSize is the width and height of a picture file, or ok false when the
// format is unknown.
func imageSize(file string) (w, h int, ok bool) {
	f, err := os.Open(file)
	if err != nil {
		return 0, 0, false
	}
	defer f.Close()
	head := make([]byte, 30)
	if _, err := f.ReadAt(head, 0); err == nil && string(head[:4]) == "RIFF" && string(head[8:12]) == "WEBP" {
		return webpSize(head)
	}
	c, _, err := image.DecodeConfig(f)
	return c.Width, c.Height, err == nil
}

// webpSize reads the dimensions from the first 30 bytes of a WebP file.
func webpSize(b []byte) (w, h int, ok bool) {
	le := binary.LittleEndian
	switch string(b[12:16]) {
	case "VP8 ": // lossy
		return int(le.Uint16(b[26:]) & 0x3fff), int(le.Uint16(b[28:]) & 0x3fff), true
	case "VP8L": // lossless
		v := le.Uint32(b[21:])
		return int(v&0x3fff) + 1, int(v>>14&0x3fff) + 1, true
	case "VP8X": // extended
		return int(le.Uint32(b[24:])&0xffffff) + 1, int(le.Uint32(b[26:])>>8) + 1, true
	}
	return 0, 0, false
}

// thumbnail scales a large picture down to thumbWidth and encodes it as JPEG,
// on white where it is transparent. ok is false when the picture is small
// already or cannot be decoded.
func thumbnail(data []byte) ([]byte, bool) {
	if len(data) < bigImage {
		return nil, false
	}
	// refuse to decode pictures that would take too much memory
	if c, _, err := image.DecodeConfig(bytes.NewReader(data)); err != nil || c.Width*c.Height > 40<<20 {
		return nil, false
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, false
	}
	r := src.Bounds()
	w := min(r.Dx(), thumbWidth)
	h := max(1, r.Dy()*w/r.Dx())
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		y0, y1 := r.Min.Y+y*r.Dy()/h, r.Min.Y+(y+1)*r.Dy()/h
		for x := range w {
			x0, x1 := r.Min.X+x*r.Dx()/w, r.Min.X+(x+1)*r.Dx()/w
			// average of the source pixels that fall on this one
			var sr, sg, sb, n uint64
			for sy := y0; sy < max(y1, y0+1); sy++ {
				for sx := x0; sx < max(x1, x0+1); sx++ {
					cr, cg, cb, ca := src.At(sx, sy).RGBA()
					white := uint64(0xffff - ca)
					sr, sg, sb, n = sr+uint64(cr)+white, sg+uint64(cg)+white, sb+uint64(cb)+white, n+1
				}
			}
			dst.SetRGBA(x, y, color.RGBA{uint8(sr / n >> 8), uint8(sg / n >> 8), uint8(sb / n >> 8), 255})
		}
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, dst, &jpeg.Options{Quality: 82}); err != nil || out.Len() >= len(data) {
		return nil, false
	}
	return out.Bytes(), true
}

// saveOGP writes a card image under static/ogp, named after its content, and
// returns its address.
func (f *fetcher) saveOGP(data []byte, ext string) (string, error) {
	sum := sha256.Sum256(data)
	name := fmt.Sprintf("%x", sum[:8]) + ext
	if err := os.MkdirAll(filepath.Join(f.dir, "static", "ogp"), 0o755); err != nil {
		return "", err
	}
	return "/ogp/" + name, os.WriteFile(filepath.Join(f.dir, "static", "ogp", name), data, 0o644)
}

// shrink keeps a small copy of a large https card image. Any other image, or a
// failure, leaves the address as it is.
func (f *fetcher) shrink(img string) string {
	b, _, err := f.get(img, 8<<20)
	if err != nil {
		return img
	}
	small, ok := thumbnail(b)
	if !ok {
		return img
	}
	local, err := f.saveOGP(small, ".jpg")
	if err != nil {
		fmt.Printf("failed image %s: %v\n", img, err)
		return img
	}
	return local
}
