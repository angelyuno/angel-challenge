package shared

// Country represents ISO 3166-1 alpha-2 country codes for Latin American countries
type Country string

const (
	CountryMexico    Country = "MX"
	CountryBrazil    Country = "BR"
	CountryColombia  Country = "CO"
	CountryArgentina Country = "AR"
	CountryChile     Country = "CL"
	CountryPeru      Country = "PE"
	CountryUSA       Country = "US"
)

// IsValid checks if the country code is valid
func (c Country) IsValid() bool {
	switch c {
	case CountryMexico, CountryBrazil, CountryColombia, CountryArgentina, CountryChile, CountryPeru, CountryUSA:
		return true
	default:
		return false
	}
}

// String returns the string representation of the country
func (c Country) String() string {
	return string(c)
}
