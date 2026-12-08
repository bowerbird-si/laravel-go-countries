package countries

import (
	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/phpcmp"
)

// Dialling is a country's telephone dialling data. The name keeps the upstream's British spelling,
// which the data key dialling uses as well. The zero value returns what a country without the
// value returns. PHP has one getter per field; each method names its own.
type Dialling struct{ c Country }

// CallingCode returns the first country calling code, without the plus, such as "20". PHP:
// getCallingCode(), which falls back to the top-level calling_code of the short list and then
// throws a TypeError for its scalar; here that scalar is the code.
func (d Dialling) CallingCode() string {
	if v, ok := attr.First(d.c.array("dialling.calling_code")); ok && phpcmp.Truthy(v) {
		return asString(v)
	}
	switch legacy := d.c.raw("calling_code").(type) {
	case []any, *attr.Object:
		if v, ok := attr.First(legacy); ok && phpcmp.Truthy(v) {
			return asString(v)
		}
	case string:
		return legacy
	}
	return ""
}

// CallingCodes returns every country calling code, such as ["1809", "1829", "1849"]. PHP:
// getCallingCodes().
func (d Dialling) CallingCodes() []string { return attr.Strings(d.c.raw("dialling.calling_code")) }

// NationalPrefix returns the prefix that starts a domestic long-distance call, such as "0". PHP:
// getNationalPrefix().
func (d Dialling) NationalPrefix() string { return d.text("national_prefix") }

// NationalNumberLength returns the length of a national phone number, as an int64: the data's
// integer, the same on every architecture. PHP: getNationalNumberLength(), which throws a
// TypeError when the data has null, as it has for XK.
func (d Dialling) NationalNumberLength() int64 { return d.firstLength("national_number_lengths") }

// NationalNumberLengths returns every length a national phone number can have, each an int64, the
// data's integer. PHP: getNationalNumberLengths().
func (d Dialling) NationalNumberLengths() []int64 {
	return attr.Ints(d.c.raw("dialling.national_number_lengths"))
}

// NationalDestinationCodeLength returns the length of an area code, as an int64: the data's
// integer, the same on every architecture. PHP: getNationalDestinationCodeLength(), which throws a
// TypeError when the data has null, as it has for XK.
func (d Dialling) NationalDestinationCodeLength() int64 {
	return d.firstLength("national_destination_code_lengths")
}

// NationalDestinationCodeLengths returns every length an area code can have, each an int64. PHP:
// getnationaldestinationcodelengths(), whose name is all lower case there.
func (d Dialling) NationalDestinationCodeLengths() []int64 {
	return attr.Ints(d.c.raw("dialling.national_destination_code_lengths"))
}

// InternationalPrefix returns the prefix of an international call, such as "00". PHP:
// getInternationalPrefix(), which throws a TypeError for the three countries where the data holds
// the integer 0 in place of a string; here they report no prefix.
func (d Dialling) InternationalPrefix() string { return d.text("international_prefix") }

// firstLength is PHP's current(get("dialling.{$key}", [])) ?: null: the first length, or 0 when
// there is none or the data has null, where PHP throws a TypeError.
func (d Dialling) firstLength(key string) int64 {
	if v, ok := attr.First(d.c.array("dialling." + key)); ok && phpcmp.Truthy(v) {
		if n, ok := attr.Int(v); ok {
			return n
		}
	}
	return 0
}

// text is a PHP getter declared as ?string: the string, or "" when the data holds null, nothing,
// or another type, for which PHP throws a TypeError.
func (d Dialling) text(key string) string { return d.c.text("dialling." + key) }
