# 🛒 Go Web Scraper - Noon.com E-Commerce

A high-performance, production-ready web scraper for **Noon.com** e-commerce platform built in Go. This scraper uses headless Chrome (chromedp) to efficiently scrape JavaScript-rendered pages and extract product information including names, prices, images, and more.

[![Go Version](https://img.shields.io/badge/Go-1.24+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

## 📌 About This Project

This web scraper is specifically designed to extract product data from **Noon.com**, one of the largest e-commerce platforms in the Middle East. It handles JavaScript-rendered content using a headless browser and provides clean, structured data in JSON and CSV formats.

## ✨ Features

- 🚀 **Headless Browser** - Scrapes JavaScript-rendered pages using Chrome/Chromium
- 🎯 **Platform-Based Architecture** - Extensible design for adding new e-commerce platforms
- ⚡ **Concurrent Scraping** - Parallel processing for faster results
- 🛡️ **Rate Limiting** - Respectful scraping with configurable delays
- 📊 **Multiple Export Formats** - JSON and CSV output
- 🔍 **Product Search** - Search by query or scrape specific URLs
- 📦 **Complete Product Data** - Name, price, images, ratings, reviews, and more
- 🎛️ **CLI Interface** - Easy-to-use command-line tool

## 🌍 Target Platform

| Platform | Status | Regions | Products |
|----------|--------|---------|----------|
| **Noon.com** | ✅ Fully Supported | UAE, Saudi Arabia, Egypt | Electronics, Mobile, Fashion, Home & more |

**Why Noon.com?**
- One of the largest e-commerce platforms in the Middle East
- Wide range of products across multiple categories
- JavaScript-rendered content (requires headless browser)
- Rich product data including prices, ratings, and reviews

## 📋 Prerequisites

- Go 1.21 or higher
- Chrome or Chromium browser installed on your system

## 🚀 Quick Start

### Installation

```bash
# Clone the repository
git clone https://github.com/yourusername/go-web-scraper.git
cd go-web-scraper

# Download dependencies
go mod tidy

# Build the binary
go build -o webscraper .
```

### Basic Usage

```bash
# Search for products
./webscraper -search "laptop"

# Limit results to 10 products
./webscraper -search "iphone" -limit 10

# Enable verbose logging
./webscraper -search "mobile" -verbose
```

## 📖 Usage Examples

### Search Products

```bash
# Search with default settings (20 products, JSON + CSV)
./webscraper -search "laptop"

# Search with custom limit
./webscraper -search "headphones" -limit 50

# Save only JSON format
./webscraper -search "camera" -format json

# Custom output directory
./webscraper -search "watch" -output my-data
```

### Scrape Specific URLs

```bash
# Scrape a category page
./webscraper "https://www.noon.com/uae-en/electronics/"

# Scrape multiple URLs
./webscraper "https://www.noon.com/uae-en/laptops/" "https://www.noon.com/uae-en/phones/"
```

### Advanced Options

```bash
# Higher concurrency (faster, but more aggressive)
./webscraper -search "mobile" -concurrency 5

# Slower rate limiting (more polite)
./webscraper -search "laptop" -rate 5s

# Increase timeout for slow connections
./webscraper -search "tablet" -timeout 5m
```

## 🎛️ Command-Line Options

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `-search` | string | - | Search query for products |
| `-limit` | int | 20 | Maximum number of products to fetch |
| `-platform` | string | noon | E-commerce platform (currently: noon) |
| `-output` | string | output | Output directory for scraped data |
| `-format` | string | both | Output format: json, csv, or both |
| `-concurrency` | int | 2 | Maximum concurrent requests |
| `-rate` | duration | 3s | Rate limit between requests |
| `-timeout` | duration | 3m | Request timeout |
| `-verbose` | bool | false | Enable verbose logging |
| `-help` | bool | false | Show help message |

## 📂 Project Structure

```
go-web-scraper/
├── main.go                 # Application entry point
├── go.mod                  # Go module definition
├── go.sum                  # Dependency checksums
├── LICENSE                 # MIT License
├── README.md               # This file
├── .gitignore             # Git ignore rules
│
├── cli/                    # Command-line interface
│   └── cli.go             # CLI parsing and display
│
├── scraper/               # Core scraping logic
│   ├── types.go           # Data structures (Product, Config, etc.)
│   ├── platform.go        # Platform interface & registry
│   ├── noon_parser.go     # Noon.com implementation
│   └── scraper.go         # Main scraper engine
│
├── storage/               # Data persistence
│   └── storage.go         # JSON/CSV export
│
└── output/                # Scraped data output (gitignored)
    ├── products_*.json
    └── products_*.csv
```

## 📄 Output Examples

### JSON Format

```json
[
  {
    "url": "https://www.noon.com/uae-en/search?q=laptop",
    "platform": "noon",
    "page_title": "Online Shopping in Dubai, Abu Dhabi and all UAE",
    "products": [
      {
        "name": "Apple MacBook Air M2 13.6-Inch",
        "price": 4299.00,
        "currency": "AED",
        "image_url": "https://f.nooncdn.com/p/...",
        "product_url": "https://www.noon.com/uae-en/...",
        "in_stock": true
      }
    ],
    "total_found": 48,
    "scraped_at": "2026-01-20T18:30:00+05:00",
    "elapsed_time": 25000000000
  }
]
```

### CSV Format

```csv
Platform,SourceURL,Name,Price,Currency,ImageURL,ProductURL,InStock
noon,https://www.noon.com/...,Apple MacBook Air M2,4299.00,AED,https://f.nooncdn.com/...,https://www.noon.com/...,Yes
```

## 🔧 Technical Architecture

### Why Headless Browser?

Modern e-commerce platforms like Noon.com use:
- ✅ Client-side JavaScript rendering (React, Next.js)
- ✅ Anti-bot protection mechanisms
- ✅ Dynamic content loading (lazy loading, infinite scroll)

**chromedp** provides:
- Real browser environment
- JavaScript execution
- Cookie/session handling
- Anti-detection capabilities

### Scraping Flow

```
User Input → CLI Parser → Scraper Engine → Platform Parser (Noon) 
    → chromedp (Headless Chrome) → HTML Extraction → Product Parsing 
    → Data Validation → Storage (JSON/CSV) → Output
```

### Key Components

1. **Platform Parser Interface** - Extensible design for multiple platforms
2. **Headless Browser** - chromedp for JavaScript-rendered pages
3. **Concurrent Engine** - Goroutines with rate limiting
4. **Data Storage** - Flexible JSON/CSV export

## 🔌 Adding New Platforms

### Step 1: Create Parser

Create `scraper/amazon_parser.go`:

```go
type AmazonParser struct {
    baseURL string
}

func NewAmazonParser() *AmazonParser {
    return &AmazonParser{baseURL: "https://www.amazon.com"}
}

func (p *AmazonParser) Platform() Platform {
    return PlatformAmazon
}

func (p *AmazonParser) CanParse(url string) bool {
    return strings.Contains(strings.ToLower(url), "amazon.com")
}

// Implement other interface methods...
```

### Step 2: Register Parser

In `scraper/platform.go`:

```go
const (
    PlatformNoon   Platform = "noon"
    PlatformAmazon Platform = "amazon" // Add new platform
)

func NewParserRegistry() *ParserRegistry {
    return &ParserRegistry{
        parsers: []PlatformParser{
            NewNoonParser(),
            NewAmazonParser(), // Register new parser
        },
    }
}
```

## ⚠️ Ethical Considerations

- ✅ Respects `robots.txt`
- ✅ Implements rate limiting (default 3s between requests)
- ✅ Uses appropriate timeouts
- ✅ For **educational and research purposes only**
- ⚠️ Always check website Terms of Service
- ⚠️ Don't overload servers with excessive requests

## 🐛 Troubleshooting

### Browser Navigation Timeout

```bash
# Increase timeout
./webscraper -search "laptop" -timeout 5m
```

### Chrome/Chromium Not Found

Make sure Chrome is installed:
- **macOS**: `brew install --cask google-chrome`
- **Ubuntu**: `sudo apt install chromium-browser`
- **Windows**: Download from google.com/chrome

### No Products Found

- Verify Noon.com is accessible
- Check your internet connection
- Try with `-verbose` flag for detailed logs

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## ⭐ Show Your Support

If you find this project useful, please consider giving it a star!

## 📬 Contact

For issues and questions, please open an issue on GitHub.

---

**Disclaimer**: This tool is for educational purposes only. Always respect website Terms of Service and robots.txt. Use responsibly.
