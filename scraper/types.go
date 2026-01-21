package scraper

import "time"

// Product represents a product extracted from an e-commerce page
type Product struct {
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	Currency    string  `json:"currency"`
	OrigPrice   float64 `json:"original_price,omitempty"`
	Discount    string  `json:"discount,omitempty"`
	ImageURL    string  `json:"image_url,omitempty"`
	ProductURL  string  `json:"product_url"`
	Description string  `json:"description,omitempty"`
	Rating      float64 `json:"rating,omitempty"`
	Reviews     int     `json:"reviews,omitempty"`
	Brand       string  `json:"brand,omitempty"`
	Seller      string  `json:"seller,omitempty"`
	InStock     bool    `json:"in_stock"`
	SKU         string  `json:"sku,omitempty"`
	Category    string  `json:"category,omitempty"`
}

// ScrapedPage represents scraped product data from an e-commerce page
type ScrapedPage struct {
	URL         string        `json:"url"`
	Platform    string        `json:"platform"`
	PageTitle   string        `json:"page_title"`
	Products    []Product     `json:"products"`
	TotalFound  int           `json:"total_found"`
	ScrapedAt   time.Time     `json:"scraped_at"`
	ElapsedTime time.Duration `json:"elapsed_time"`
}

// ScrapeResult wraps the result of a scrape operation
type ScrapeResult struct {
	Data  *ScrapedPage
	Error error
}

// Config holds scraper configuration
type Config struct {
	MaxConcurrency int           // Maximum number of concurrent requests
	RateLimit      time.Duration // Minimum time between requests per domain
	Timeout        time.Duration // HTTP request timeout
	RetryAttempts  int           // Number of retry attempts on failure
	RetryDelay     time.Duration // Delay between retries
	UserAgent      string        // Custom User-Agent header
}

// DefaultConfig returns a sensible default configuration
func DefaultConfig() Config {
	return Config{
		MaxConcurrency: 3,
		RateLimit:      time.Second * 2,
		Timeout:        30 * time.Second,
		RetryAttempts:  3,
		RetryDelay:     time.Second * 2,
		UserAgent:      "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	}
}

// Stats holds scraping statistics
type Stats struct {
	TotalURLs     int           `json:"total_urls"`
	SuccessCount  int           `json:"success_count"`
	FailureCount  int           `json:"failure_count"`
	TotalProducts int           `json:"total_products"`
	TotalTime     time.Duration `json:"total_time"`
	AverageTime   time.Duration `json:"average_time"`
}
