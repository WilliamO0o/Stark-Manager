package gui

import (
	"testing"
	"unicode/utf8"
)

func TestPortugueseBitmapGlyphs(t *testing.T) {
	for _, letter := range "áéíóúàâêôãõüçÁÉÍÓÚÀÂÊÔÃÕÜÇ" {
		if bitmapIndex(letter) < asciiGlyphs {
			t.Errorf("missing bitmap glyph for %q", letter)
		}
	}
	got := fit("Ac\u0327a\u0303o longa", 8)
	if !utf8.ValidString(got) || got != "Ação ..." {
		t.Fatalf("display truncation = %q", got)
	}
}

func TestDiagnosticSymbolsStayLegible(t *testing.T) {
	got := string(displayRunes("Disco — /roms → /roms2…"))
	if got != "Disco - /roms -> /roms2..." {
		t.Fatalf("diagnostic line: %q", got)
	}
}

func TestUnsupportedCharacterUsesDedicatedBitmap(t *testing.T) {
	if bitmapIndex('漢') == bitmapIndex('?') {
		t.Fatal("a character missing from the font should not appear as a question mark")
	}
	for _, char := range displayRunes("16 GiB − 2 GiB → 14 GiB — 25 °C ✓") {
		if bitmapIndex(char) >= int32(asciiGlyphs+len(accentedGlyphs)) {
			t.Fatalf("unsupported storage symbol: %q", char)
		}
	}
}
