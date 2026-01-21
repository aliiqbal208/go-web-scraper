package scraper

import (
	"context"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"
)

// Scraper is the main e-commerce product scraper
type Scraper struct {
	config   Config
	registry *ParserRegistry
	logger   *log.Logger
}

// New creates a new Scraper with the given configuration
func New(config Config) *Scraper {
	return &Scraper{
		config:   config,
		registry: NewParserRegistry(),
		logger:   log.Default(),
	}
}

// SetLogger sets a custom logger for the scraper
func (s *Scraper) SetLogger(logger *log.Logger) {
	s.logger = logger
}

// GetRegistry returns the parser registry
func (s *Scraper) GetRegistry() *ParserRegistry {
	return s.registry
}

// ScrapeURL scrapes products from a single URL
func (s *Scraper) ScrapeURL(ctx context.Context, url string) (*ScrapedPage, error) {
	parser := s.registry.GetParser(url)
	if parser == nil {
		return nil, fmt.Errorf("no parser found for URL: %s", url)
	}

	s.logger.Printf("Scraping %s using %s parser...", url, parser.Platform())

	// For Noon, use browser-based scraping
	if noonParser, ok := parser.(*NoonParser); ok {
		return noonParser.ScrapeWithBrowser(ctx, url, s.config.Timeout)
	}

	return nil, fmt.Errorf("parser does not support browser scraping")
}

// ScrapeSearch searches for products using a query
func (s *Scraper) ScrapeSearch(ctx context.Context, platform Platform, query string, limit int) (*ScrapedPage, error) {
	parser := s.registry.GetParserByPlatform(platform)
	if parser == nil {
		return nil, fmt.Errorf("no parser found for platform: %s", platform)
	}

	s.logger.Printf("Searching '%s' on %s...", query, platform)

	// For Noon, try API first then fall back to browser
	if noonParser, ok := parser.(*NoonParser); ok {
		return noonParser.ScrapeWithAPI(ctx, query, limit)
	}

	// Default: use search URL with browser
	searchURL := parser.GetSearchURL(query)
	return s.ScrapeURL(ctx, searchURL)
}

// ScrapeURLs scrapes products from multiple URLs concurrently
func (s *Scraper) ScrapeURLs(ctx context.Context, urls []string) ([]*ScrapedPage, *Stats) {
	startTime := time.Now()
	results := make([]*ScrapedPage, 0, len(urls))
	var resultsMu sync.Mutex

	stats := &Stats{TotalURLs: len(urls)}
	var successCount, failureCount int32

	// Create a buffered channel to limit concurrency
	semaphore := make(chan struct{}, s.config.MaxConcurrency)

	// Channel to receive results
	resultChan := make(chan ScrapeResult, len(urls))

	// WaitGroup to track completion
	var wg sync.WaitGroup

	// Launch goroutines for each URL
	for _, url := range urls {
		wg.Add(1)
		go func(targetURL string) {
			defer wg.Done()

			// Acquire semaphore slot
			select {
			case semaphore <- struct{}{}:
				defer func() { <-semaphore }()
			case <-ctx.Done():
				resultChan <- ScrapeResult{Error: ctx.Err()}
				return
			}

			// Rate limiting - wait between requests
			time.Sleep(s.config.RateLimit)

			// Perform the scrape with retries
			data, err := s.scrapeWithRetry(ctx, targetURL)
			resultChan <- ScrapeResult{Data: data, Error: err}
		}(url)
	}

	// Close result channel when all goroutines complete
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results
	for result := range resultChan {
		if result.Error != nil {
			atomic.AddInt32(&failureCount, 1)
			s.logger.Printf("Error: %v", result.Error)
		} else if result.Data != nil {
			atomic.AddInt32(&successCount, 1)
			resultsMu.Lock()
			results = append(results, result.Data)
			stats.TotalProducts += len(result.Data.Products)
			resultsMu.Unlock()
			s.logger.Printf("✓ Scraped %s - found %d products", result.Data.URL, len(result.Data.Products))
		}
	}

	// Calculate final stats
	stats.SuccessCount = int(successCount)
	stats.FailureCount = int(failureCount)
	stats.TotalTime = time.Since(startTime)
	if stats.SuccessCount > 0 {
		stats.AverageTime = stats.TotalTime / time.Duration(stats.SuccessCount)
	}

	return results, stats
}

// scrapeWithRetry attempts to scrape a URL with retry logic
func (s *Scraper) scrapeWithRetry(ctx context.Context, url string) (*ScrapedPage, error) {
	var lastErr error

	for attempt := 0; attempt <= s.config.RetryAttempts; attempt++ {
		if attempt > 0 {
			s.logger.Printf("Retry attempt %d for %s", attempt, url)
			select {
			case <-time.After(s.config.RetryDelay):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		data, err := s.ScrapeURL(ctx, url)
		if err == nil {
			return data, nil
		}
		lastErr = err

		// Don't retry on context cancellation
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}

	return nil, fmt.Errorf("failed after %d attempts: %w", s.config.RetryAttempts+1, lastErr)
}

// ScrapeWithCallback scrapes URLs and calls a callback for each result in real-time
func (s *Scraper) ScrapeWithCallback(ctx context.Context, urls []string, callback func(*ScrapedPage, error)) {
	semaphore := make(chan struct{}, s.config.MaxConcurrency)
	var wg sync.WaitGroup

	for _, url := range urls {
		wg.Add(1)
		go func(targetURL string) {
			defer wg.Done()

			select {
			case semaphore <- struct{}{}:
				defer func() { <-semaphore }()
			case <-ctx.Done():
				callback(nil, ctx.Err())
				return
			}

			time.Sleep(s.config.RateLimit)
			data, err := s.scrapeWithRetry(ctx, targetURL)
			callback(data, err)
		}(url)
	}

	wg.Wait()
}
