package files

import (
	"encoding/binary"
	"net/http"
)

const typeAVIF = "image/avif"

// IsPicture reports whether the service accepts this type and shows it on a page.
// SVG is not in the list: it can hold a script.
func IsPicture(contentType string) bool {
	switch contentType {
	case "image/jpeg", "image/png", "image/webp", "image/gif", typeAVIF:
		return true
	default:
		return false
	}
}

func detectType(data []byte) string {
	if isAVIF(data) {
		return typeAVIF
	}

	return http.DetectContentType(data)
}

// isAVIF reads the first box of the file: size (4 bytes), "ftyp", the main brand (4), version (4), other brands (4 each).
func isAVIF(data []byte) bool {
	const brandsStart = 8

	if len(data) < brandsStart || string(data[4:brandsStart]) != "ftyp" {
		return false
	}

	end := min(int(binary.BigEndian.Uint32(data)), len(data))

	for start := brandsStart; start+4 <= end; start += 4 {
		if brand := string(data[start : start+4]); brand == "avif" || brand == "avis" {
			return true
		}
	}

	return false
}
