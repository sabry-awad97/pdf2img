package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const Version = "1.0.0"

// Config holds the application configuration
type Config struct {
	InputFile   string
	OutputDir   string
	ImageFormat string
	DPI         int
	Quality     int
}

// Color codes for terminal output
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorBlue   = "\033[34m"
	ColorPurple = "\033[35m"
	ColorCyan   = "\033[36m"
	ColorWhite  = "\033[37m"
)

func main() {
	config := parseFlags()

	if err := convertPDFToImages(config); err != nil {
		fmt.Fprintf(os.Stderr, "%sError: %v%s\n", ColorRed, err, ColorReset)
		os.Exit(1)
	}
}

// parseFlags parses command line flags and returns configuration
func parseFlags() *Config {
	config := &Config{}

	flag.StringVar(&config.InputFile, "input", "", "Input PDF file")
	flag.StringVar(&config.OutputDir, "output", "./", "Output directory")
	flag.StringVar(&config.ImageFormat, "format", "jpeg", "Output image format (jpeg, png, tiff)")
	flag.IntVar(&config.DPI, "dpi", 150, "DPI for image rendering")
	flag.IntVar(&config.Quality, "quality", 90, "JPEG quality (1-100, only for JPEG format)")

	// Handle positional argument for input file
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[len(os.Args)-1], "-") {
		config.InputFile = os.Args[len(os.Args)-1]
	}

	var showVersion bool
	flag.BoolVar(&showVersion, "version", false, "Show version information")

	flag.Parse()

	// Handle version flag
	if showVersion {
		fmt.Printf("pdf2img version %s\n", Version)
		fmt.Printf("Built with Go %s\n", "1.25.0")
		fmt.Printf("PDF library: go-fitz\n")
		os.Exit(0)
	}

	// Set custom usage function
	flag.Usage = func() {
		fmt.Printf("%spdf2img%s - Convert PDF pages to images using Poppler\n\n", ColorCyan, ColorReset)
		fmt.Printf("Usage: %s [options] [input.pdf]\n\n", os.Args[0])
		fmt.Printf("Options:\n")
		flag.PrintDefaults()
		fmt.Printf("\nExamples:\n")
		fmt.Printf("  %s -input document.pdf -output ./images/ -format png\n", os.Args[0])
		fmt.Printf("  %s document.pdf\n", os.Args[0])
		fmt.Printf("  %s -dpi 300 -quality 95 report.pdf\n", os.Args[0])
		fmt.Printf("\nRequires: Poppler utilities (pdftoppm) to be installed\n")
	}

	// Validate input file
	if config.InputFile == "" {
		fmt.Fprintf(os.Stderr, "%sError: Input file is required%s\n", ColorRed, ColorReset)
		flag.Usage()
		os.Exit(1)
	}

	// Check if input file exists
	if _, err := os.Stat(config.InputFile); os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "%sError: Input file '%s' does not exist%s\n", ColorRed, config.InputFile, ColorReset)
		os.Exit(1)
	}

	// Create output directory if it doesn't exist
	if err := os.MkdirAll(config.OutputDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "%sError: Failed to create output directory '%s': %v%s\n", ColorRed, config.OutputDir, err, ColorReset)
		os.Exit(1)
	}

	return config
}

// checkPopplerInstalled verifies that pdftoppm is available
func checkPopplerInstalled() error {
	_, err := exec.LookPath("pdftoppm")
	if err != nil {
		return fmt.Errorf("pdftoppm not found. Please install Poppler utilities:\n" +
			"  Windows: Download from https://github.com/oschwartz10612/poppler-windows\n" +
			"  macOS: brew install poppler\n" +
			"  Linux: sudo apt-get install poppler-utils")
	}
	return nil
}

// convertPDFToImages converts PDF pages to images using Poppler's pdftoppm
func convertPDFToImages(config *Config) error {
	fmt.Printf("%sChecking Poppler installation...%s\n", ColorBlue, ColorReset)
	
	if err := checkPopplerInstalled(); err != nil {
		return err
	}

	fmt.Printf("%sOpening PDF: %s%s\n", ColorBlue, config.InputFile, ColorReset)

	// Validate image format
	config.ImageFormat = strings.ToLower(config.ImageFormat)
	validFormats := []string{"jpeg", "png", "tiff"}
	isValidFormat := false
	for _, format := range validFormats {
		if config.ImageFormat == format {
			isValidFormat = true
			break
		}
	}
	if !isValidFormat {
		return fmt.Errorf("unsupported image format '%s'. Supported formats: %s", 
			config.ImageFormat, strings.Join(validFormats, ", "))
	}

	// Get base filename without extension for output naming
	baseFilename := filepath.Base(config.InputFile)
	ext := filepath.Ext(baseFilename)
	if ext != "" {
		baseFilename = baseFilename[:len(baseFilename)-len(ext)]
	}

	fmt.Printf("%sConverting pages to %s images (DPI: %d)...%s\n", 
		ColorYellow, strings.ToUpper(config.ImageFormat), config.DPI, ColorReset)

	// Build pdftoppm command
	args := []string{
		"-" + config.ImageFormat,  // Output format
		"-r", strconv.Itoa(config.DPI),  // DPI
	}

	// Add quality for JPEG
	if config.ImageFormat == "jpeg" && config.Quality > 0 && config.Quality <= 100 {
		args = append(args, "-jpegopt", "quality="+strconv.Itoa(config.Quality))
	}

	// Add input file and output prefix
	outputPrefix := filepath.Join(config.OutputDir, baseFilename)
	args = append(args, config.InputFile, outputPrefix)

	// Execute pdftoppm command
	cmd := exec.Command("pdftoppm", args...)
	output, err := cmd.CombinedOutput()
	
	if err != nil {
		return fmt.Errorf("pdftoppm failed: %w\nOutput: %s", err, string(output))
	}

	fmt.Printf("\n%sSuccessfully converted PDF pages to images in '%s'%s\n",
		ColorGreen, config.OutputDir, ColorReset)

	return nil
}
