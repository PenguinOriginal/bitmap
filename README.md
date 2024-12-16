## Table of Contents
- [Usage](#usage)
- [Commands](#commands)
- [Flags](#flags)
- [Options](#options)
  - [Mirror Options](#mirror-options)
  - [Filter Options](#filter-options)
  - [Rotate Options](#rotate-options)
  - [Crop Options](#crop-options)
- [Header Command](#header-command)
- [License](#license)

## Usage
```bash
bitmap <command> [arguments]
```

## Commands
- **header**: Prints bitmap file header information.
- **apply**: Applies processing to the image and saves it to the file.

## Flags
- `-h`, `--help`: Prints program usage information.

## Options

### Mirror 
- `--mirror`: Mirrors a bitmap image either horizontally or vertically.
  - `--mirror=horizontal`: Mirrors the image horizontally.
  - `--mirror=vertical`: Mirrors the image vertically.

###  Filters
- `--filter`: Applies various filters to the image.
  - `--filter=blue`: Retains only the blue channel.
  - `--filter=red`: Retains only the red channel.
  - `--filter=green`: Retains only the green channel.
  - `--filter=grayscale`: Converts the image to grayscale.
  - `--filter=negative`: Applies a negative filter.
  - `--filter=pixelate`: Applies a pixelation effect (default block size: 20 pixels).
  - `--filter=blur`: Applies a blur effect.

### Rotate
- `--rotate`: Rotates a bitmap image by a specified angle.
  - `--rotate=90`: Rotates the image 90 degrees clockwise.
  - `--rotate=180`: Rotates the image 180 degrees.
  - `--rotate=270`: Rotates the image 270 degrees clockwise.
  - `--rotate=left`: Rotates the image counterclockwise.
  - `--rotate=-90`: Rotates the image 90 degrees counterclockwise.
  - `--rotate=-180`: Rotates the image 180 degrees.
  - `--rotate=-270`: Rotates the image 270 degrees counterclockwise.
  - `--rotate=right`: Rotates the image clockwise.

### Crop Options
- `--crop`: Trims a bitmap image according to specified parameters.
  - Accepts values in the format: `OffsetX-OffsetY-Width-Height`
  - Example: `--crop=10-20-100-200` will crop starting from (10, 20) with width 100 and height 200.

## Header Command
### Usage
```bash
bitmap header <source_file>
```
