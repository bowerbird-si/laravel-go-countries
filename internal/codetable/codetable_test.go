package codetable

import (
	"slices"
	"strings"
	"testing"
)

func TestLowerIsPHPsMbStrtolower(t *testing.T) {
	for in, want := range map[string]string{
		"NL": "nl", "Nl": "nl", "": "", "ÉG": "ég",
		"İT":      "i\u0307t", // PHP maps U+0130 to i followed by U+0307; a plain i would make İT the code IT
		"\u212AE": "ke",       // the Kelvin sign lowercases to k
		// A capital sigma at the end of a word lowercases to ς, as PHP's mb_strtolower does.
		"\u0391\u03A3":             "\u03B1\u03C2",
		"\u039F\u0394\u039F\u03A3": "\u03BF\u03B4\u03BF\u03C2",
		"A\u03A3.":                 "a\u03C2.",      // a dot does not start the next letter
		"A\u03A3\u0301":            "a\u03C2\u0301", // nor does an accent
		"\u03A3'":                  "\u03C3'",       // no letter before it
		"A\u03A3.B":                "a\u03C3.b",     // a letter follows through the dot
		"\u03A3":                   "\u03C3",
		"\u0391\u03A3\u03A3":       "\u03B1\u03C3\u03C2", // only the last one ends the word
	} {
		if got := Lower(in); got != want {
			t.Errorf("Lower(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestUpperIsPHPsMbStrtoupper(t *testing.T) {
	for in, want := range map[string]string{
		"usd": "USD", "EgP": "EGP", "": "",
		"uſd": "USD", // long s uppercases to S
		"ıdr": "IDR", // dotless i uppercases to I
		// PHP expands ß and the Latin ligatures to their letters.
		"ßp":      "SSP",
		"\uFB05p": "STP",
		"\uFB01l": "FIL",
	} {
		if got := Upper(in); got != want {
			t.Errorf("Upper(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestIndexes(t *testing.T) {
	if len(Countries) != 250 || !slices.IsSorted(Countries[:]) {
		t.Errorf("Countries has %d codes or is not sorted", len(Countries))
	}
	if len(Currencies) != 156 || !slices.IsSorted(Currencies[:]) {
		t.Errorf("Currencies has %d codes or is not sorted", len(Currencies))
	}
	for code, want := range map[string]bool{"nl": true, "NL": true, "Nl": true, "\u212ae": true, "us": true, "xk": true} {
		if _, ok := CountryIndex(code); ok != want {
			t.Errorf("CountryIndex(%q) exists = %v, want %v", code, ok, want)
		}
	}
	for _, code := range []string{"", "xx", "usa", "u", "İt", "İT", "nl ", "longlist", "../nl", "ｎｌ"} {
		if _, ok := CountryIndex(code); ok {
			t.Errorf("CountryIndex(%q) found a country", code)
		}
	}
	for code, want := range map[string]bool{"EUR": true, "eur": true, "Eur": true, "usd": true, "bob": true, "ßp": true} {
		if _, ok := CurrencyIndex(code); ok != want {
			t.Errorf("CurrencyIndex(%q) exists = %v, want %v", code, ok, want)
		}
	}
	for _, code := range []string{"", "XXX", "EU", "EURR", "E R"} {
		if _, ok := CurrencyIndex(code); ok {
			t.Errorf("CurrencyIndex(%q) found a currency", code)
		}
	}
	if strings.ToUpper(strings.Join(Currencies[:], "")) != strings.Join(Currencies[:], "") {
		t.Error("Currencies is not uppercase")
	}
}
