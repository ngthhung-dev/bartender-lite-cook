package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math/rand/v2"
	"testing"
)

func TestPrepareImageDownscalesOpaque(t *testing.T) {
	// Photo-like (noisy) content: a flat colour compresses better as PNG than
	// as JPEG with newer Go encoders, which made the size check meaningless.
	src := image.NewRGBA(image.Rect(0, 0, 3500, 100))
	rng := rand.New(rand.NewPCG(1, 2))
	for y := 0; y < 100; y++ {
		for x := 0; x < 3500; x++ {
			src.Set(x, y, color.RGBA{R: uint8(rng.IntN(256)), G: uint8(rng.IntN(256)), B: uint8(rng.IntN(256)), A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatalf("encode: %v", err)
	}
	out, mime, w, h, err := prepareImage(buf.Bytes(), "image/png")
	if err != nil {
		t.Fatalf("prepareImage: %v", err)
	}
	if w != 2000 || h != 57 {
		t.Fatalf("size = %dx%d", w, h)
	}
	if mime != "image/jpeg" {
		t.Fatalf("mime = %q", mime)
	}
	if len(out) >= buf.Len() {
		t.Fatalf("expected smaller payload: %d >= %d", len(out), buf.Len())
	}
}

func TestPrepareImageKeepsAlpha(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 3000, 100))
	for y := 0; y < 100; y++ {
		for x := 0; x < 3000; x++ {
			src.Set(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 0})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatalf("encode: %v", err)
	}
	_, mime, w, _, err := prepareImage(buf.Bytes(), "image/png")
	if err != nil {
		t.Fatalf("prepareImage: %v", err)
	}
	if mime != "image/png" {
		t.Fatalf("mime = %q", mime)
	}
	if w != 2000 {
		t.Fatalf("width = %d", w)
	}
}

func TestRasterizeSVG(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 50"><rect x="10" y="10" width="80" height="30" fill="#0f766e"/></svg>`)
	pngData, w, h, err := rasterizeSVG(svg)
	if err != nil {
		t.Fatalf("rasterizeSVG: %v", err)
	}
	if w != 2000 || h != 1000 {
		t.Fatalf("size = %dx%d", w, h)
	}
	if !bytes.HasPrefix(pngData, []byte("\x89PNG")) {
		t.Fatal("not a PNG")
	}
	if !looksLikeSVG(svg) {
		t.Fatal("SVG detection failed")
	}
}
