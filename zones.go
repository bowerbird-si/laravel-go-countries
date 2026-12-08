package countries

import "slices"

// Timezones returns the IANA time zone names of the country, such as ["Africa/Cairo"], as PHP's
// getTimezones() lists them. The code is matched exactly as the data spells it: "US" has time
// zones, and a record coded "us" gives none. A country without time zones gives an empty slice; a
// country without an ISO alpha-2 code ("" or "0") gives nil, as PHP returns null.
//
// Except for "" and "0", PHP throws a ValueError for a code that is not two bytes long;
// Timezones gives an empty slice for it. The names are a snapshot of the PHP environment the shared fixtures were
// generated in (zones_gen.go names it), so they change when the fixtures are regenerated, not
// with the host's zoneinfo. Load them with time.LoadLocation as the application needs them.
func (c Country) Timezones() []string { return c.zones(countryTimezones) }

// Locales returns the ICU locales of the country, such as ["ar_EG"], as PHP's getLocales() lists
// them. The code is matched exactly as the data spells it, against every region ICU knows: a
// UN M49 code such as "419" gives its locales too. A country without locales gives an empty
// slice; a country without an ISO alpha-2 code gives nil, as PHP returns null. The codes are
// spelled as ICU spells them, so a script or region part keeps its case. Like Timezones, the
// list is a snapshot of the fixtures' environment.
func (c Country) Locales() []string { return c.zones(regionLocales) }

// zones looks the stored alpha-2 code up as PHP passes it to DateTimeZone and ResourceBundle.
// PHP returns early for a falsy code, which for a string is "" or "0".
func (c Country) zones(table map[string][]string) []string {
	alpha := c.Alpha2()
	if alpha == "" || alpha == "0" {
		return nil
	}
	if names := table[alpha]; len(names) > 0 {
		return slices.Clone(names)
	}
	return []string{}
}
