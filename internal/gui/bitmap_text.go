package gui

import "strings"

// Each group shares a mark. Both forms are accepted for display only.
var bitmapAccents = [...]struct {
	mark           rune
	letters, bases string
}{
	{'\u0301', "áéíóúÁÉÍÓÚ", "aeiouAEIOU"},
	{'\u0300', "àÀ", "aA"},
	{'\u0302', "âêôÂÊÔ", "aeoAEO"},
	{'\u0303', "ãõÃÕ", "aoAO"},
	{'\u0308', "üÜ", "uU"},
	{'\u0327', "çÇ", "cC"},
}

type bitmapGlyph struct {
	letter, base, mark rune
}

var accentedGlyphs = func() []bitmapGlyph {
	var glyphs []bitmapGlyph
	for _, group := range bitmapAccents {
		bases := []rune(group.bases)
		for i, letter := range []rune(group.letters) {
			glyphs = append(glyphs, bitmapGlyph{letter, bases[i], group.mark})
		}
	}
	return glyphs
}()

const asciiGlyphs = 95

func bitmapIndex(letter rune) int32 {
	if letter >= ' ' && letter <= '~' {
		return int32(letter - ' ')
	}
	for i, glyph := range accentedGlyphs {
		if glyph.letter == letter {
			return int32(asciiGlyphs + i)
		}
	}
	return int32(asciiGlyphs + len(accentedGlyphs))
}

var displaySymbols = strings.NewReplacer(
	"→", "->", "←", "<-", "—", "-", "–", "-", "…", "...",
	"×", "x", "−", "-", "↔", "<->", "✓", "OK", "°", " graus", "º", "o", "ª", "a", "•", "*", "·", "|", "“", "\"", "”", "\"", "’", "'", "\u00a0", " ",
)

func displayRunes(value string) []rune {
	value = displaySymbols.Replace(value)
	result := []rune(value)
	if !strings.ContainsAny(value, "\u0301\u0300\u0302\u0303\u0308\u0327") {
		return result
	}
	out := result[:0]
	for _, char := range result {
		if len(out) > 0 {
			var composed rune
			for _, glyph := range accentedGlyphs {
				if glyph.mark == char && glyph.base == out[len(out)-1] {
					composed = glyph.letter
					break
				}
			}
			if composed != 0 {
				out[len(out)-1] = composed
				continue
			}
		}
		out = append(out, char)
	}
	return out
}

func fit(value string, width int) string {
	runes := displayRunes(value)
	if len(runes) > width {
		return string(runes[:width-3]) + "..."
	}
	return string(runes)
}

func textLines(value string, width int) []string {
	runes := displayRunes(value)
	var lines []string
	for len(runes) > width {
		lines = append(lines, string(runes[:width]))
		runes = runes[width:]
	}
	return append(lines, string(runes))
}
