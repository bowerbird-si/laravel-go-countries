package countries

import (
	"slices"

	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
)

// Extra is the rest of a country's data: the codes assigned by other organizations and a few
// classifications. The zero value returns what a country without the value returns. PHP has one
// getter per field, and getExtra() returns the whole array. The integer getters return an int64:
// the data's integer, the same on every architecture.
type Extra struct{ c Country }

// GeonameID returns the GeoNames feature ID. PHP: getGeonameid().
func (e Extra) GeonameID() int64 { return e.number("geonameid") }

// EDGAR returns the code of the SEC's EDGAR system, such as "H2". PHP: getEdgar(), which throws a
// TypeError for the 46 countries where the data holds the integer 0 in place of a code.
func (e Extra) EDGAR() string { return e.text("edgar") }

// ITU returns the code assigned by the International Telecommunication Union, such as "EGY". PHP:
// getItu(), which throws a TypeError for the 16 countries where the data holds the integer 0.
func (e Extra) ITU() string { return e.text("itu") }

// MARC returns the MAchine-Readable Cataloging code of the Library of Congress. PHP: getMarc(),
// which throws a TypeError for the four countries where the data holds the integer 0.
func (e Extra) MARC() string { return e.text("marc") }

// WMO returns the abbreviation of the World Meteorological Organization, such as "EG". PHP: getWmo().
func (e Extra) WMO() string { return e.text("wmo") }

// DS returns the distinguishing sign of vehicles in international traffic, such as "ET". PHP: getDs().
func (e Extra) DS() string { return e.text("ds") }

// FIFA returns the code assigned by FIFA, such as "EGY". PHP: getFifa(), which throws a TypeError
// for the 12 countries where the data holds the integer 0.
func (e Extra) FIFA() string { return e.text("fifa") }

// FIPS returns the code of the US Federal Information Processing Standards, such as "EG". PHP: getFips().
func (e Extra) FIPS() string { return e.text("fips") }

// GAUL returns the code of the FAO's Global Administrative Unit Layers. PHP: getGaul().
func (e Extra) GAUL() int64 { return e.number("gaul") }

// IOC returns the code assigned by the International Olympic Committee, such as "EGY". PHP: getIoc().
func (e Extra) IOC() string { return e.text("ioc") }

// COWC returns the letter code of the Correlates of War project, such as "EGY". PHP: getCowc().
func (e Extra) COWC() string { return e.text("cowc") }

// COWN returns the number code of the Correlates of War project. PHP: getCown().
func (e Extra) COWN() int64 { return e.number("cown") }

// FAO returns the code of the Food and Agriculture Organization. PHP: getFao().
func (e Extra) FAO() int64 { return e.number("fao") }

// IMF returns the code of the International Monetary Fund. PHP: getImf().
func (e Extra) IMF() int64 { return e.number("imf") }

// AR5 returns the region of the IPCC's Fifth Assessment Report, such as "MAF". PHP: getAr5().
func (e Extra) AR5() string { return e.text("ar5") }

// AddressFormat returns the address format, with {{recipient}}, {{street}}, {{postalcode}},
// {{city}} and {{country}} placeholders, or "" for the countries that have none. PHP:
// getAddressFormat().
func (e Extra) AddressFormat() string { return e.text("address_format") }

// EUMember reports whether the country is a member of the European Union. The data says so for 27
// countries, says no for the United Kingdom alone, and says nothing for the rest, which are
// Unknown. PHP: isEuMember().
func (e Extra) EUMember() Tristate { return tristate(e.c.raw("extra.eu_member")) }

// DataProtection returns the data-protection regime, "GDPR" or "Other". PHP: getDataProtection(),
// which returns the boolean false for the Maldives, where the data holds it in place of a string;
// here that country reports "".
func (e Extra) DataProtection() string { return e.text("data_protection") }

// VATRates returns the value-added tax rates. PHP: getVatRates().
func (e Extra) VATRates() VATRates {
	obj, ok := e.c.raw("extra.vat_rates").(*attr.Object)
	if !ok {
		return VATRates{}
	}
	r := VATRates{record: obj}
	r.standard, _ = attr.Float(entryValue(obj, "standard"))
	if list, ok := entryValue(obj, "reduced").([]any); ok {
		for _, rate := range list {
			if f, ok := attr.Float(rate); ok {
				r.reduced = append(r.reduced, f)
			}
		}
	}
	r.superReduced, _ = attr.Float(entryValue(obj, "super_reduced"))
	r.parking, _ = attr.Float(entryValue(obj, "parking"))
	return r
}

// VATRates are a country's value-added tax rates, in percent, such as {Standard: 21, Reduced: [6, 12]}.
// The zero value has no rates.
//
// A VATRates value marshals to the record the data holds, as PHP's getVatRates() returns it.
type VATRates struct {
	standard     float64
	reduced      []float64
	superReduced float64
	parking      float64
	record       *attr.Object
}

// IsZero reports whether there are no rates. Go-only: PHP has no such method.
func (v VATRates) IsZero() bool { return v.record == nil }

// MarshalJSON writes the record the data holds: standard, reduced, super_reduced and parking as the
// upstream has them, and null when there are no rates. Go-only: encoding/json calls it.
func (v VATRates) MarshalJSON() ([]byte, error) {
	if v.record == nil {
		return []byte("null"), nil
	}
	return attr.Marshal(v.record)
}

// Standard returns the standard rate, such as 21: the standard of PHP's vat_rates.
func (v VATRates) Standard() float64 { return v.standard }

// Reduced returns the reduced rates, such as [6, 12]; a country without any gives nil. PHP: reduced.
func (v VATRates) Reduced() []float64 { return slices.Clone(v.reduced) }

// SuperReduced returns the super-reduced rate, where there is one, and 0 otherwise. PHP: super_reduced.
func (v VATRates) SuperReduced() float64 { return v.superReduced }

// Parking returns the parking rate, where there is one, and 0 otherwise. PHP: parking.
func (v VATRates) Parking() float64 { return v.parking }

// text is a PHP getter declared as ?string: the string, or "" when the data holds null, nothing,
// or another type, for which PHP throws a TypeError.
func (e Extra) text(key string) string { return e.c.text("extra." + key) }

// number is a PHP getter declared as ?int: the integer, or 0 when the data holds null, nothing or
// another type.
func (e Extra) number(key string) int64 {
	n, _ := attr.Int(e.c.raw("extra." + key))
	return n
}
