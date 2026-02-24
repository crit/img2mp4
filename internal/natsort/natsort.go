package natsort

import (
	"strings"
	"unicode"
)

// Less returns true if a < b according to natural sort rules.
// - Case-insensitive for text.
// - Numeric runs compared by value.
// - More leading zeros sort first for equal numeric value.
func Less(a, b string) bool {
	aRunes := []rune(a)
	bRunes := []rune(b)

	i, j := 0, 0
	for i < len(aRunes) && j < len(bRunes) {
		aIsDigit := unicode.IsDigit(aRunes[i])
		bIsDigit := unicode.IsDigit(bRunes[j])

		if aIsDigit && bIsDigit {
			// Compare numeric runs
			aStart := i
			for i < len(aRunes) && unicode.IsDigit(aRunes[i]) {
				i++
			}
			aEnd := i

			bStart := j
			for j < len(bRunes) && unicode.IsDigit(bRunes[j]) {
				j++
			}
			bEnd := j

			aStr := string(aRunes[aStart:aEnd])
			bStr := string(bRunes[bStart:bEnd])

			// Compare magnitude (ignore leading zeros)
			aMagnitude := strings.TrimLeft(aStr, "0")
			bMagnitude := strings.TrimLeft(bStr, "0")

			if len(aMagnitude) != len(bMagnitude) {
				return len(aMagnitude) < len(bMagnitude)
			}
			if aMagnitude != bMagnitude {
				return aMagnitude < bMagnitude
			}

			// Numeric values are equal, compare leading zeros
			// "MORE leading zeros sort first"
			if len(aStr) != len(bStr) {
				return len(aStr) > len(bStr)
			}
		} else {
			// Compare non-digit runs (one rune at a time for simplicity in this loop)
			ar := unicode.ToLower(aRunes[i])
			br := unicode.ToLower(bRunes[j])

			if ar != br {
				return ar < br
			}
			i++
			j++
		}
	}

	return len(aRunes) < len(bRunes)
}
