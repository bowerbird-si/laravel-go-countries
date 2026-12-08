package countries

import (
	"github.com/bowerbird-si/laravel-go-countries/internal/attr"
	"github.com/bowerbird-si/laravel-go-countries/internal/phpcmp"
)

// Geo is a country's geographic data, the fields PHP's getGeodata() returns. The zero value returns
// what a country without the value returns.
type Geo struct{ c Country }

// Continent returns the name of the country's continent, such as "Africa". PHP: getContinent().
func (g Geo) Continent() string {
	if v, ok := attr.First(g.c.array("geo.continent")); ok && phpcmp.Truthy(v) {
		return asString(v)
	}
	return ""
}

// Continents returns the continent by its two-letter code, such as "AF" for "Africa": PHP's
// geo.continent array, of which getContinent() returns the first value.
func (g Geo) Continents() Map[string] { return stringMap(g.c.raw("geo.continent")) }

// UsesPostalCode reports whether the country uses postal codes. PHP: usesPostalCode().
func (g Geo) UsesPostalCode() Tristate { return tristate(g.c.raw("geo.postal_code")) }

// Latitude returns the latitude in degrees and minutes, such as "27 00 N". PHP: getLatitude().
func (g Geo) Latitude() string { return g.text("latitude") }

// Longitude returns the longitude in degrees and minutes, such as "30 00 E". PHP: getLongitude().
func (g Geo) Longitude() string { return g.text("longitude") }

// LatitudeDesc returns the center latitude as a decimal string. PHP: getLatitudeDesc().
func (g Geo) LatitudeDesc() string { return g.text("latitude_desc") }

// LongitudeDesc returns the center longitude as a decimal string. PHP: getLongitudeDesc().
func (g Geo) LongitudeDesc() string { return g.text("longitude_desc") }

// MaxLatitude returns the northernmost latitude as a decimal string. PHP: getMaxLatitude().
func (g Geo) MaxLatitude() string { return g.text("max_latitude") }

// MaxLongitude returns the easternmost longitude as a decimal string. PHP: getMaxLongitude().
func (g Geo) MaxLongitude() string { return g.text("max_longitude") }

// MinLatitude returns the southernmost latitude as a decimal string. PHP: getMinLatitude().
func (g Geo) MinLatitude() string { return g.text("min_latitude") }

// MinLongitude returns the westernmost longitude as a decimal string. PHP: getMinLongitude().
func (g Geo) MinLongitude() string { return g.text("min_longitude") }

// Area returns the land area in square kilometers, such as 1002450, as a float64. PHP declares
// getArea() as an integer and throws a TypeError for any float, the fractional area of three
// countries included; Area returns it. An integer beyond 2^53 can lose precision in a float64, where
// PHP returns every integer exactly: Get("geo.area") returns the data's exact value.
func (g Geo) Area() float64 {
	area, _ := attr.Float(g.c.raw("geo.area"))
	return area
}

// Region returns the region, such as "Africa". PHP: getRegion().
func (g Geo) Region() string { return g.text("region") }

// Subregion returns the subregion, such as "Northern Africa". PHP: getSubregion().
func (g Geo) Subregion() string { return g.text("subregion") }

// WorldRegion returns the world region, such as "EMEA". PHP: getWorldRegion().
func (g Geo) WorldRegion() string { return g.text("world_region") }

// RegionCode returns the M49 region code, such as "002". PHP: getRegionCode().
func (g Geo) RegionCode() string { return g.text("region_code") }

// SubregionCode returns the M49 subregion code, such as "015". PHP: getSubregionCode().
func (g Geo) SubregionCode() string { return g.text("subregion_code") }

// Landlocked reports whether the country has no coast. PHP: isLandlocked().
func (g Geo) Landlocked() Tristate { return tristate(g.c.raw("geo.landlocked")) }

// Borders returns the ISO alpha-2 codes of the neighboring countries. PHP: getBorders().
func (g Geo) Borders() []string { return attr.Strings(g.c.raw("geo.borders")) }

// Independence returns how the country stands, such as "Yes", "Territory of GB" or "In contention".
// PHP: isIndependent(), which returns this string and not a bool.
func (g Geo) Independence() string { return g.text("independent") }

// text is a PHP getter declared as ?string: the string, or "" when the data holds null, nothing,
// or another type, for which PHP throws a TypeError.
func (g Geo) text(key string) string { return g.c.text("geo." + key) }
