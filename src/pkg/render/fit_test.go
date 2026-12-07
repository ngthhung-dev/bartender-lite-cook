package render

import (
	"testing"

	"github.com/fogleman/gg"

	"github.com/ngthhung-dev/bartender-lite-cook/pkg/label"
)

func fitTextElement(text string, w, h float64) label.Element {
	return label.Element{
		ID: "t", Type: label.ElementText, W: w, H: h, Text: text,
		Style: label.Style{FontFamily: "Noto Sans", FontSizePt: 12},
	}
}

func TestTextFitSizeGrowsHeightForWrappedLines(t *testing.T) {
	el := fitTextElement("Nguyễn Văn A, 123 Đường Lê Lợi, Phường Bến Nghé, Quận 1, TP. Hồ Chí Minh", 40, 5)
	w, h, ok := TextFitSize(el, 150/25.4, 203/25.4)
	if !ok {
		t.Fatal("expected a measurement")
	}
	if w != 40 {
		t.Fatalf("width changed to %.2f; words fit, so it should stay 40", w)
	}
	if h <= 5 {
		t.Fatalf("height %.2f should grow past 5 mm for several wrapped lines", h)
	}
	el.H = h
	if over, _ := TextOverflows(el); over {
		t.Fatalf("text still overflows a %.2f mm box", h)
	}
}

func TestTextFitSizeGrowsWidthForLongWord(t *testing.T) {
	el := fitTextElement("SUPERCALIFRAGILISTIC", 10, 30)
	w, _, ok := TextFitSize(el, 203/25.4)
	if !ok || w <= 10 {
		t.Fatalf("width = %.2f, ok = %v; a word wider than the box must widen it", w, ok)
	}
}

func TestTextFitSizeKeepsBoxThatFits(t *testing.T) {
	el := fitTextElement("OK", 30, 20)
	w, h, ok := TextFitSize(el, 150/25.4, 300/25.4)
	if !ok || w != 30 || h != 20 {
		t.Fatalf("got %.2f × %.2f (ok %v); a box that already fits must not change", w, h, ok)
	}
}

func TestTextFitSizeRichText(t *testing.T) {
	el := label.Element{
		ID: "r", Type: label.ElementRichText, W: 30, H: 4,
		Style: label.Style{FontFamily: "Noto Sans", FontSizePt: 10},
		Runs: []label.TextRun{
			{Text: "Bold heading line ", Bold: true},
			{Text: "followed by quite a lot of normal text that has to wrap onto more lines"},
		},
	}
	_, h, ok := TextFitSize(el, 203/25.4)
	if !ok || h <= 4 {
		t.Fatalf("rich text height = %.2f (ok %v); expected growth past 4 mm", h, ok)
	}
}

func TestMaxLinesCapsHeightAndKeepsWidth(t *testing.T) {
	long := "Nguyễn Văn A, 123 Đường Lê Lợi, Phường Bến Nghé, Quận 1, TP. Hồ Chí Minh, Việt Nam"
	free := fitTextElement(long, 30, 3)
	_, hFree, _ := TextFitSize(free, 203/25.4)
	capped := fitTextElement(long, 30, 3)
	capped.MaxLines = 2
	w, hCapped, ok := TextFitSize(capped, 203/25.4)
	if !ok || w != 30 {
		t.Fatalf("width = %.2f (ok %v); a line limit must not widen the box", w, ok)
	}
	if hCapped >= hFree {
		t.Fatalf("capped height %.2f should be below unlimited %.2f", hCapped, hFree)
	}
	capped.H = hCapped
	if over, _ := TextOverflows(capped); over {
		t.Fatal("text with a line limit should not report overflow")
	}
}

func TestLimitLinesAddsEllipsis(t *testing.T) {
	face, err := fontFace("Noto Sans", false, false, 40)
	if err != nil {
		t.Skip("font unavailable:", err)
	}
	dc := newMeasureContext()
	dc.SetFontFace(face)
	lines := []string{"first line", "second line", "third line"}
	got := limitLines(dc, lines, 2, 1000)
	if len(got) != 2 || got[1] != "second line…" {
		t.Fatalf("got %q", got)
	}
	narrow := limitLines(dc, []string{"averyveryverylongword"}, 1, 120)
	if w, _ := dc.MeasureString(narrow[0]); w > 120 || narrow[0][len(narrow[0])-len("…"):] != "…" {
		t.Fatalf("narrow line %q (%.0f px) should fit 120 px and end with …", narrow[0], w)
	}
}

func TestWrapCharsBreaksLongURL(t *testing.T) {
	face, err := fontFace("", false, false, 30)
	if err != nil {
		t.Skip("font unavailable:", err)
	}
	dc := newMeasureContext()
	dc.SetFontFace(face)
	lines := wrapChars(dc, "https://example.com/p/PRD-2026-0001/very/long/path", 200)
	if len(lines) < 2 {
		t.Fatalf("expected the URL to break into several lines, got %q", lines)
	}
	for _, line := range lines {
		if w, _ := dc.MeasureString(line); w > 200 {
			t.Fatalf("line %q is %.0f px wide", line, w)
		}
	}
}

func TestBarcodeCaptionFontSize(t *testing.T) {
	base := label.Element{
		ID: "b", Type: label.ElementBarcode, W: 60, H: 30,
		Barcode: &label.Barcode{Symbology: "code128", Data: "ABC-123", ShowText: true},
	}
	big := base
	big.Style.FontSizePt = 20
	ink := func(el label.Element) int {
		dc := gg.NewContext(600, 300)
		dc.SetRGB(1, 1, 1)
		dc.Clear()
		if err := drawBarcode(dc, el, 0, 0, 600, 300, 10); err != nil {
			t.Fatal(err)
		}
		img := dc.Image()
		isDark := func(x, y int) bool {
			r, _, _, _ := img.At(x, y).RGBA()
			return r < 0x8000
		}
		rowInk := func(y int) int {
			n := 0
			for x := 0; x < 600; x++ {
				if isDark(x, y) {
					n++
				}
			}
			return n
		}
		// Skip the bars (first inked rows), then the white gap; count the
		// caption's ink below them.
		y := 0
		for y < 300 && rowInk(y) == 0 {
			y++
		}
		for y < 300 && rowInk(y) > 0 {
			y++
		}
		dark := 0
		for ; y < 300; y++ {
			dark += rowInk(y)
		}
		return dark
	}
	if small, large := ink(base), ink(big); large <= small {
		t.Fatalf("a 20 pt caption (%d dark px) should use more ink than the automatic size (%d)", large, small)
	}
}

func TestTextVerticalMiddleIsCentred(t *testing.T) {
	el := fitTextElement("Middle Ag", 60, 30)
	el.Style.FontSizePt = 24
	el.Style.VerticalAlign = "middle"
	const px = 10.0
	dc := gg.NewContext(600, 300)
	dc.SetRGB(1, 1, 1)
	dc.Clear()
	if err := drawText(dc, el, 0, 0, 600, 300, px); err != nil {
		t.Fatal(err)
	}
	img := dc.Image()
	top, bottom := -1, -1
	for y := 0; y < 300; y++ {
		for x := 0; x < 600; x++ {
			if r, _, _, _ := img.At(x, y).RGBA(); r < 0x8000 {
				if top < 0 {
					top = y
				}
				bottom = y
				break
			}
		}
	}
	if top < 0 {
		t.Fatal("no text drawn")
	}
	// The font's ascent+descent box is centred (room above caps is kept for
	// Vietnamese accents), so "Ag" sits a little below the exact middle;
	// before the fix it sat about 0.45 em low (~188 px).
	if mid := float64(top+bottom) / 2; mid < 135 || mid > 172 {
		t.Fatalf("text spans rows %d–%d (middle %.1f); expected about 150", top, bottom, mid)
	}
}

func TestBarcodeCaptionAlignment(t *testing.T) {
	leftEdge := func(align string) int {
		el := label.Element{
			ID: "b", Type: label.ElementBarcode, W: 60, H: 30,
			Barcode: &label.Barcode{Symbology: "code128", Data: "ABC", ShowText: true},
		}
		el.Style.Align = align
		el.Style.Bold = true
		dc := gg.NewContext(600, 300)
		dc.SetRGB(1, 1, 1)
		dc.Clear()
		if err := drawBarcode(dc, el, 0, 0, 600, 300, 10); err != nil {
			t.Fatal(err)
		}
		img := dc.Image()
		// The caption sits in the bottom rows, below the bars.
		for x := 0; x < 600; x++ {
			for y := 270; y < 300; y++ {
				if r, _, _, _ := img.At(x, y).RGBA(); r < 0x8000 {
					return x
				}
			}
		}
		return -1
	}
	l, c, r := leftEdge("left"), leftEdge(""), leftEdge("right")
	if !(l >= 0 && l < c && c < r) {
		t.Fatalf("caption left edges: left %d, centre %d, right %d", l, c, r)
	}
}

func TestBarcodeCaptionStaysInsideBox(t *testing.T) {
	// The text under a QR code must never leave the element box: not when it
	// wraps, not with a large or italic font, not with descenders (g, j, y),
	// and not at the low resolution of the on-screen preview.
	type box struct{ ox, oy, bw, bh int }
	cases := []struct {
		maxLines int
		pt       float64
		italic   bool
		pxPerMM  float64
		b        box
	}{
		{0, 0, false, 10, box{50, 50, 120, 120}},
		{2, 0, false, 10, box{50, 50, 120, 120}},
		{0, 8, true, 10, box{50, 50, 120, 120}},
		{3, 20, false, 10, box{50, 50, 120, 120}},
		{0, 0, false, 4, box{40, 40, 60, 60}},
		{2, 10, true, 4, box{40, 40, 60, 60}},
		{0, 0, false, 8, box{40, 40, 200, 60}},
	}
	for _, tc := range cases {
		el := label.Element{
			ID: "q", Type: label.ElementBarcode, W: 12, H: 12, MaxLines: tc.maxLines,
			Barcode: &label.Barcode{Symbology: "qr", Data: "Text 0123456789 gjpqy Ágỹ hjghjhgg more words here", ShowText: true},
		}
		el.Style.FontSizePt = tc.pt
		el.Style.Italic = tc.italic
		b := tc.b
		dc := gg.NewContext(400, 400)
		dc.SetRGB(1, 1, 1)
		dc.Clear()
		if err := drawBarcode(dc, el, float64(b.ox), float64(b.oy), float64(b.bw), float64(b.bh), tc.pxPerMM); err != nil {
			t.Fatal(err)
		}
		img := dc.Image()
		for y := 0; y < 400; y++ {
			for x := 0; x < 400; x++ {
				inside := x >= b.ox && x < b.ox+b.bw && y >= b.oy && y < b.oy+b.bh
				if inside {
					continue
				}
				if r, _, _, _ := img.At(x, y).RGBA(); r < 0xF000 {
					t.Fatalf("%+v: ink at (%d,%d), outside the box %+v", tc, x, y, b)
				}
			}
		}
	}
}

func TestBarcodeCaptionFixedRoomWithMaxLines(t *testing.T) {
	// With Max lines set, every record reserves the same caption room, so the
	// code keeps one size whether the data fills 1, 2 or 3 lines.
	mk := func(data string, maxLines int) label.Element {
		return label.Element{
			ID: "q", Type: label.ElementBarcode, W: 30, H: 40, MaxLines: maxLines,
			Barcode: &label.Barcode{Symbology: "qr", Data: data, ShowText: true},
		}
	}
	short := "A1"
	long := "Text 0123456789 a much longer value that wraps over several lines"
	dc := gg.NewContext(300, 400)
	_, _, hShort, err := captionLayout(dc, mk(short, 3), 300, 400, 10)
	if err != nil {
		t.Fatal(err)
	}
	linesLong, _, hLong, err := captionLayout(dc, mk(long, 3), 300, 400, 10)
	if err != nil {
		t.Fatal(err)
	}
	if hShort != hLong {
		t.Fatalf("caption room differs: short %.1f px, long %.1f px", hShort, hLong)
	}
	if len(linesLong) < 2 {
		t.Fatalf("long data should wrap, got %d line(s)", len(linesLong))
	}
	// Without Max lines only the lines in use are reserved.
	_, _, hAuto, err := captionLayout(dc, mk(short, 0), 300, 400, 10)
	if err != nil {
		t.Fatal(err)
	}
	if hAuto >= hShort {
		t.Fatalf("no Max lines: one-line caption (%.1f px) should take less room than 3 reserved lines (%.1f px)", hAuto, hShort)
	}
}
