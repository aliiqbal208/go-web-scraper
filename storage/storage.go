package storage

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/go-web-scraper/scraper"
)

// Storage handles saving scraped product data
type Storage struct {
	outputDir string
}

// New creates a new Storage instance
func New(outputDir string) *Storage {
	return &Storage{outputDir: outputDir}
}

// EnsureDir creates the output directory if it doesn't exist
func (s *Storage) EnsureDir() error {
	return os.MkdirAll(s.outputDir, 0755)
}

// SaveJSON saves data to a JSON file
func (s *Storage) SaveJSON(filename string, data interface{}) error {
	if err := s.EnsureDir(); err != nil {
		return err
	}

	path := filepath.Join(s.outputDir, filename)
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(data); err != nil {
		return fmt.Errorf("encoding JSON: %w", err)
	}

	return nil
}

// ProductRow represents a flattened product for CSV export
type ProductRow struct {
	Platform   string
	SourceURL  string
	Name       string
	Price      string
	Currency   string
	OrigPrice  string
	Discount   string
	Brand      string
	Rating     string
	Reviews    string
	ImageURL   string
	ProductURL string
	InStock    string
	SKU        string
	Category   string
	ScrapedAt  string
}

// SaveProductsCSV saves products to a CSV file
func (s *Storage) SaveProductsCSV(filename string, pages []*scraper.ScrapedPage) error {
	if err := s.EnsureDir(); err != nil {
		return err
	}

	path := filepath.Join(s.outputDir, filename)
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("creating file: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"Platform", "SourceURL", "Name", "Price", "Currency", "OriginalPrice",
		"Discount", "Brand", "Rating", "Reviews", "ImageURL", "ProductURL",
		"InStock", "SKU", "Category", "ScrapedAt",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("writing header: %w", err)
	}

	// Write rows
	for _, page := range pages {
		for _, p := range page.Products {
			inStock := "Yes"
			if !p.InStock {
				inStock = "No"
			}

			record := []string{
				page.Platform,
				page.URL,
				p.Name,
				formatPrice(p.Price),
				p.Currency,
				formatPrice(p.OrigPrice),
				p.Discount,
				p.Brand,
				formatRating(p.Rating),
				strconv.Itoa(p.Reviews),
				p.ImageURL,
				p.ProductURL,
				inStock,
				p.SKU,
				p.Category,
				page.ScrapedAt.Format(time.RFC3339),
			}
			if err := writer.Write(record); err != nil {
				return fmt.Errorf("writing row: %w", err)
			}
		}
	}

	return nil
}

// SaveProducts saves all products to both JSON and CSV
func (s *Storage) SaveProducts(pages []*scraper.ScrapedPage, format string) ([]string, error) {
	timestamp := time.Now().Format("20060102_150405")
	var savedFiles []string

	if format == "json" || format == "both" {
		filename := fmt.Sprintf("products_%s.json", timestamp)
		if err := s.SaveJSON(filename, pages); err != nil {
			return savedFiles, fmt.Errorf("saving JSON: %w", err)
		}
		savedFiles = append(savedFiles, filepath.Join(s.outputDir, filename))
	}

	if format == "csv" || format == "both" {
		filename := fmt.Sprintf("products_%s.csv", timestamp)
		if err := s.SaveProductsCSV(filename, pages); err != nil {
			return savedFiles, fmt.Errorf("saving CSV: %w", err)
		}
		savedFiles = append(savedFiles, filepath.Join(s.outputDir, filename))
	}

	return savedFiles, nil
}

func formatPrice(price float64) string {
	if price == 0 {
		return ""
	}
	return fmt.Sprintf("%.2f", price)
}

func formatRating(rating float64) string {
	if rating == 0 {
		return ""
	}
	return fmt.Sprintf("%.1f", rating)
}
