package scraper

import (
	"io"
)

// Platform represents a supported e-commerce platform
type Platform string

const (
	PlatformNoon    Platform = "noon"
	PlatformAmazon  Platform = "amazon"
	PlatformUnknown Platform = "unknown"
)

// PlatformParser is the interface that all platform-specific parsers must implement
type PlatformParser interface {
	// Platform returns the platform name
	Platform() Platform

	// CanParse checks if this parser can handle the given URL
	CanParse(url string) bool

	// Parse extracts products from the HTML content
	Parse(r io.Reader, url string) (*ScrapedPage, error)

	// GetSearchURL builds a search URL for the platform
	GetSearchURL(query string) string
}

// ParserRegistry holds all registered platform parsers
type ParserRegistry struct {
	parsers []PlatformParser
}

// NewParserRegistry creates a new parser registry with all platform parsers
func NewParserRegistry() *ParserRegistry {
	return &ParserRegistry{
		parsers: []PlatformParser{
			NewNoonParser(),
			// Add more platform parsers here:
			// NewAmazonParser(),
			// NewEbayParser(),
		},
	}
}

// GetParser returns the appropriate parser for the given URL
func (r *ParserRegistry) GetParser(url string) PlatformParser {
	for _, parser := range r.parsers {
		if parser.CanParse(url) {
			return parser
		}
	}
	return nil
}

// GetParserByPlatform returns the parser for a specific platform
func (r *ParserRegistry) GetParserByPlatform(platform Platform) PlatformParser {
	for _, parser := range r.parsers {
		if parser.Platform() == platform {
			return parser
		}
	}
	return nil
}

// ListPlatforms returns all supported platforms
func (r *ParserRegistry) ListPlatforms() []Platform {
	platforms := make([]Platform, len(r.parsers))
	for i, parser := range r.parsers {
		platforms[i] = parser.Platform()
	}
	return platforms
}
