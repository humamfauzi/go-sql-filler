package generator

import (
	"context"
	"fmt"

	"github.com/brianvoe/gofakeit/v6"
)

// EmailGenerator generates valid email addresses
type EmailGenerator struct {
	Domain string // Optional custom domain
}

// NewEmailGenerator creates a new email generator
func NewEmailGenerator() *EmailGenerator {
	return &EmailGenerator{}
}

// Generate produces a random email address
func (g *EmailGenerator) Generate(ctx context.Context) (interface{}, error) {
	if g.Domain != "" {
		return fmt.Sprintf("%s@%s", gofakeit.Username(), g.Domain), nil
	}
	return gofakeit.Email(), nil
}

// PhoneGenerator generates phone numbers
type PhoneGenerator struct {
	Format string // Optional format, e.g., "###-###-####"
}

// NewPhoneGenerator creates a new phone generator
func NewPhoneGenerator() *PhoneGenerator {
	return &PhoneGenerator{}
}

// Generate produces a random phone number
func (g *PhoneGenerator) Generate(ctx context.Context) (interface{}, error) {
	if g.Format != "" {
		return gofakeit.Numerify(g.Format), nil
	}
	return gofakeit.Phone(), nil
}

// NameGenerator generates person names
type NameGenerator struct {
	Type string // "first", "last", or "full" (default)
}

// NewNameGenerator creates a new name generator
func NewNameGenerator() *NameGenerator {
	return &NameGenerator{
		Type: "full",
	}
}

// Generate produces a random name
func (g *NameGenerator) Generate(ctx context.Context) (interface{}, error) {
	switch g.Type {
	case "first":
		return gofakeit.FirstName(), nil
	case "last":
		return gofakeit.LastName(), nil
	case "full":
		return gofakeit.Name(), nil
	default:
		return gofakeit.Name(), nil
	}
}

// URLGenerator generates valid URLs
type URLGenerator struct {
	Scheme string // http or https (default: https)
}

// NewURLGenerator creates a new URL generator
func NewURLGenerator() *URLGenerator {
	return &URLGenerator{
		Scheme: "https",
	}
}

// Generate produces a random URL
func (g *URLGenerator) Generate(ctx context.Context) (interface{}, error) {
	return gofakeit.URL(), nil
}

// AddressGenerator generates street addresses
type AddressGenerator struct{}

// NewAddressGenerator creates a new address generator
func NewAddressGenerator() *AddressGenerator {
	return &AddressGenerator{}
}

// Generate produces a random address
func (g *AddressGenerator) Generate(ctx context.Context) (interface{}, error) {
	return gofakeit.Address().Address, nil
}

// CityGenerator generates city names
type CityGenerator struct{}

// NewCityGenerator creates a new city generator
func NewCityGenerator() *CityGenerator {
	return &CityGenerator{}
}

// Generate produces a random city name
func (g *CityGenerator) Generate(ctx context.Context) (interface{}, error) {
	return gofakeit.City(), nil
}

// CountryGenerator generates country names
type CountryGenerator struct{}

// NewCountryGenerator creates a new country generator
func NewCountryGenerator() *CountryGenerator {
	return &CountryGenerator{}
}

// Generate produces a random country name
func (g *CountryGenerator) Generate(ctx context.Context) (interface{}, error) {
	return gofakeit.Country(), nil
}

// CompanyGenerator generates company names
type CompanyGenerator struct{}

// NewCompanyGenerator creates a new company generator
func NewCompanyGenerator() *CompanyGenerator {
	return &CompanyGenerator{}
}

// Generate produces a random company name
func (g *CompanyGenerator) Generate(ctx context.Context) (interface{}, error) {
	return gofakeit.Company(), nil
}

// TextGenerator generates paragraphs of text
type TextGenerator struct {
	ParagraphCount int
	SentenceCount  int
	WordCount      int
}

// NewTextGenerator creates a new text generator
func NewTextGenerator() *TextGenerator {
	return &TextGenerator{
		ParagraphCount: 1,
		SentenceCount:  3,
		WordCount:      10,
	}
}

// Generate produces random text
func (g *TextGenerator) Generate(ctx context.Context) (interface{}, error) {
	if g.ParagraphCount > 1 {
		return gofakeit.Paragraph(g.ParagraphCount, g.SentenceCount, g.WordCount, " "), nil
	}
	return gofakeit.Sentence(g.WordCount), nil
}

// IPv4Generator generates IPv4 addresses
type IPv4Generator struct{}

// NewIPv4Generator creates a new IPv4 generator
func NewIPv4Generator() *IPv4Generator {
	return &IPv4Generator{}
}

// Generate produces a random IPv4 address
func (g *IPv4Generator) Generate(ctx context.Context) (interface{}, error) {
	return gofakeit.IPv4Address(), nil
}

// IPv6Generator generates IPv6 addresses
type IPv6Generator struct{}

// NewIPv6Generator creates a new IPv6 generator
func NewIPv6Generator() *IPv6Generator {
	return &IPv6Generator{}
}

// Generate produces a random IPv6 address
func (g *IPv6Generator) Generate(ctx context.Context) (interface{}, error) {
	return gofakeit.IPv6Address(), nil
}

// UsernameGenerator generates usernames
type UsernameGenerator struct{}

// NewUsernameGenerator creates a new username generator
func NewUsernameGenerator() *UsernameGenerator {
	return &UsernameGenerator{}
}

// Generate produces a random username
func (g *UsernameGenerator) Generate(ctx context.Context) (interface{}, error) {
	return gofakeit.Username(), nil
}
