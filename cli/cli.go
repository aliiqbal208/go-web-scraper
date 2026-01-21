package cli

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

// Options holds all CLI options
type Options struct {
	Platform     string
	SearchQuery  string
	URLs         []string
	OutputDir    string
	OutputFormat string
	Concurrency  int
	RateLimit    time.Duration
	Timeout      time.Duration
	Limit        int
	Verbose      bool
	Help         bool
}

// Parse parses command line arguments and returns Options
func Parse() (*Options, error) {
	opts := &Options{}

	// Define flags
	flag.StringVar(&opts.Platform, "platform", "noon", "E-commerce platform: noon")
	flag.StringVar(&opts.SearchQuery, "search", "", "Search query for products")
	flag.StringVar(&opts.OutputDir, "output", "output", "Output directory for scraped data")
	flag.StringVar(&opts.OutputFormat, "format", "both", "Output format: json, csv, or both")
	flag.IntVar(&opts.Concurrency, "concurrency", 2, "Maximum number of concurrent requests")
	flag.DurationVar(&opts.RateLimit, "rate", time.Second*3, "Rate limit between requests")
	flag.DurationVar(&opts.Timeout, "timeout", 180*time.Second, "Request timeout")
	flag.IntVar(&opts.Limit, "limit", 20, "Maximum number of products to fetch")
	flag.BoolVar(&opts.Verbose, "verbose", false, "Enable verbose logging")
	flag.BoolVar(&opts.Help, "help", false, "Show help message")

	// Custom usage message
	flag.Usage = printUsage

	flag.Parse()

	// Show help if requested
	if opts.Help {
		printUsage()
		os.Exit(0)
	}

	// Get URLs from remaining arguments
	opts.URLs = flag.Args()

	// Validate
	if opts.SearchQuery == "" && len(opts.URLs) == 0 {
		return nil, fmt.Errorf("provide either -search query or URLs as arguments")
	}

	// Validate output format
	opts.OutputFormat = strings.ToLower(opts.OutputFormat)
	if opts.OutputFormat != "json" && opts.OutputFormat != "csv" && opts.OutputFormat != "both" {
		return nil, fmt.Errorf("invalid output format: %s (use json, csv, or both)", opts.OutputFormat)
	}

	// Validate platform
	opts.Platform = strings.ToLower(opts.Platform)
	if opts.Platform != "noon" {
		return nil, fmt.Errorf("unsupported platform: %s (supported: noon)", opts.Platform)
	}

	return opts, nil
}

// printUsage prints a custom usage message
func printUsage() {
	fmt.Print(`
╔═══════════════════════════════════════════════════════════════════════════════╗
║                 🛒 E-Commerce Product Scraper 🛒                              ║
╚═══════════════════════════════════════════════════════════════════════════════╝

Scrape products from e-commerce websites. Currently supports Noon.com.

USAGE:
    webscraper -search "laptop" -platform noon
    webscraper [URLs...]

EXAMPLES:
    # Search for products on Noon
    webscraper -search "iphone 15" -limit 50

    # Scrape specific category page
    webscraper "https://www.noon.com/uae-en/electronics/"

    # Save results in both JSON and CSV
    webscraper -search "laptop" -format both -output results

OPTIONS:
`)
	flag.PrintDefaults()
	fmt.Print(`
SUPPORTED PLATFORMS:
    noon     - noon.com (UAE, Saudi Arabia, Egypt)

OUTPUT:
    - JSON: Full structured product data
    - CSV:  Spreadsheet-friendly format with all product details

NOTE:
    This scraper uses a headless browser for JavaScript-rendered pages.
    Make sure Chrome/Chromium is installed on your system.
`)
}

// PrintBanner prints the application banner
func PrintBanner() {
	fmt.Print(`
███╗   ██╗ ██████╗  ██████╗ ███╗   ██╗    ███████╗ ██████╗██████╗  █████╗ ██████╗ ███████╗██████╗ 
████╗  ██║██╔═══██╗██╔═══██╗████╗  ██║    ██╔════╝██╔════╝██╔══██╗██╔══██╗██╔══██╗██╔════╝██╔══██╗
██╔██╗ ██║██║   ██║██║   ██║██╔██╗ ██║    ███████╗██║     ██████╔╝███████║██████╔╝█████╗  ██████╔╝
██║╚██╗██║██║   ██║██║   ██║██║╚██╗██║    ╚════██║██║     ██╔══██╗██╔══██║██╔═══╝ ██╔══╝  ██╔══██╗
██║ ╚████║╚██████╔╝╚██████╔╝██║ ╚████║    ███████║╚██████╗██║  ██║██║  ██║██║     ███████╗██║  ██║
╚═╝  ╚═══╝ ╚═════╝  ╚═════╝ ╚═╝  ╚═══╝    ╚══════╝ ╚═════╝╚═╝  ╚═╝╚═╝  ╚═╝╚═╝     ╚══════╝╚═╝  ╚═╝
                                                                                                  
                        E-Commerce Product Scraper
`)
}

// PrintStats prints scraping statistics
func PrintStats(totalURLs, successCount, failureCount, totalProducts int, duration time.Duration) {
	fmt.Println("\n" + strings.Repeat("═", 60))
	fmt.Println("🛒 SCRAPING RESULTS")
	fmt.Println(strings.Repeat("═", 60))
	fmt.Printf("  📁 URLs Processed:  %d\n", totalURLs)
	fmt.Printf("  ✅ Successful:      %d\n", successCount)
	fmt.Printf("  ❌ Failed:          %d\n", failureCount)
	fmt.Printf("  🛍️  Products Found:  %d\n", totalProducts)
	fmt.Printf("  ⏱️  Total Time:      %v\n", duration.Round(time.Millisecond))
	fmt.Println(strings.Repeat("═", 60))
}

// PrintProducts prints product summary
func PrintProducts(products []ProductSummary) {
	if len(products) == 0 {
		fmt.Println("\n⚠️  No products found.")
		return
	}

	fmt.Printf("\n📦 Found %d products:\n", len(products))
	fmt.Println(strings.Repeat("-", 80))

	for i, p := range products {
		if i >= 10 {
			fmt.Printf("   ... and %d more products\n", len(products)-10)
			break
		}
		name := p.Name
		if len(name) > 50 {
			name = name[:47] + "..."
		}
		fmt.Printf("  %2d. %-50s  %s %.2f\n", i+1, name, p.Currency, p.Price)
	}
	fmt.Println(strings.Repeat("-", 80))
}

// ProductSummary is a simplified product for display
type ProductSummary struct {
	Name     string
	Price    float64
	Currency string
}

// PrintError prints an error
func PrintError(err error) {
	fmt.Printf("❌ Error: %v\n", err)
}

// PrintSaved prints saved file paths
func PrintSaved(files []string) {
	fmt.Println("\n📄 Saved files:")
	for _, f := range files {
		fmt.Printf("   • %s\n", f)
	}
}
