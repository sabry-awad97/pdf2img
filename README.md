# pdf2img

A fast and simple command-line tool to convert PDF pages to images using Poppler utilities.

## Features

- 🚀 **Fast conversion** using Poppler's `pdftoppm` utility
- 📸 **Multiple formats** - JPEG, PNG, TIFF support
- 🎯 **Configurable DPI** - Adjustable image resolution
- 🎨 **Quality control** - JPEG quality settings
- 🌈 **Colorized output** - User-friendly terminal interface
- 📁 **Flexible input** - Flag-based or positional arguments
- ✅ **Pure Go** - No CGO dependencies

## Installation

### Prerequisites

This tool requires Poppler utilities to be installed on your system:

#### Windows

Download and install Poppler from: https://github.com/oschwartz10612/poppler-windows

#### macOS

```bash
brew install poppler
```

#### Linux (Ubuntu/Debian)

```bash
sudo apt-get install poppler-utils
```

#### Linux (CentOS/RHEL/Fedora)

```bash
sudo yum install poppler-utils
# or
sudo dnf install poppler-utils
```

### Build from Source

```bash
git clone <repository-url>
cd pdf2img
go build -o pdf2img.exe .
```

## Usage

### Basic Usage

```bash
# Convert PDF to JPEG images (default settings)
./pdf2img.exe document.pdf

# Using input flag
./pdf2img.exe -input document.pdf
```

### Advanced Options

```bash
# Specify output directory and format
./pdf2img.exe -input report.pdf -output ./images/ -format png

# High-quality conversion with custom DPI
./pdf2img.exe -dpi 300 -quality 95 -format jpeg document.pdf

# Convert to TIFF format
./pdf2img.exe -format tiff -dpi 200 document.pdf
```

### Command Line Options

| Flag       | Default | Description                     |
| ---------- | ------- | ------------------------------- |
| `-input`   | -       | Input PDF file path             |
| `-output`  | `./`    | Output directory for images     |
| `-format`  | `jpeg`  | Output format (jpeg, png, tiff) |
| `-dpi`     | `150`   | Image resolution in DPI         |
| `-quality` | `90`    | JPEG quality (1-100, JPEG only) |
| `-version` | -       | Show version information        |
| `-h`       | -       | Show help message               |

### Examples

```bash
# Basic conversion
./pdf2img.exe presentation.pdf

# High-resolution PNG conversion
./pdf2img.exe -input manual.pdf -output ./png_images/ -format png -dpi 300

# Maximum quality JPEG conversion
./pdf2img.exe -dpi 300 -quality 100 report.pdf

# TIFF conversion for archival
./pdf2img.exe -format tiff -dpi 600 archive.pdf
```

## Output

The tool generates images with the following naming pattern:

```
{filename}_page_{number}.{extension}
```

Example output files:

- `document_page_001.jpg`
- `document_page_002.jpg`
- `document_page_003.jpg`

## Error Handling

The tool provides clear error messages for common issues:

- **Missing Poppler**: Instructions for installing Poppler utilities
- **File not found**: Clear indication when input PDF doesn't exist
- **Permission errors**: Helpful messages for directory access issues
- **Invalid formats**: List of supported image formats

## Technical Details

- **Language**: Go 1.25+
- **Dependencies**: None (pure Go, uses external Poppler tools)
- **Platforms**: Windows, macOS, Linux
- **Architecture**: Cross-platform compatible

## Performance

- Conversion speed depends on PDF complexity and chosen DPI
- Memory usage is minimal as processing is handled by Poppler
- Supports large PDF files efficiently

## Troubleshooting

### "pdftoppm not found" Error

This means Poppler utilities are not installed or not in your PATH. Follow the installation instructions above for your operating system.

### Permission Denied Errors

Ensure you have:

- Read permissions for the input PDF file
- Write permissions for the output directory

### Low Image Quality

Try increasing the DPI setting:

```bash
./pdf2img.exe -dpi 300 document.pdf
```

For JPEG output, also increase quality:

```bash
./pdf2img.exe -dpi 300 -quality 95 document.pdf
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Version History

- **v1.0.0** - Initial release with Poppler integration
  - Multiple image format support
  - Configurable DPI and quality settings
  - Cross-platform compatibility
