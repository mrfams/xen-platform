package refdata

import (
	"errors"
	"strings"
	"time"
	_ "time/tzdata"
)

var (
	countrySet  = make(map[string]bool, len(Countries))
	currencySet = make(map[string]bool, len(Currencies))
)

func init() {
	for _, c := range Countries {
		countrySet[c.Code] = true
	}
	for _, c := range Currencies {
		currencySet[c.Code] = true
	}
}

// NormalizeCountry cleans a country code to upper-case.
func NormalizeCountry(v string) string { return strings.ToUpper(strings.TrimSpace(v)) }

// NormalizeCurrency cleans a currency code to upper-case.
func NormalizeCurrency(v string) string { return strings.ToUpper(strings.TrimSpace(v)) }

// NormalizeTimezone trims a time-zone name.
func NormalizeTimezone(v string) string { return strings.TrimSpace(v) }

// ValidCountry reports whether v is a real ISO 3166-1 alpha-2 code.
func ValidCountry(v string) bool { return countrySet[NormalizeCountry(v)] }

// ValidCurrency reports whether v is an active ISO 4217 code.
func ValidCurrency(v string) bool { return currencySet[NormalizeCurrency(v)] }

// ValidTimezone reports whether v is a real IANA time zone name.
func ValidTimezone(v string) bool {
	v = NormalizeTimezone(v)
	if v == "" || v == "Local" || strings.ContainsAny(v, "\\\x00") {
		return false
	}
	_, err := time.LoadLocation(v)
	return err == nil
}

// CheckCountry validates and normalizes a country code.
func CheckCountry(v string, allowEmpty bool) (string, error) {
	v = NormalizeCountry(v)
	if v == "" {
		if allowEmpty {
			return "", nil
		}
		return "", errors.New("country is required")
	}
	if !countrySet[v] {
		return "", errors.New("country must be a real two-letter country code, for example US or GM")
	}
	return v, nil
}

// CheckCurrency validates and normalizes a currency code.
func CheckCurrency(v string, allowEmpty bool) (string, error) {
	v = NormalizeCurrency(v)
	if v == "" {
		if allowEmpty {
			return "", nil
		}
		return "", errors.New("currency is required")
	}
	if !currencySet[v] {
		return "", errors.New("currency must be a real three-letter currency code, for example USD or GMD")
	}
	return v, nil
}

// CheckTimezone validates and normalizes a time zone.
func CheckTimezone(v string, allowEmpty bool) (string, error) {
	v = NormalizeTimezone(v)
	if v == "" {
		if allowEmpty {
			return "", nil
		}
		return "", errors.New("time zone is required")
	}
	if !ValidTimezone(v) {
		return "", errors.New("time zone must be a real IANA time zone, for example UTC or Africa/Banjul")
	}
	return v, nil
}

// DefaultCurrency returns the common currency for a country, or "".
func DefaultCurrency(country string) string {
	return defaultCurrency[NormalizeCountry(country)]
}

// CurrencyMinorUnits returns the number of minor units for a currency code.
func CurrencyMinorUnits(code string) int {
	code = NormalizeCurrency(code)
	for _, c := range Currencies {
		if c.Code == code {
			return c.MinorUnits
		}
	}
	return 2
}

// Reference is the reference data list returned to clients.
func Reference() map[string]any {
	countries := make([]map[string]any, 0, len(Countries))
	for _, c := range Countries {
		countries = append(countries, map[string]any{
			"code":             c.Code,
			"name":             c.Name,
			"default_currency": defaultCurrency[c.Code],
		})
	}
	return map[string]any{
		"countries":  countries,
		"currencies": Currencies,
		"timezones":  Timezones,
	}
}
