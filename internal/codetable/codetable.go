// Package codetable holds the country and currency code tables that internal/gen writes, and the
// case conversion PHP applies to a code before it looks one up.
package codetable

import (
	"slices"
	"strings"
	"unicode"
)

// A code is two or three ASCII letters. PHP's case conversion may spell a letter with more bytes
// than its own, three at most, so nothing longer can be a code: it is refused before it is folded.
const (
	maxCountryCodeBytes  = 6
	maxCurrencyCodeBytes = 9
)

// CountryIndex returns the position of code in Countries, after PHP's mb_strtolower. The second
// result is false for anything that is not a code in the table.
func CountryIndex(code string) (int, bool) {
	if len(code) > maxCountryCodeBytes {
		return 0, false
	}
	i, ok := slices.BinarySearch(Countries[:], Lower(code))
	return i, ok
}

// CurrencyIndex returns the position of code in Currencies, after PHP's mb_strtoupper. The second
// result is false for anything that is not a code in the table.
func CurrencyIndex(code string) (int, bool) {
	if len(code) > maxCurrencyCodeBytes {
		return 0, false
	}
	i, ok := slices.BinarySearch(Currencies[:], Upper(code))
	return i, ok
}

// Lower is PHP's mb_strtolower, where it differs from Go's lowercasing. İ (U+0130) maps to i
// followed by U+0307, so Go would otherwise read "İT" as the code it. A capital sigma maps to the
// final sigma ς at the end of a word, by Unicode's Final_Sigma rule: it is preceded by a cased
// letter and not followed by one, skipping the characters between that case ignores. So PHP reads
// "ΑΣ" as ας and "Σ" as σ.
func Lower(s string) string {
	if !strings.ContainsAny(s, "İΣ") {
		return strings.ToLower(s)
	}
	runes := []rune(s)
	var b strings.Builder
	b.Grow(len(s) + 2)
	for i, r := range runes {
		switch {
		case r == 'İ':
			b.WriteString("i\u0307")
		case r == 'Σ' && finalSigma(runes, i):
			b.WriteRune('ς')
		default:
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// finalSigma reports whether the capital sigma at i ends a word: Unicode's Final_Sigma condition.
func finalSigma(runes []rune, i int) bool {
	before := i - 1
	for before >= 0 && caseIgnorable(runes[before]) {
		before--
	}
	if before < 0 || !cased(runes[before]) {
		return false
	}
	after := i + 1
	for after < len(runes) && caseIgnorable(runes[after]) {
		after++
	}
	return after == len(runes) || !cased(runes[after])
}

// cased reports whether r is a cased letter: a lowercase, uppercase or titlecase letter.
func cased(r rune) bool { return unicode.IsLower(r) || unicode.IsUpper(r) || unicode.IsTitle(r) }

// caseIgnorable reports whether r is case-ignorable: a mark, a format control or a modifier
// letter that the case algorithms skip, or a punctuation mark that separates letters within a word.
func caseIgnorable(r rune) bool {
	return unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf, unicode.Lm, unicode.Sk) ||
		strings.ContainsRune(".:'‘’··՚․‧︓﹕﹒．：", r)
}

// expansion is the uppercase form of r when PHP's mb_strtoupper writes it as several ASCII
// letters: ß and the Latin ligatures.
func expansion(r rune) string {
	switch r {
	case 'ß':
		return "SS"
	case '\uFB00':
		return "FF"
	case '\uFB01':
		return "FI"
	case '\uFB02':
		return "FL"
	case '\uFB05', '\uFB06':
		return "ST"
	}
	return ""
}

// Upper is PHP's mb_strtoupper. It expands ß and the Latin ligatures to their letters, so PHP
// reads "ßp" as the currency SSP, where Go's uppercasing keeps the ß. PHP's other expansions, such
// as ŉ to ʼN and the Greek and Armenian ones, contain a letter outside ASCII, so no code table
// holds their result; Go keeps those characters single.
func Upper(s string) string {
	if !strings.ContainsFunc(s, func(r rune) bool { return expansion(r) != "" }) {
		return strings.ToUpper(s)
	}
	var b strings.Builder
	b.Grow(len(s) + 4)
	for _, r := range s {
		if e := expansion(r); e != "" {
			b.WriteString(e)
		} else {
			b.WriteRune(unicode.ToUpper(r))
		}
	}
	return b.String()
}
