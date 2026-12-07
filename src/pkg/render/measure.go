package render

import (
	"math"
	"strings"

	"github.com/fogleman/gg"
	"github.com/ngthhung-dev/bartender-lite-cook/pkg/label"
	"golang.org/x/text/unicode/norm"
)

// TextOverflows reports whether a text/rich-text element needs more height
// than its box, or contains a word wider than the box. It uses the same font
// shaping and wrapping as the renderer with a fixed measuring scale.
func TextOverflows(el label.Element) (bool, error) {
	text := norm.NFC.String(el.Text)
	if strings.TrimSpace(text) == "" {
		return false, nil
	}
	const measurePxPerMM = 4.0
	w := el.W * measurePxPerMM
	h := el.H * measurePxPerMM
	if w <= 0 || h <= 0 {
		return true, nil
	}
	sizePt := el.Style.FontSizePt
	if sizePt <= 0 {
		sizePt = 10
	}
	if el.Style.Subscript || el.Style.Superscript {
		sizePt *= 0.68
	}
	sizePx := sizePt / 72 * 25.4
	face, err := fontFaceForText(el.Style.FontFamily, el.Style.Bold, el.Style.Italic, sizePx, text)
	if err != nil {
		// Missing platform fonts are not a layout error.
		return false, nil
	}
	dc := gg.NewContext(1, 1)
	dc.SetFontFace(face)
	lines := limitLines(dc, dc.WordWrap(text, w), el.MaxLines, w)
	if len(lines) == 0 {
		return false, nil
	}
	lineSpacing := 1.2
	if el.Style.LineSpacing > 0 {
		lineSpacing *= el.Style.LineSpacing
	}
	totalH := float64(len(lines))*dc.FontHeight()*lineSpacing - (lineSpacing-1)*dc.FontHeight()
	if totalH > h+0.5 {
		return true, nil
	}
	for _, line := range lines {
		width, _ := dc.MeasureString(line)
		if width > w+0.5 {
			return true, nil
		}
	}
	return false, nil
}

// textFitMarginMM is added to measured sizes so a box sized from one
// resolution still holds the text after glyph hinting at another.
const textFitMarginMM = 0.3

// TextFitSize returns the smallest box (in mm) that holds all of a text or
// rich-text element: the width only grows when a single word is wider than
// the box; the height grows until every wrapped line fits. With MaxLines
// set the width never grows and the height covers at most MaxLines lines
// (the rest is cut with "…" when drawn). Sizes are
// measured at each given resolution (dots per mm) and the largest wins, so
// the result holds for both the on-screen preview and the printer.
// ok is false when the element has no text to measure.
func TextFitSize(el label.Element, pxPerMMs ...float64) (w, h float64, ok bool) {
	if el.Type != label.ElementText && el.Type != label.ElementRichText {
		return 0, 0, false
	}
	if len(pxPerMMs) == 0 {
		pxPerMMs = []float64{8}
	}
	needW, needH := 0.0, 0.0
	for _, px := range pxPerMMs {
		if px <= 0 {
			continue
		}
		mw, mh, measured := measureTextBox(el, px)
		if !measured {
			return 0, 0, false
		}
		needW = math.Max(needW, mw)
		needH = math.Max(needH, mh)
	}
	// Grow only when the text really overflows, then add a small margin.
	w, h = el.W, el.H
	if needW > el.W+0.01 {
		w = needW + textFitMarginMM
	}
	if needH > el.H+0.01 {
		h = needH + textFitMarginMM
	}
	return w, h, true
}

// measureTextBox measures at one resolution, without margins; the width is
// el.W unless a word needs more.
func measureTextBox(el label.Element, pxPerMM float64) (float64, float64, bool) {
	dc := gg.NewContext(1, 1)
	boxW := math.Max(el.W, 0.1) * pxPerMM

	if len(el.Runs) > 0 {
		lines, _, maxSize, err := layoutRichText(dc, el, boxW, pxPerMM)
		if err != nil || len(lines) == 0 {
			return 0, 0, false
		}
		widest := 0.0
		for _, line := range lines {
			for _, word := range line {
				widest = math.Max(widest, word.width)
			}
		}
		if widest > boxW && el.MaxLines <= 0 {
			boxW = widest
			lines, _, maxSize, err = layoutRichText(dc, el, boxW, pxPerMM)
			if err != nil {
				return 0, 0, false
			}
		}
		spacing := el.Style.LineSpacing
		if spacing <= 0 {
			spacing = 1
		}
		totalH := float64(len(lines)) * maxSize * 1.25 * spacing
		return boxW / pxPerMM, totalH / pxPerMM, true
	}

	text := norm.NFC.String(el.Text)
	if strings.TrimSpace(text) == "" {
		return 0, 0, false
	}
	sizePt := el.Style.FontSizePt
	if sizePt <= 0 {
		sizePt = 10
	}
	if el.Style.Subscript || el.Style.Superscript {
		sizePt *= 0.68
	}
	sizePx := sizePt / 72 * (pxPerMM * 25.4)
	face, err := fontFaceForText(el.Style.FontFamily, el.Style.Bold, el.Style.Italic, sizePx, text)
	if err != nil {
		return 0, 0, false
	}
	dc.SetFontFace(face)
	if el.MaxLines <= 0 {
		for _, word := range strings.Fields(text) {
			ww, _ := dc.MeasureString(word)
			boxW = math.Max(boxW, ww)
		}
	}
	lines := limitLines(dc, dc.WordWrap(text, boxW), el.MaxLines, boxW)
	lineSpacing := 1.2
	if el.Style.LineSpacing > 0 {
		lineSpacing *= el.Style.LineSpacing
	}
	lineH := dc.FontHeight()
	totalH := float64(len(lines))*lineH*lineSpacing - (lineSpacing-1)*lineH
	if el.Style.Superscript || el.Style.Subscript {
		totalH += sizePx * 0.4
	}
	return boxW / pxPerMM, totalH / pxPerMM, true
}
