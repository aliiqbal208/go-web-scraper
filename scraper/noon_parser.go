package scraper

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"log"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

// NoonParser handles scraping products from noon.com
type NoonParser struct {
	baseURL   string
	priceRe   *regexp.Regexp
	ratingRe  *regexp.Regexp
	reviewsRe *regexp.Regexp
}

// NewNoonParser creates a new Noon.com parser
func NewNoonParser() *NoonParser {
	return &NoonParser{
		baseURL:   "https://www.noon.com",
		priceRe:   regexp.MustCompile(`[\d,]+\.?\d*`),
		ratingRe:  regexp.MustCompile(`([\d.]+)\s*(?:out of|/)\s*5`),
		reviewsRe: regexp.MustCompile(`(\d+)\s*(?:reviews?|ratings?)`),
	}
}

// Platform returns the platform name
func (p *NoonParser) Platform() Platform {
	return PlatformNoon
}

// CanParse checks if this parser can handle the given URL
func (p *NoonParser) CanParse(rawURL string) bool {
	return strings.Contains(strings.ToLower(rawURL), "noon.com")
}

// GetSearchURL builds a search URL for Noon
func (p *NoonParser) GetSearchURL(query string) string {
	return fmt.Sprintf("%s/uae-en/search?q=%s", p.baseURL, url.QueryEscape(query))
}

// GetCategoryURL builds a category URL for Noon
func (p *NoonParser) GetCategoryURL(category string) string {
	return fmt.Sprintf("%s/uae-en/%s/", p.baseURL, category)
}

// Parse extracts products from Noon HTML content
// Note: This is a fallback for static HTML. Use ScrapeWithBrowser for JS-rendered pages
func (p *NoonParser) Parse(r io.Reader, pageURL string) (*ScrapedPage, error) {
	// Noon uses heavy JavaScript, so static HTML parsing won't work well
	// This method is here to satisfy the interface
	return &ScrapedPage{
		URL:        pageURL,
		Platform:   string(PlatformNoon),
		Products:   []Product{},
		TotalFound: 0,
		ScrapedAt:  time.Now(),
	}, nil
}

// ScrapeWithBrowser uses headless Chrome to scrape JavaScript-rendered pages
func (p *NoonParser) ScrapeWithBrowser(ctx context.Context, pageURL string, timeout time.Duration) (*ScrapedPage, error) {
	startTime := time.Now()
	fmt.Printf("Scraping (browser) %s ...\n", pageURL)

	// Suppress chromedp/cdproto error logs (version mismatch warnings)
	log.SetOutput(ioutil.Discard)
	defer log.SetOutput(log.Writer())

	// Create browser context
	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx,
		append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.Flag("headless", true),
			chromedp.Flag("disable-gpu", true),
			chromedp.Flag("no-sandbox", true),
			chromedp.Flag("disable-dev-shm-usage", true),
			chromedp.Flag("disable-logging", true),
			chromedp.Flag("silent", true),
			chromedp.UserAgent("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"),
		)...,
	)
	defer allocCancel()

	// Suppress chromedp logs
	browserCtx, browserCancel := chromedp.NewContext(allocCtx,
		chromedp.WithLogf(func(format string, args ...interface{}) {}),
		chromedp.WithErrorf(func(format string, args ...interface{}) {}),
	)
	defer browserCancel()

	// Set timeout
	timeoutCtx, timeoutCancel := context.WithTimeout(browserCtx, timeout)
	defer timeoutCancel()

	var htmlContent string
	var pageTitle string

	// Navigate and wait for page to load - use more relaxed waiting
	err := chromedp.Run(timeoutCtx,
		chromedp.Navigate(pageURL),
		// Wait for page to load (DOM content loaded)
		chromedp.WaitReady("body", chromedp.ByQuery),
		// Wait for content to render (increased to 8 seconds for slower connections)
		chromedp.Sleep(8*time.Second),
		// Get page title
		chromedp.Title(&pageTitle),
		// Get full HTML
		chromedp.OuterHTML("html", &htmlContent),
	)
	if err != nil {
		return nil, fmt.Errorf("browser navigation failed: %w", err)
	}

	// Parse the HTML content
	products := p.parseHTML(htmlContent, pageURL)

	return &ScrapedPage{
		URL:         pageURL,
		Platform:    string(PlatformNoon),
		PageTitle:   pageTitle,
		Products:    products,
		TotalFound:  len(products),
		ScrapedAt:   time.Now(),
		ElapsedTime: time.Since(startTime),
	}, nil
}

// NoonProductData represents Noon's JSON product structure
type NoonProductData struct {
	SKU         string      `json:"sku"`
	Name        string      `json:"name"`
	Brand       string      `json:"brand"`
	Price       interface{} `json:"price"`
	SalePrice   interface{} `json:"sale_price"`
	ImageURL    string      `json:"image_key"`
	Rating      float64     `json:"rating"`
	ReviewCount int         `json:"review_count"`
	InStock     bool        `json:"is_buyable"`
	URL         string      `json:"url"`
}

// ScrapeWithAPI tries to use Noon's internal API for faster scraping
func (p *NoonParser) ScrapeWithAPI(ctx context.Context, searchQuery string, limit int) (*ScrapedPage, error) {
	startTime := time.Now()

	// Create browser context for API request (Noon blocks non-browser requests)
	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx,
		append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.Flag("headless", true),
			chromedp.Flag("disable-gpu", true),
			chromedp.Flag("no-sandbox", true),
		)...,
	)
	defer allocCancel()

	browserCtx, browserCancel := chromedp.NewContext(allocCtx)
	defer browserCancel()

	timeoutCtx, timeoutCancel := context.WithTimeout(browserCtx, 30*time.Second)
	defer timeoutCancel()

	// First visit the main page to get cookies
	apiURL := fmt.Sprintf("https://www.noon.com/_svc/catalog/api/v3/u/uae-en/search?q=%s&limit=%d",
		url.QueryEscape(searchQuery), limit)

	var responseBody string

	err := chromedp.Run(timeoutCtx,
		// Visit main page first to establish session
		chromedp.Navigate("https://www.noon.com/uae-en/"),
		chromedp.Sleep(2*time.Second),
		// Then fetch API
		chromedp.Navigate(apiURL),
		chromedp.Sleep(1*time.Second),
		chromedp.InnerHTML("pre", &responseBody, chromedp.ByQuery),
	)
	if err != nil || responseBody == "" {
		// Fall back to browser scraping
		return p.ScrapeWithBrowser(ctx, p.GetSearchURL(searchQuery), 60*time.Second)
	}

	// Parse JSON response
	var apiResponse struct {
		Hits []NoonProductData `json:"hits"`
	}
	if err := json.Unmarshal([]byte(responseBody), &apiResponse); err != nil {
		return p.ScrapeWithBrowser(ctx, p.GetSearchURL(searchQuery), 60*time.Second)
	}

	products := make([]Product, 0, len(apiResponse.Hits))
	for _, hit := range apiResponse.Hits {
		price := p.parsePrice(hit.Price)
		origPrice := p.parsePrice(hit.SalePrice)
		if origPrice == 0 {
			origPrice = price
		}

		products = append(products, Product{
			Name:       hit.Name,
			Price:      price,
			Currency:   "AED",
			OrigPrice:  origPrice,
			ImageURL:   p.buildImageURL(hit.ImageURL),
			ProductURL: p.baseURL + hit.URL,
			Rating:     hit.Rating,
			Reviews:    hit.ReviewCount,
			Brand:      hit.Brand,
			InStock:    hit.InStock,
			SKU:        hit.SKU,
		})
	}

	return &ScrapedPage{
		URL:         p.GetSearchURL(searchQuery),
		Platform:    string(PlatformNoon),
		PageTitle:   fmt.Sprintf("Search: %s", searchQuery),
		Products:    products,
		TotalFound:  len(products),
		ScrapedAt:   time.Now(),
		ElapsedTime: time.Since(startTime),
	}, nil
}

// parseHTML extracts products from HTML content
func (p *NoonParser) parseHTML(html string, pageURL string) []Product {
	var products []Product

	// Look for product data in script tags or data attributes
	// Noon typically embeds JSON data in the page

	// Try to find __NEXT_DATA__ or similar JSON payload
	jsonRe := regexp.MustCompile(`<script[^>]*id="__NEXT_DATA__"[^>]*>([^<]+)</script>`)
	matches := jsonRe.FindStringSubmatch(html)
	if len(matches) > 1 {
		products = p.parseNextData(matches[1], pageURL)
		if len(products) > 0 {
			return products
		}
	}

	// Fallback: Parse HTML structure directly
	// Look for product cards with common Noon class patterns
	products = p.parseProductCards(html, pageURL)

	return products
}

// parseNextData extracts products from Next.js JSON data
func (p *NoonParser) parseNextData(jsonData string, pageURL string) []Product {
	var data map[string]interface{}
	if err := json.Unmarshal([]byte(jsonData), &data); err != nil {
		return nil
	}

	var products []Product
	// Navigate through the JSON structure to find products
	// This structure may vary, so we search recursively
	p.findProductsInJSON(data, &products, pageURL)

	return products
}

// findProductsInJSON recursively searches for product data in JSON
func (p *NoonParser) findProductsInJSON(data interface{}, products *[]Product, baseURL string) {
	switch v := data.(type) {
	case map[string]interface{}:
		// Check if this looks like a product
		if name, ok := v["name"].(string); ok {
			if price, hasPrice := v["price"]; hasPrice {
				product := Product{
					Name:     name,
					Price:    p.parsePrice(price),
					Currency: "AED",
					InStock:  true,
				}

				if brand, ok := v["brand"].(string); ok {
					product.Brand = brand
				}
				if sku, ok := v["sku"].(string); ok {
					product.SKU = sku
				}
				if img, ok := v["image_key"].(string); ok {
					product.ImageURL = p.buildImageURL(img)
				}
				if urlPath, ok := v["url"].(string); ok {
					product.ProductURL = p.baseURL + urlPath
				}
				if rating, ok := v["rating"].(float64); ok {
					product.Rating = rating
				}

				*products = append(*products, product)
			}
		}

		// Recurse into child objects
		for _, value := range v {
			p.findProductsInJSON(value, products, baseURL)
		}

	case []interface{}:
		for _, item := range v {
			p.findProductsInJSON(item, products, baseURL)
		}
	}
}

// parseProductCards parses HTML product cards directly
func (p *NoonParser) parseProductCards(html string, pageURL string) []Product {
	var products []Product

	// Noon uses data-qa="plp-product-box-name" for product names (with title attribute)
	// And data-qa="plp-product-box-price" for prices
	// Links are in format href="/uae-en/.../p/..."

	// Extract product names from title attribute
	nameRe := regexp.MustCompile(`data-qa="plp-product-box-name"\s+title="([^"]+)"`)
	names := nameRe.FindAllStringSubmatch(html, -1)

	// Extract product URLs
	urlRe := regexp.MustCompile(`href="(/uae-en/[^"]+/p/[^"]+)"`)
	urls := urlRe.FindAllStringSubmatch(html, -1)

	// Extract all price values (they appear as ">2,595<" pattern)
	priceRe := regexp.MustCompile(`>(\d{1,3}(?:,\d{3})*)<`)
	prices := priceRe.FindAllStringSubmatch(html, -1)

	// Extract actual product images (f.nooncdn.com/p/ pattern)
	imgRe := regexp.MustCompile(`(https://f\.nooncdn\.com/p/[^"'\s]+)`)
	images := imgRe.FindAllStringSubmatch(html, -1)

	// Deduplicate images and filter
	imageMap := make(map[string]bool)
	var uniqueImages []string
	for _, match := range images {
		imgURL := match[1]
		// Take first occurrence of each product's image (avoid duplicates)
		if !imageMap[imgURL] {
			imageMap[imgURL] = true
			uniqueImages = append(uniqueImages, imgURL)
		}
	}

	// Filter prices to reasonable laptop price range (skip small numbers like ratings)
	var validPrices []string
	for _, match := range prices {
		priceStr := strings.ReplaceAll(match[1], ",", "")
		price, _ := strconv.ParseFloat(priceStr, 64)
		// Filter for reasonable product prices (> 100 AED)
		if price > 100 {
			validPrices = append(validPrices, match[1])
		}
	}

	// Build products from matched data
	numProducts := len(names)
	if len(urls) < numProducts {
		numProducts = len(urls)
	}
	if len(validPrices) < numProducts {
		numProducts = len(validPrices)
	}

	for i := 0; i < numProducts; i++ {
		priceStr := strings.ReplaceAll(validPrices[i], ",", "")
		price, _ := strconv.ParseFloat(priceStr, 64)

		product := Product{
			Name:       strings.TrimSpace(names[i][1]),
			Price:      price,
			Currency:   "AED",
			ProductURL: p.baseURL + urls[i][1],
			InStock:    true,
		}

		// Try to match an image for this product (skip some images that are icons)
		if i < len(uniqueImages) {
			product.ImageURL = uniqueImages[i]
		}

		products = append(products, product)
	}

	return products
}

// parsePrice extracts a float price from various formats
func (p *NoonParser) parsePrice(v interface{}) float64 {
	switch price := v.(type) {
	case float64:
		return price
	case int:
		return float64(price)
	case string:
		return p.extractPrice(price)
	case map[string]interface{}:
		if val, ok := price["value"].(float64); ok {
			return val
		}
		if val, ok := price["amount"].(float64); ok {
			return val
		}
	}
	return 0
}

// extractPrice extracts price value from a string
func (p *NoonParser) extractPrice(s string) float64 {
	matches := p.priceRe.FindString(s)
	if matches == "" {
		return 0
	}
	// Remove commas
	matches = strings.ReplaceAll(matches, ",", "")
	price, _ := strconv.ParseFloat(matches, 64)
	return price
}

// buildImageURL constructs full image URL from Noon's image key
func (p *NoonParser) buildImageURL(imageKey string) string {
	if imageKey == "" {
		return ""
	}
	if strings.HasPrefix(imageKey, "http") {
		return imageKey
	}
	// Noon uses a CDN for images
	return fmt.Sprintf("https://f.nooncdn.com/p/%s.jpg", imageKey)
}
