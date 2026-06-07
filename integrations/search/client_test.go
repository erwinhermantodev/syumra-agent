package search

import (
	"testing"
)

func TestStripHTML(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"<p>Hello World</p>", "Hello World"},
		{"Text without tags", "Text without tags"},
		{"Multiple <br> tags <p>here</p>", "Multiple  tags here"},
		{"Nested <div><span>tags</span></div>", "Nested tags"},
	}

	for _, tc := range tests {
		actual := stripHTML(tc.input)
		if actual != tc.expected {
			t.Errorf("stripHTML(%q) = %q; expected %q", tc.input, actual, tc.expected)
		}
	}
}

func TestBuildEnglishQuery(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"pintu masjidil haram", "gates Great Mosque of Mecca"},
		{"tata cara tawaf", "tata cara Tawaf circumambulation"},
		{"rukun ihram", "rukun Ihram Islam"},
	}

	for _, tc := range tests {
		actual := buildEnglishQuery(tc.input)
		if actual != tc.expected {
			t.Errorf("buildEnglishQuery(%q) = %q; expected %q", tc.input, actual, tc.expected)
		}
	}
}

func TestExtractRelevantParagraph(t *testing.T) {
	text := "Tawaf adalah ibadah mengelilingi Ka'bah sebanyak 7 kali.\nMiqat adalah batas waktu dan tempat untuk memulai ihram.\nSai dilakukan antara bukit Safa dan Marwah."
	
	// Query matches second paragraph
	p := extractRelevantParagraph(text, "batas miqat tempat", 100)
	expected := "Miqat adalah batas waktu dan tempat untuk memulai ihram."
	if p != expected {
		t.Errorf("extractRelevantParagraph found %q; expected %q", p, expected)
	}

	// Query matches first paragraph
	p2 := extractRelevantParagraph(text, "mengelilingi ka'bah", 100)
	expected2 := "Tawaf adalah ibadah mengelilingi Ka'bah sebanyak 7 kali."
	if p2 != expected2 {
		t.Errorf("extractRelevantParagraph found %q; expected %q", p2, expected2)
	}
}

func TestFormatContext(t *testing.T) {
	results := []Result{
		{Title: "Tawaf", Snippet: "Tawaf dilakukan 7 kali.", Source: "Wiki"},
		{Title: "Miqat", Snippet: "Miqat adalah batas.", Source: "DDG"},
	}
	formatted := FormatContext(results)
	expected := "Tawaf dilakukan 7 kali.\n\nMiqat adalah batas."
	if formatted != expected {
		t.Errorf("FormatContext() = %q; expected %q", formatted, expected)
	}
}
