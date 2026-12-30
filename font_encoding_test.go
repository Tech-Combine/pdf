package pdf

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// TestFontEncodingDecode covers how a simple font's codes become text: the
// /ToUnicode CMap first (PDF 32000-1 §9.10.2), then the /Encoding
// dictionary, read as its /BaseEncoding with /Differences laid over it
// (§9.6.6).
func TestFontEncodingDecode(t *testing.T) {
	tests := []struct {
		name      string
		encoding  string
		toUnicode string
		shown     string
		want      string
	}{
		{
			// Chrome's "Print to PDF" embeds Type 3 fonts whose /Encoding is a
			// dictionary of made-up glyph names, next to a /ToUnicode CMap that
			// holds the real letters. Reading only /Differences returned the
			// raw codes, so a whole CV came back as unreadable symbols.
			name:      "ToUnicode wins over an Encoding dictionary",
			encoding:  "<< /Type /Encoding /Differences [1 /g1 /g2] >>",
			toUnicode: cmapStream("2 beginbfchar\n<01> <0048>\n<02> <0069>\nendbfchar"),
			shown:     "<0102>",
			want:      "Hi",
		},
		{
			name:      "ToUnicode wins over a named Encoding",
			encoding:  "/WinAnsiEncoding",
			toUnicode: cmapStream("1 beginbfchar\n<41> <005A>\nendbfchar"),
			shown:     "(A)",
			want:      "Z",
		},
		{
			// A CMap that cannot be read must not take the page down: the
			// font's /Encoding still knows the letters.
			name:      "a malformed ToUnicode falls back to the Encoding",
			encoding:  "/WinAnsiEncoding",
			toUnicode: cmapStream("<41> <005A>\nendbfchar"),
			shown:     "(A)",
			want:      "A",
		},
		{
			// Some producers write a CMap for the ligatures only, and leave
			// the plain letters to /Encoding.
			name:      "a code the CMap leaves out is read from a named Encoding",
			encoding:  "/WinAnsiEncoding",
			toUnicode: cmapStream("1 beginbfchar\n<01> <00660069>\nendbfchar"),
			shown:     "<016E64>",
			want:      "find",
		},
		{
			name:      "a code the CMap leaves out is read from Differences",
			encoding:  "<< /Type /Encoding /Differences [65 /B] >>",
			toUnicode: cmapStream("1 beginbfchar\n<01> <0048>\nendbfchar"),
			shown:     "<0141>",
			want:      "HB",
		},
		{
			// 0x41 is redrawn as a glyph with a made-up name and 0x02 is a
			// control code. A guess would be worse than U+FFFD.
			name:      "a code neither the CMap nor the Encoding knows stays unknown",
			encoding:  "<< /Type /Encoding /BaseEncoding /WinAnsiEncoding /Differences [65 /g7] >>",
			toUnicode: cmapStream("1 beginbfchar\n<01> <0048>\nendbfchar"),
			shown:     "<014102>",
			want:      "H\uFFFD\uFFFD",
		},
		{
			name:      "without BaseEncoding, a code the CMap leaves out stays unknown",
			encoding:  "<< /Type /Encoding /Differences [65 /B] >>",
			toUnicode: cmapStream("1 beginbfchar\n<01> <0048>\nendbfchar"),
			shown:     "<0143>",
			want:      "H\uFFFD",
		},
		{
			name:     "BaseEncoding fills the codes Differences leaves alone",
			encoding: "<< /Type /Encoding /BaseEncoding /WinAnsiEncoding /Differences [65 /B] >>",
			shown:    "<4192>",
			want:     "B’",
		},
		{
			name:     "without BaseEncoding, other codes pass through as before",
			encoding: "<< /Type /Encoding /Differences [65 /B] >>",
			shown:    "(Ac)",
			want:     "Bc",
		},
		{
			name:     "a glyph name with no Unicode value keeps the base letter",
			encoding: "<< /Type /Encoding /Differences [65 /g7] >>",
			shown:    "(A)",
			want:     "A",
		},
		{
			name:     ".notdef decodes to the replacement character",
			encoding: "<< /Type /Encoding /BaseEncoding /WinAnsiEncoding /Differences [65 /.notdef] >>",
			shown:    "(AB)",
			want:     "�B",
		},
		{
			name:     "Differences past code 255 are ignored",
			encoding: "<< /Type /Encoding /Differences [254 /a /b /c] >>",
			shown:    "<FEFF>",
			want:     "ab",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			data := simpleFontPDF(tt.encoding, tt.toUnicode, tt.shown)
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

func pageText(p Page) string {
	var b strings.Builder
	for _, g := range p.Content().Text {
		b.WriteString(g.S)
	}
	return b.String()
}

func cmapStream(mapping string) string {
	return "/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n" +
		"1 begincodespacerange\n<00> <FF>\nendcodespacerange\n" +
		mapping + "\nendcmap\nend end"
}

// simpleFontPDF builds a one-page PDF that shows the string operand shown
// in a single Type 1 font with the given /Encoding and, when toUnicode is
// set, that /ToUnicode CMap.
func simpleFontPDF(encoding, toUnicode, shown string) []byte {
	font := "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding " + encoding
	if toUnicode != "" {
		font += " /ToUnicode 5 0 R"
	}
	font += " >>"
	return onePagePDF(font, "", "BT /F1 12 Tf "+shown+" Tj ET", toUnicode)
}

// onePagePDF builds a one-page PDF whose single font /F1 is font, whose
// page resources also hold resources, and whose content stream is content.
// Object 5 is a stream holding extra, which font may reference as 5 0 R.
func onePagePDF(font, resources, content, extra string) []byte {
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.4\n")
	offsets := make([]int, 7)
	writeObject := func(number int, body string) {
		offsets[number] = pdf.Len()
		fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", number, body)
	}
	writeStream := func(number int, content string) {
		writeObject(number, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content))
	}

	writeObject(1, "<< /Type /Catalog /Pages 2 0 R >>")
	writeObject(2, "<< /Type /Pages /Kids [3 0 R] /Count 1 >>")
	writeObject(3, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Resources << /Font << /F1 6 0 R >> "+resources+" >> /Contents 4 0 R >>")
	writeStream(4, content)
	writeStream(5, extra)
	writeObject(6, font)

	xrefOffset := pdf.Len()
	pdf.WriteString("xref\n0 7\n0000000000 65535 f \n")
	for number := 1; number <= 6; number++ {
		fmt.Fprintf(&pdf, "%010d 00000 n \n", offsets[number])
	}
	fmt.Fprintf(&pdf, "trailer\n<< /Size 7 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", xrefOffset)
	return pdf.Bytes()
}
