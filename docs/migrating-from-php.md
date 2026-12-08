# Migrating from PHP

This page lists each public call of rinvex/countries with its Go equivalent, then the behaviour that differs while porting code.

In the tables, `c` is a `countries.Country`, such as the one `countries.Lookup("eg")` returns.

## Loading countries and currencies

| PHP | Go |
| --- | --- |
| `country('eg')`, `CountryLoader::country('eg')` | `countries.Lookup("eg")` |
| `country('eg', false)` (the raw array) | `c.Attributes()` on `countries.Lookup("eg")`, or `json.Marshal(c)` |
| `countries()` | `countries.Shortlist()` |
| `countries(true)` | `countries.All()` |
| `countries(false, true)`, `countries(true, true)` | the same: every record is already a `Country` |
| `currencies()`, `CurrencyLoader::currencies()` | `countries.CurrencyCodes()` |
| `currencies(true)` | `countries.Currencies()` |
| (no PHP equivalent) | `countries.LookupCurrency("eur")`, `countries.Valid("nl")` |
| `CountryLoader::where('capital', 'Cairo')` | `countries.Where("capital", "=", "Cairo")` |
| `CountryLoader::where('geo.area', '>', 1000000)` | `countries.Where("geo.area", ">", 1000000)` |
| `CountryLoader::where(['a', 'b'], '=', $v)` | `countries.WherePath([]string{"a", "b"}, "=", v)` |
| `CountryLoaderException` | `countries.ErrInvalidCountry`, matched with `errors.Is` |

PHP's `countries()` keys its array by code; Go returns a slice in the same order. Build a map with
`c.Alpha2()` if you need one.

## The Country object

| PHP | Go |
| --- | --- |
| `new Country($attributes)` | `countries.New(attrs)` |
| `$country->getAttributes()`, `get(null)` | `c.Attributes()` |
| `$country->get('geo.area')` | `c.Get("geo.area")` |
| `$country->get('key', $default)` | `v, ok := c.Get("key")`, then use the default when `!ok` |
| `$country->set('capital', 'X')` | `c, err = c.With("capital", "X")` |
| `$country->setAttributes($attributes)` | `countries.New(attrs)` |

## Names, codes and languages

| PHP | Go |
| --- | --- |
| `getName()` | `c.Name()` |
| `getOfficialName()` | `c.OfficialName()` |
| `getNativeName()` | `c.NativeName()` |
| `getNativeName('fra')` | `c.NativeNameIn("fra")` |
| `getNativeOfficialName()` | `c.NativeOfficialName()` |
| `getNativeOfficialName('fra')` | `c.NativeOfficialNameIn("fra")` |
| `getNativeNames()` | `c.NativeNames()` |
| `getDemonym()` | `c.Demonym()` |
| `getCapital()` | `c.Capital()` |
| `getIsoAlpha2()` | `c.Alpha2()` |
| `getIsoAlpha3()` | `c.Alpha3()` |
| `getIsoNumeric()` | `c.NumericCode()` |
| `getTld()` | `c.TLD()` |
| `getTlds()` | `c.TLDs()` |
| `getAltSpellings()` | `c.AltSpellings()` |
| `getLanguage()` | `c.Language()` |
| `getLanguage('fra')` | `c.LanguageIn("fra")` |
| `getLanguages()` | `c.Languages()` |
| `getTranslations()` | `c.Translations()` |
| `getTranslation()` | `c.Translation()` |
| `getTranslation('deu')` | `c.TranslationIn("deu")` |
| `getEmoji()` | `c.Emoji()` |

A translation is a `Translation` with `Common()` and `Official()`, where PHP returns
`['common' => …, 'official' => …]`.

## Currencies

| PHP | Go |
| --- | --- |
| `getCurrency()` | `c.Currency()` |
| `getCurrency('usd')` | `c.CurrencyIn("usd")` |
| `getCurrencies()` | `c.Currencies()` |
| `$currency['iso_4217_code']` | `cur.Code()` |
| `$currency['iso_4217_name']` | `cur.Name()` |
| `$currency['iso_4217_numeric']` | `cur.Numeric()` |
| `$currency['iso_4217_minor_unit']` | `cur.MinorUnit()` |

## Geography

| PHP | Go |
| --- | --- |
| `getGeodata()` | `c.Geo()`, or `c.Get("geo")` for the array |
| `getContinent()` | `c.Geo().Continent()` (and `Continents()` for the map) |
| `usesPostalCode()` | `c.Geo().UsesPostalCode()`, a `Tristate` |
| `getLatitude()`, `getLongitude()` | `c.Geo().Latitude()`, `c.Geo().Longitude()` |
| `getLatitudeDesc()`, `getLongitudeDesc()` | `c.Geo().LatitudeDesc()`, `c.Geo().LongitudeDesc()` |
| `getMaxLatitude()`, `getMaxLongitude()` | `c.Geo().MaxLatitude()`, `c.Geo().MaxLongitude()` |
| `getMinLatitude()`, `getMinLongitude()` | `c.Geo().MinLatitude()`, `c.Geo().MinLongitude()` |
| `getArea()` | `c.Geo().Area()`, a `float64`. PHP rejects every float with a `TypeError`. Use `Get("geo.area")` for the exact value. |
| `getRegion()`, `getSubregion()` | `c.Geo().Region()`, `c.Geo().Subregion()` |
| `getRegionCode()`, `getSubregionCode()` | `c.Geo().RegionCode()`, `c.Geo().SubregionCode()` |
| `getWorldRegion()` | `c.Geo().WorldRegion()` |
| `isLandlocked()` | `c.Geo().Landlocked()`, a `Tristate` |
| `getBorders()` | `c.Geo().Borders()` |
| `isIndependent()` | `c.Geo().Independence()`: a string such as `"Yes"`, as in PHP |

## Dialling

| PHP | Go |
| --- | --- |
| `getCallingCode()` | `c.Dialling().CallingCode()` |
| `getCallingCodes()` | `c.Dialling().CallingCodes()` |
| `getNationalPrefix()` | `c.Dialling().NationalPrefix()` |
| `getNationalNumberLength()` | `c.Dialling().NationalNumberLength()` |
| `getNationalNumberLengths()` | `c.Dialling().NationalNumberLengths()` |
| `getNationalDestinationCodeLength()` | `c.Dialling().NationalDestinationCodeLength()` |
| `getnationaldestinationcodelengths()` | `c.Dialling().NationalDestinationCodeLengths()` |
| `getInternationalPrefix()` | `c.Dialling().InternationalPrefix()` |

## Extra codes and classifications

| PHP | Go |
| --- | --- |
| `getExtra()` | `c.Extra()`, or `c.Get("extra")` for the array |
| `getGeonameid()` | `c.Extra().GeonameID()` |
| `getEdgar()` | `c.Extra().EDGAR()` |
| `getItu()` | `c.Extra().ITU()` |
| `getMarc()` | `c.Extra().MARC()` |
| `getWmo()` | `c.Extra().WMO()` |
| `getDs()` | `c.Extra().DS()` |
| `getFifa()` | `c.Extra().FIFA()` |
| `getFips()` | `c.Extra().FIPS()` |
| `getGaul()` | `c.Extra().GAUL()` |
| `getIoc()` | `c.Extra().IOC()` |
| `getCowc()` | `c.Extra().COWC()` |
| `getCown()` | `c.Extra().COWN()` |
| `getFao()` | `c.Extra().FAO()` |
| `getImf()` | `c.Extra().IMF()` |
| `getAr5()` | `c.Extra().AR5()` |
| `getAddressFormat()` | `c.Extra().AddressFormat()` |
| `isEuMember()` | `c.Extra().EUMember()`, a `Tristate` |
| `getDataProtection()` | `c.Extra().DataProtection()` |
| `getVatRates()` | `c.Extra().VATRates()`, with `Standard()`, `Reduced()`, `SuperReduced()`, `Parking()` |

## Assets, time zones and locales

| PHP | Go |
| --- | --- |
| `getFlag()` | `flags.SVG(c.Alpha2())` |
| `getGeoJson()` | `geojson.Lookup(c.Alpha2())`, as `[]byte` |
| `getDivisions()` | `divisions.Lookup(c.Alpha2())` |
| `getDivision('ALX')` | `set.Get("ALX")` on the `divisions.Set` |
| `getTimezones()` | `c.Timezones()` |
| `getLocales()` | `c.Locales()` |

## Laravel

| PHP | Go |
| --- | --- |
| `'country' => 'required\|country'` | `rule.Field(&f.Country, rule.Required, countryrule.Country())` |
| `'currency' => 'currency'` | `rule.Field(&f.Currency, countryrule.Currency())` |
| `CountryServiceProvider` | nothing: the rules are values, see [Validation](validation.md) |
| `validation.invalid_country` translation | `countryrule.Country().Message("…")` |
| `validation.invalid_currency` translation | `countryrule.Currency().Message("…")` |

## Behaviour that differs

Most code ports line by line. These differences matter while you port:

- **Errors instead of exceptions and `null`.** `Lookup` returns `ErrInvalidCountry`, `New` and `With`
  return `ErrMissingAttributes` or `ErrInvalidValue`, `Where` returns `ErrInvalidOperator`,
  `ErrInvalidPath` or `ErrInvalidValue`. `flags.SVG`, `geojson.Lookup` and `divisions.Lookup` return
  `ErrInvalidCountry` for an unknown code, where PHP's getters return `null`. Check them with
  `errors.Is`.
- **Codes only.** PHP builds a file path from the code given to `country()`; `Lookup` accepts country
  codes and nothing else.
- **No silent `=`.** An unknown `where` operator is an error, not an equality test. A path longer than
  512 bytes, dots included, or more than 32 segments is `ErrInvalidPath`; PHP has no limit.
  `WherePath` takes string segments only: PHP's key array can hold other values, such as a `null`
  that ends the walk there. An earlier wildcard collapses the results only if another `*` follows,
  as in `['currency', '*', null, '*']` but not `['currency', '*', null]`. A JSON number beyond the
  range of a double is `ErrInvalidValue`; PHP reads it as `INF`.
  A `json.Number` that is not a JSON number, such as `+1`, `01` or `NaN`, which Go's own parsers
  read, is refused the same way by `New`, `With` and `Where`.
- **No `TypeError`s.** Where PHP's declared return type rejects the data, the port returns a value: the
  fractional area of Monaco, the US Minor Outlying Islands and the Vatican; an empty string for codes the
  data holds as the integer 0 (EDGAR, ITU, FIFA, MARC, the international prefix); 0 and an empty list for
  Kosovo's missing number lengths; the calling code and currency of a short-list record; an empty slice
  of time zones for a code of another byte length than two. For `""` and `"0"`, the port returns
  `nil` and PHP returns `null`.
- **The Maldives' data protection.** Its own record holds `false`; `DataProtection()` returns `""`.
- **Values, not objects.** `With` returns a copy; the original never changes. There is no `set()`:
  `With` reports `ErrMissingAttributes` for a value that empties a mandatory attribute, which PHP's
  `set()` stores. `New` refuses a code that is not a string, which PHP passes through. For an
  attribute that `With` gave another shape, a typed getter returns its zero value, where PHP's
  typed getters throw if the value violates the declared type and its untyped getters return it.
  PHP also returns a map intact from `getTlds()`, where `TLDs()` returns `nil`. The map getters keep
  a list keyed by its index and read each element as their type, where PHP returns the list as it is.
  `TranslationIn()` returns a native name that is not a record as it holds it, where PHP's
  `getTranslation()` throws.
- **Three-state booleans.** `UsesPostalCode()`, `Landlocked()` and `EUMember()` return a `Tristate`.
  `.True()` is PHP's answer; `.Known()` tells "not recorded" from `false`.
- **Empty instead of `null`.** Getters return zero values for missing data. `divisions.Lookup` returns an
  empty `Set` for a country without divisions, and `Set.Get` reports an unknown division code as not
  found. Use `Get` when you need to tell absent from empty.
- **Keys that compare in no consistent order.** `Translations()` keeps the port's own order for
  native-name keys such as `" 10"`, `"!"` and `10`, where PHP's comes from its sort algorithm. Every
  name is found by its key.
- **Fixed time zone and locale lists.** They come from the pinned test environment, not from the server.
- **Validation messages in English**, rules placed on fields instead of named in a rules string, and
  a rule that skips and runs on other values than Laravel's: see
  [Validation](validation.md#what-counts-as-blank).

[`parity.toml`](https://github.com/bowerbird-si/laravel-go-countries/blob/main/parity.toml) lists each
difference with its reason and its tests.

Next: [Troubleshooting](troubleshooting.md).
