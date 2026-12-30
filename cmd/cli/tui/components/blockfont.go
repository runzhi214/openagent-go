package components

import (
	"strings"
)

// Package blockfont renders text as a 7-wide × 9-tall pixel font using
// half-block glyphs (█ ▀ ▄) for smooth curves and diagonals. Each rendered
// row is composed from two sub-rows (upper + lower), so the bitmap is 7×18.
//
// Only A-Z, a-z, 0-9 are supported. Every other rune is filtered to a
// space. Case is preserved (upper and lower have distinct glyphs).
//
// Layout (four-line three-grid, mapped to 9 rows):
//   rows 0-2: upper zone (ascenders for b d f h k l t)
//   rows 3-5: middle zone (x-height bodies)
//   rows 6-8: lower zone (descenders for g j p q y)
// Uppercase + digits occupy rows 0-5 (upper + middle).

const (
	glyphWidth  = 7
	glyphHeight = 9  // rendered rows (█/▀▄)
	subHeight   = 18 // bitmap sub-rows (2 per rendered row)

	// compactGlyphWidth/Height render the same glyphs at a smaller 5×7 size
	// (used for the welcome logo); the smaller bitmaps are derived from the
	// 7×9 glyphs by box-merging, so the pixel style is preserved.
	compactGlyphWidth  = 5
	compactGlyphHeight = 7
)

// blockGlyphs maps each rune to a 126-bit bitmap (7 wide × 18 sub-rows),
// stored as nine 14-bit rendered rows: bits 0-6 upper, bits 7-13 lower.
// A pair (upper,lower) renders as: (1,1)=█, (1,0)=▀, (0,1)=▄, (0,0)=space.
var blockGlyphs = map[rune][glyphHeight]uint16{
	'A': {0x0A08, 0x1114, 0x1F22, 0x20A2, 0x20C1, 0x20C1, 0x0000, 0x0000, 0x0000},
	'B': {0x109F, 0x10A1, 0x0791, 0x1091, 0x10A1, 0x0FA1, 0x0000, 0x0000, 0x0000},
	'C': {0x111C, 0x0081, 0x0081, 0x0081, 0x0081, 0x0E22, 0x0000, 0x0000, 0x0000},
	'D': {0x109E, 0x20C1, 0x20C1, 0x20C1, 0x20C1, 0x0F21, 0x0000, 0x0000, 0x0000},
	'E': {0x00BF, 0x0081, 0x1F81, 0x0081, 0x0081, 0x1F81, 0x0000, 0x0000, 0x0000},
	'F': {0x00BF, 0x0081, 0x1F81, 0x0081, 0x0081, 0x0081, 0x0000, 0x0000, 0x0000},
	'G': {0x109E, 0x00A1, 0x0081, 0x14B9, 0x10A1, 0x0F21, 0x0000, 0x0000, 0x0000},
	'H': {0x20C1, 0x20C1, 0x3FC1, 0x20C1, 0x20C1, 0x20C1, 0x0000, 0x0000, 0x0000},
	'I': {0x043E, 0x0408, 0x0408, 0x0408, 0x0408, 0x1F08, 0x0000, 0x0000, 0x0000},
	'J': {0x083E, 0x0810, 0x0810, 0x0810, 0x0910, 0x0612, 0x0000, 0x0000, 0x0000},
	'K': {0x1081, 0x0491, 0x0185, 0x0283, 0x0889, 0x10A1, 0x0000, 0x0000, 0x0000},
	'L': {0x0081, 0x0081, 0x0081, 0x0081, 0x0081, 0x1F81, 0x0000, 0x0000, 0x0000},
	'M': {0x20C1, 0x31E3, 0x24D5, 0x24C9, 0x20C1, 0x20C1, 0x0000, 0x0000, 0x0000},
	'N': {0x21C1, 0x22C3, 0x24C5, 0x28C9, 0x30D1, 0x20E1, 0x0000, 0x0000, 0x0000},
	'O': {0x111C, 0x20C1, 0x20C1, 0x20C1, 0x20C1, 0x0E22, 0x0000, 0x0000, 0x0000},
	'P': {0x20BF, 0x20C1, 0x10C1, 0x009F, 0x0081, 0x0081, 0x0000, 0x0000, 0x0000},
	'Q': {0x111C, 0x20C1, 0x20C1, 0x20C1, 0x28C1, 0x2E22, 0x0000, 0x0000, 0x0000},
	'R': {0x109F, 0x10A1, 0x0FA1, 0x0485, 0x0891, 0x10A1, 0x0000, 0x0000, 0x0000},
	'S': {0x111C, 0x0081, 0x0E02, 0x1020, 0x1020, 0x0F21, 0x0000, 0x0000, 0x0000},
	'T': {0x047F, 0x0408, 0x0408, 0x0408, 0x0408, 0x0408, 0x0000, 0x0000, 0x0000},
	'U': {0x20C1, 0x20C1, 0x20C1, 0x20C1, 0x20C1, 0x0E22, 0x0000, 0x0000, 0x0000},
	'V': {0x20C1, 0x20C1, 0x20C1, 0x1141, 0x0A22, 0x0414, 0x0000, 0x0000, 0x0000},
	'W': {0x20C1, 0x20C1, 0x24C9, 0x2AC9, 0x31E3, 0x20C1, 0x0000, 0x0000, 0x0000},
	'X': {0x20C1, 0x0A22, 0x0414, 0x0A08, 0x1122, 0x20C1, 0x0000, 0x0000, 0x0000},
	'Y': {0x20C1, 0x1122, 0x0A14, 0x0408, 0x0408, 0x0408, 0x0000, 0x0000, 0x0000},
	'Z': {0x207F, 0x0820, 0x0410, 0x0208, 0x0104, 0x3F82, 0x0000, 0x0000, 0x0000},
	'a': {0x0000, 0x0000, 0x0000, 0x10BE, 0x10A1, 0x1731, 0x0000, 0x0000, 0x0000},
	'b': {0x0080, 0x0081, 0x0081, 0x109F, 0x10A1, 0x0F21, 0x0000, 0x0000, 0x0000},
	'c': {0x0000, 0x0000, 0x0000, 0x109E, 0x0081, 0x0F21, 0x0000, 0x0000, 0x0000},
	'd': {0x1000, 0x1020, 0x1020, 0x10BE, 0x10A1, 0x0F21, 0x0000, 0x0000, 0x0000},
	'e': {0x0000, 0x0000, 0x0000, 0x109E, 0x00BF, 0x0F21, 0x0000, 0x0000, 0x0000},
	'f': {0x0000, 0x0C00, 0x0204, 0x0204, 0x1F84, 0x0204, 0x0204, 0x0204, 0x0004},
	'g': {0x0000, 0x0000, 0x0000, 0x111C, 0x1122, 0x1E22, 0x1020, 0x1120, 0x0E22},
	'h': {0x0081, 0x0081, 0x0F81, 0x10A1, 0x10A1, 0x10A1, 0x0000, 0x0000, 0x0000},
	'i': {0x0000, 0x0000, 0x0008, 0x0408, 0x0408, 0x0408, 0x0000, 0x0000, 0x0000},
	'j': {0x0000, 0x0000, 0x0008, 0x0408, 0x0408, 0x070A, 0x0000, 0x0000, 0x0000},
	'k': {0x0000, 0x0000, 0x0491, 0x0185, 0x0485, 0x0891, 0x0000, 0x0000, 0x0000},
	'l': {0x0000, 0x0408, 0x0408, 0x0408, 0x0408, 0x0408, 0x0000, 0x0000, 0x0000},
	'm': {0x0000, 0x0000, 0x0000, 0x24B6, 0x20C9, 0x20C1, 0x0000, 0x0000, 0x0000},
	'n': {0x0000, 0x0000, 0x0000, 0x111C, 0x1122, 0x1122, 0x0000, 0x0000, 0x0000},
	'o': {0x0000, 0x0000, 0x0000, 0x111C, 0x1122, 0x0E22, 0x0000, 0x0000, 0x0000},
	'p': {0x0000, 0x0000, 0x0000, 0x109F, 0x10A1, 0x0FA1, 0x0081, 0x0081, 0x0081},
	'q': {0x0000, 0x0000, 0x0000, 0x217C, 0x2142, 0x3E42, 0x2040, 0x2040, 0x2040},
	'r': {0x0000, 0x0000, 0x0000, 0x131A, 0x0102, 0x0102, 0x0000, 0x0000, 0x0000},
	's': {0x0000, 0x0000, 0x0000, 0x010C, 0x080C, 0x0612, 0x0000, 0x0000, 0x0000},
	't': {0x0000, 0x0000, 0x0000, 0x0F04, 0x0204, 0x0C04, 0x0000, 0x0000, 0x0000},
	'u': {0x0000, 0x0000, 0x0000, 0x1122, 0x1122, 0x0E22, 0x0000, 0x0000, 0x0000},
	'v': {0x0000, 0x0000, 0x0000, 0x1122, 0x0A22, 0x0414, 0x0000, 0x0000, 0x0000},
	'w': {0x0000, 0x0000, 0x0000, 0x20C1, 0x24C9, 0x1155, 0x0000, 0x0000, 0x0000},
	'x': {0x0000, 0x0000, 0x0000, 0x0A22, 0x0408, 0x1114, 0x0000, 0x0000, 0x0000},
	'y': {0x0000, 0x0000, 0x0000, 0x0A22, 0x0408, 0x0408, 0x0000, 0x0000, 0x0000},
	'z': {0x0000, 0x0000, 0x0000, 0x083F, 0x0208, 0x1F82, 0x0000, 0x0000, 0x0000},
	'0': {0x111C, 0x1122, 0x1532, 0x1126, 0x1122, 0x0E22, 0x0000, 0x0000, 0x0000},
	'1': {0x0408, 0x040C, 0x0408, 0x0408, 0x0408, 0x0E08, 0x0000, 0x0000, 0x0000},
	'2': {0x111C, 0x1022, 0x0410, 0x0104, 0x0102, 0x1F22, 0x0000, 0x0000, 0x0000},
	'3': {0x111C, 0x0820, 0x0608, 0x1010, 0x1020, 0x0F22, 0x0000, 0x0000, 0x0000},
	'4': {0x0C10, 0x0A18, 0x0914, 0x0892, 0x087F, 0x0810, 0x0000, 0x0000, 0x0000},
	'5': {0x1F00, 0x0102, 0x0F02, 0x1020, 0x1020, 0x0E22, 0x0000, 0x0000, 0x0000},
	'6': {0x111C, 0x0122, 0x0F02, 0x1122, 0x1122, 0x0E22, 0x0000, 0x0000, 0x0000},
	'7': {0x103E, 0x0820, 0x0410, 0x0408, 0x0204, 0x0204, 0x0000, 0x0000, 0x0000},
	'8': {0x111C, 0x1122, 0x0E22, 0x1122, 0x1122, 0x0E22, 0x0000, 0x0000, 0x0000},
	'9': {0x111C, 0x1122, 0x1E22, 0x1020, 0x1020, 0x0E22, 0x0000, 0x0000, 0x0000},
	' ': {0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000, 0x0000},
}

// sanitizeLogo filters text to letters and digits only (A-Z, a-z, 0-9).
// Every other rune — symbols, punctuation, CJK, '-'/'_' included — becomes
// a space. Consecutive non-glyphs collapse to a single space; no
// leading/trailing spaces. Returns the filtered string and its rune count.
func sanitizeLogo(text string) (string, int) {
	var b strings.Builder
	n := 0
	prevSpace := false
	for _, ch := range text {
		isGlyph := (ch >= 'A' && ch <= 'Z') || (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9')
		if isGlyph {
			b.WriteRune(ch)
			n++
			prevSpace = false
		} else {
			if !prevSpace && n > 0 {
				b.WriteRune(' ')
				n++
				prevSpace = true
			}
		}
	}
	s := strings.TrimRight(b.String(), " ")
	return s, len([]rune(s))
}

// glyphBitmap expands row masks back into the row-major '0'/'1' bitmap
// consumed by boxDownsample.
func glyphBitmap(glyph [glyphHeight]uint16) string {
	var b strings.Builder
	b.Grow(glyphWidth * subHeight)
	for _, row := range glyph {
		for c := 0; c < glyphWidth; c++ {
			if row&(1<<c) != 0 {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		}
		for c := 0; c < glyphWidth; c++ {
			if row&(1<<(glyphWidth+c)) != 0 {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		}
	}
	return b.String()
}

// boxDownsample scales a '0'/'1' bitmap (w1 wide × h1 tall, row-major) down
// to w2 × h2 by OR-merging the covered input cells, so no ink disappears.
func boxDownsample(bits string, w1, h1, w2, h2 int) string {
	var b strings.Builder
	b.Grow(w2 * h2)
	for r := 0; r < h2; r++ {
		rs := r * h1 / h2
		re := (r + 1) * h1 / h2
		if re <= rs {
			re = rs + 1
		}
		for c := 0; c < w2; c++ {
			cs := c * w1 / w2
			ce := (c + 1) * w1 / w2
			if ce <= cs {
				ce = cs + 1
			}
			one := false
			for rr := rs; rr < re && rr < h1; rr++ {
				for cc := cs; cc < ce && cc < w1; cc++ {
					if bits[rr*w1+cc] == '1' {
						one = true
						break
					}
				}
				if one {
					break
				}
			}
			if one {
				b.WriteByte('1')
			} else {
				b.WriteByte('0')
			}
		}
	}
	return b.String()
}

// RenderBlock renders text as a multi-line string using the 7×9 half-block
// font. Each rune's 126-bit bitmap is decoded into a bit matrix (rows ×
// cols, each cell holds upper+lower bits), then consecutive empty rows and
// columns are collapsed to single lines/gaps before rendering to █/▀/▄/space.
func RenderBlock(text string) string {
	return renderBlock(text, glyphWidth, glyphHeight)
}

// RenderBlockCompact renders text with the same half-block face at the
// smaller 5×7 size (glyphs box-merged from the 7×9 bitmaps).
func RenderBlockCompact(text string) string {
	return renderBlock(text, compactGlyphWidth, compactGlyphHeight)
}

func renderBlock(text string, gw, gh int) string {
	if text == "" {
		return ""
	}
	filtered, _ := sanitizeLogo(text)
	if filtered == "" {
		return ""
	}

	// Build the bit matrix: gh rows × (n*(gw+1)-1) cols. Each glyph occupies
	// gw cols, followed by 1 spacer col of zeros (except after the last
	// glyph). The spacer ensures adjacent glyphs (e.g. "HH") never touch;
	// the empty-col collapse keeps it to exactly 1.
	n := len(filtered)
	cols := n*(gw+1) - 1
	matrix := make([][]byte, gh) // [row][col] → 0..3
	for r := range matrix {
		matrix[r] = make([]byte, cols)
	}
	for i, ch := range filtered {
		glyph, ok := blockGlyphs[ch]
		if !ok {
			glyph = blockGlyphs[' ']
		}
		bits := glyphBitmap(glyph)
		if gw != glyphWidth || gh != glyphHeight {
			bits = boxDownsample(bits, glyphWidth, subHeight, gw, gh*2)
		}
		base := i * (gw + 1)
		for pr := 0; pr < gh; pr++ {
			upper := bits[pr*2*gw : pr*2*gw+gw]
			lower := bits[pr*2*gw+gw : pr*2*gw+2*gw]
			for c := 0; c < gw; c++ {
				val := byte(0)
				if upper[c] == '1' {
					val |= 1
				}
				if lower[c] == '1' {
					val |= 2
				}
				matrix[pr][base+c] = val
			}
			// col base+gw is the spacer — left as 0 (already zeroed)
		}
	}

	// Collapse consecutive empty rows: keep a row if it's non-empty, or if
	// it's the first empty row after a non-empty run.
	keepRow := make([]bool, gh)
	prevEmpty := false
	for r := 0; r < gh; r++ {
		empty := true
		for c := 0; c < cols; c++ {
			if matrix[r][c] != 0 {
				empty = false
				break
			}
		}
		if empty {
			if !prevEmpty {
				keepRow[r] = true // first empty in a run
			}
			prevEmpty = true
		} else {
			keepRow[r] = true
			prevEmpty = false
		}
	}

	// Collapse consecutive empty columns: same logic, transposed.
	keepCol := make([]bool, cols)
	prevEmpty = false
	for c := 0; c < cols; c++ {
		empty := true
		for r := 0; r < gh; r++ {
			if matrix[r][c] != 0 {
				empty = false
				break
			}
		}
		if empty {
			if !prevEmpty {
				keepCol[c] = true
			}
			prevEmpty = true
		} else {
			keepCol[c] = true
			prevEmpty = false
		}
	}

	// Render the kept rows/cols into a string.
	var out []string
	for r := 0; r < gh; r++ {
		if !keepRow[r] {
			continue
		}
		var b strings.Builder
		for c := 0; c < cols; c++ {
			if !keepCol[c] {
				continue
			}
			switch matrix[r][c] {
			case 3:
				b.WriteString("█")
			case 1:
				b.WriteString("▀")
			case 2:
				b.WriteString("▄")
			default:
				b.WriteString(" ")
			}
		}
		out = append(out, strings.TrimRight(b.String(), " "))
	}
	return strings.Join(out, "\n")
}

// blockWidth returns the rendered width (in terminal columns) of text in
// the block font after sanitizing: (gw + 1 spacer) per surviving rune,
// minus the final spacer.
func blockWidth(text string, gw int) int {
	_, n := sanitizeLogo(text)
	if n == 0 {
		return 0
	}
	return n*(gw+1) - 1
}

// BlockWidth returns the rendered width of text in the 7×9 block font.
func BlockWidth(text string) int {
	return blockWidth(text, glyphWidth)
}

// BlockWidthCompact returns the rendered width in the compact 5×7 font.
func BlockWidthCompact(text string) int {
	return blockWidth(text, compactGlyphWidth)
}
