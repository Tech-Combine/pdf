package pdf

import (
	"bytes"
	"testing"
)

// TestContentActualText covers marked content (PDF 32000-1 §14.6) carrying
// /ActualText (§14.9.4): the text a run of glyphs stands for when their own
// codes cannot say it. Chrome's "Print to PDF" wraps alternate glyphs — the
// case-sensitive parentheses and dashes of Inter, Thai vowels the font
// composes itself — in a span whose ActualText is the real letters, and maps
// the glyphs' own codes to the Private Use Area or to nothing.
func TestContentActualText(t *testing.T) {
	const font = "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>"

	tests := []struct {
		name      string
		resources string
		content   string
		want      string
	}{
		{
			name:    "ActualText replaces the glyphs it spans",
			content: "/Span <</ActualText (\\()>> BDC (A) Tj EMC (B) Tj",
			want:    "(B",
		},
		{
			name:    "a UTF-16 ActualText decodes past its byte-order mark",
			content: "/Span <</ActualText <feff2019>>> BDC (A) Tj EMC",
			want:    "’",
		},
		{
			name:    "one ActualText replaces several glyphs",
			content: "/Span <</ActualText <feff0e130e4c>>> BDC (xy) Tj EMC",
			want:    "ณ์",
		},
		{
			name:      "properties named in the page resources",
			resources: "/Properties << /P1 << /ActualText (Z) >> >>",
			content:   "/Span /P1 BDC (A) Tj EMC",
			want:      "Z",
		},
		{
			name:    "an empty ActualText drops the glyphs",
			content: "/Span <</ActualText ()>> BDC (-) Tj EMC (x) Tj",
			want:    "x",
		},
		{
			name:    "marked content without ActualText keeps its glyphs",
			content: "/P <</MCID 0>> BDC (A) Tj EMC /Artifact BMC (B) Tj EMC",
			want:    "AB",
		},
		{
			name:    "the outer ActualText wins over a nested one",
			content: "/Span <</ActualText (O)>> BDC /Span <</ActualText (I)>> BDC (A) Tj EMC (B) Tj EMC",
			want:    "O",
		},
		{
			name:    "an EMC with no open span is ignored",
			content: "EMC (A) Tj",
			want:    "A",
		},
		{
			name:    "a span never closed keeps its glyphs",
			content: "/Span <</ActualText (Z)>> BDC (A) Tj",
			want:    "A",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			data := onePagePDF(font, tt.resources, "BT /F1 12 Tf "+tt.content+" ET", "")
			reader, err := NewReader(bytes.NewReader(data), int64(len(data)))
			if err != nil {
				t.Fatal(err)
			}

			// when
			got := pageText(reader.Page(1))

			// then
			if got != tt.want {
				t.Errorf("text = %q, want %q", got, tt.want)
			}
		})
	}
}
