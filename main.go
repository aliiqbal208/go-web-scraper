package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-web-scraper/cli"
	"github.com/go-web-scraper/scraper"
	"github.com/go-web-scraper/storage"
)

func main() {
	// Parse CLI options
	opts, err := cli.Parse()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintf(os.Stderr, "Use -help for usage information\n")
		os.Exit(1)
	}

	// Print banner
	cli.PrintBanner()

	// Create scraper config from options
	config := scraper.Config{
		MaxConcurrency: opts.Concurrency,
		RateLimit:      opts.RateLimit,
		Timeout:        opts.Timeout,
		RetryAttempts:  3,
		RetryDelay:     time.Second * 2,
		UserAgent:      "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
	}

	// Create scraper
	s := scraper.New(config)

	// Set up logger based on verbose flag
	if opts.Verbose {
		s.SetLogger(log.New(os.Stdout, "[SCRAPER] ", log.LstdFlags))
	} else {
		s.SetLogger(log.New(io.Discard, "", 0))
	}

	// Create context with cancellation for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		fmt.Println("\n\n⚠️  Received interrupt signal. Shutting down gracefully...")
		cancel()
	}()

	var results []*scraper.ScrapedPage
	var stats *scraper.Stats
	startTime := time.Now()

	// Determine scraping mode
	if opts.SearchQuery != "" {
		// Search mode
		fmt.Printf("🔍 Searching for '%s' on %s (limit: %d)...\n\n",
			opts.SearchQuery, opts.Platform, opts.Limit)

		platform := scraper.Platform(opts.Platform)
		result, err := s.ScrapeSearch(ctx, platform, opts.SearchQuery, opts.Limit)
		if err != nil {
			cli.PrintError(err)
			os.Exit(1)
		}

		// Enforce the limit by truncating products if needed
		if len(result.Products) > opts.Limit {
			result.Products = result.Products[:opts.Limit]
			result.TotalFound = opts.Limit
		}

		results = []*scraper.ScrapedPage{result}
		stats = &scraper.Stats{
			TotalURLs:     1,
			SuccessCount:  1,
			TotalProducts: len(result.Products),
			TotalTime:     time.Since(startTime),
		}
	} else {
		// URL mode
		fmt.Printf("🚀 Scraping %d URL(s)...\n\n", len(opts.URLs))
		results, stats = s.ScrapeURLs(ctx, opts.URLs)
	}

	// Print statistics
	cli.PrintStats(
		stats.TotalURLs,
		stats.SuccessCount,
		stats.FailureCount,
		stats.TotalProducts,
		stats.TotalTime,
	)

	// Print product summary
	var productSummaries []cli.ProductSummary
	for _, page := range results {
		for _, p := range page.Products {
			productSummaries = append(productSummaries, cli.ProductSummary{
				Name:     p.Name,
				Price:    p.Price,
				Currency: p.Currency,
			})
		}
	}
	cli.PrintProducts(productSummaries)

	// Save results if we have any products
	if stats.TotalProducts > 0 {
		store := storage.New(opts.OutputDir)
		savedFiles, err := store.SaveProducts(results, opts.OutputFormat)
		if err != nil {
			cli.PrintError(err)
			os.Exit(1)
		}
		cli.PrintSaved(savedFiles)
	}
}
