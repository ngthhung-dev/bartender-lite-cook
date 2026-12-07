package render

import (
	"strings"

	"github.com/fogleman/gg"
)

// ellipsis ends text that was cut by a line limit.
const ellipsis = "…"

// ellipsize returns s shortened so that s + "…" fits in w pixels with the
// current font face.
func ellipsize(dc *gg.Context, s string, w float64) string {
	s = strings.TrimRight(s, " ")
	if fw, _ := dc.MeasureString(s + ellipsis); fw <= w {
		return s + ellipsis
	}
	r := []rune(s)
	for len(r) > 0 {
		r = r[:len(r)-1]
		cand := strings.TrimRight(string(r), " ") + ellipsis
		if cw, _ := dc.MeasureString(cand); cw <= w {
			return cand
		}
	}
	return ellipsis
}

// limitLines keeps at most max lines (max <= 0: no limit). When lines were
// dropped the last kept line ends with "…"; with a limit set, any line wider
// than w is shortened with "…" as well so nothing leaves the box.
func limitLines(dc *gg.Context, lines []string, max int, w float64) []string {
	if max <= 0 {
		return lines
	}
	cut := len(lines) > max
	if cut {
		lines = append([]string(nil), lines[:max]...)
	} else {
		lines = append([]string(nil), lines...)
	}
	for i, line := range lines {
		lw, _ := dc.MeasureString(line)
		if (cut && i == len(lines)-1) || lw > w+0.5 {
			lines[i] = ellipsize(dc, line, w)
		}
	}
	return lines
}

// wrapChars word-wraps text to w pixels and also breaks words that are wider
// than w between characters (URLs, codes), keeping explicit line breaks.
func wrapChars(dc *gg.Context, text string, w float64) []string {
	var out []string
	for _, para := range strings.Split(text, "\n") {
		wrapped := dc.WordWrap(para, w)
		if len(wrapped) == 0 {
			wrapped = []string{""}
		}
		for _, line := range wrapped {
			for {
				lw, _ := dc.MeasureString(line)
				r := []rune(line)
				if lw <= w || len(r) <= 1 {
					out = append(out, line)
					break
				}
				k := 1
				for k < len(r) {
					if cw, _ := dc.MeasureString(string(r[:k+1])); cw > w {
						break
					}
					k++
				}
				out = append(out, string(r[:k]))
				line = string(r[k:])
			}
		}
	}
	return out
}

// limitRichLines applies MaxLines to laid-out rich text: keeps max lines and
// shortens the last kept line (or any too-wide line) so it ends with "…".
func limitRichLines(dc *gg.Context, lines [][]richWord, widths []float64, max int, w float64) ([][]richWord, []float64) {
	if max <= 0 {
		return lines, widths
	}
	cut := len(lines) > max
	if cut {
		lines = lines[:max]
		widths = widths[:max]
	}
	for i := range lines {
		if (cut && i == len(lines)-1) || widths[i] > w+0.5 {
			lines[i], widths[i] = ellipsizeRichLine(dc, lines[i], w)
		}
	}
	return lines, widths
}

// ellipsizeRichLine drops words (then characters) from the end of a line
// until it plus "…" fits in w; "…" uses the last remaining word's style.
func ellipsizeRichLine(dc *gg.Context, line []richWord, w float64) ([]richWord, float64) {
	out := append([]richWord(nil), line...)
	for len(out) > 0 && strings.TrimSpace(out[len(out)-1].text) == "" {
		out = out[:len(out)-1]
	}
	if len(out) == 0 {
		return out, 0
	}
	style := out[len(out)-1]
	dc.SetFontFace(style.face)
	ellW, _ := dc.MeasureString(ellipsis)
	total := func() float64 {
		sum := 0.0
		for _, word := range out {
			sum += word.width
		}
		return sum
	}
	for len(out) > 0 && total()+ellW > w {
		last := out[len(out)-1]
		dc.SetFontFace(last.face)
		r := []rune(strings.TrimRight(last.text, " "))
		// Shorten the last word one character at a time; drop it when empty.
		for len(r) > 0 && total()-last.width+measureWidth(dc, string(r))+ellW > w {
			r = r[:len(r)-1]
		}
		if len(r) == 0 {
			out = out[:len(out)-1]
			continue
		}
		last.text = string(r)
		last.width = measureWidth(dc, last.text)
		out[len(out)-1] = last
		break
	}
	if len(out) > 0 {
		style = out[len(out)-1]
	}
	dc.SetFontFace(style.face)
	ell := style
	ell.text = ellipsis
	ell.width, _ = dc.MeasureString(ellipsis)
	out = append(out, ell)
	return out, total()
}

func measureWidth(dc *gg.Context, s string) float64 {
	w, _ := dc.MeasureString(s)
	return w
}

// newMeasureContext returns a tiny drawing context used only to measure text.
func newMeasureContext() *gg.Context {
	return gg.NewContext(1, 1)
}
