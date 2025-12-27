package terrain

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

// SRTMProvider implements the ElevationProvider interface using local SRTM (.hgt) files.
// It supports both SRTM1 (1-arcsecond, ~30m resolution) and SRTM3 (3-arcsecond, ~90m resolution) formats.
//
// The provider is safe for concurrent use.
type SRTMProvider struct {
	dataDir string
}

// NewSRTMProvider initializes a new SRTMProvider pointing to a directory containing .hgt tiles.
// Tiles must be named using the standard NxxExxx.hgt convention.
func NewSRTMProvider(dataDir string) *SRTMProvider {
	return &SRTMProvider{dataDir: dataDir}
}

// GetElevation retrieves the elevation from the corresponding HGT tile on disk.
// It performs a direct file read with minimum allocation, ensuring high performance
// during bulk profile extraction.
func (s *SRTMProvider) GetElevation(lat, lon float64) (float64, error) {
	// SRTM filename format: NxxExxx.hgt (e.g., N45W123.hgt)
	latInt := int(math.Floor(lat))
	lonInt := int(math.Floor(lon))

	latChar := 'N'
	if latInt < 0 {
		latChar = 'S'
		latInt = -latInt
	}

	lonChar := 'E'
	if lonInt < 0 {
		lonChar = 'W'
		lonInt = -lonInt
	}

	filename := fmt.Sprintf("%c%02d%c%03d.hgt", latChar, latInt, lonChar, lonInt)
	path := filepath.Join(s.dataDir, filename)

	f, err := os.Open(path)
	if err != nil {
		return 0, fmt.Errorf("failed to open SRTM file %s: %w", filename, err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return 0, err
	}

	size := info.Size()
	var dimension int
	if size == 1201*1201*2 {
		dimension = 1201 // SRTM3 (90m)
	} else if size == 3601*3601*2 {
		dimension = 3601 // SRTM1 (30m)
	} else {
		return 0, fmt.Errorf("unsupported HGT file size: %d", size)
	}

	// Calculate offset in file
	// Rows go from North to South (0 at the top lat)
	// Cols go from West to East (0 at the left lon)
	row := int((float64(latInt+1) - lat) * float64(dimension-1))
	col := int((lon - float64(lonInt)) * float64(dimension-1))

	if row < 0 {
		row = 0
	} else if row >= dimension {
		row = dimension - 1
	}
	if col < 0 {
		col = 0
	} else if col >= dimension {
		col = dimension - 1
	}

	offset := int64((row*dimension + col) * 2)
	data := make([]byte, 2)
	_, err = f.ReadAt(data, offset)
	if err != nil {
		return 0, err
	}

	// HGT files are big-endian 16-bit signed integers
	val := int16(binary.BigEndian.Uint16(data))

	// SRTM uses -32768 for void data
	if val == -32768 {
		return 0, nil // Or handle as error/nan
	}

	return float64(val), nil
}
