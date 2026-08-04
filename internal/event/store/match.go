package store

import (
	"strings"
	"unicode"
)

func titleKey(title string) string {
	var builder strings.Builder
	builder.Grow(len(title))

	previousWasSpace := true // leading spaces are dropped
	for _, symbol := range strings.ToLower(title) {
		switch {
		case unicode.IsLetter(symbol) || unicode.IsDigit(symbol):
			builder.WriteRune(symbol)
			previousWasSpace = false
		case !previousWasSpace:
			builder.WriteByte(' ')
			previousWasSpace = true
		}
	}

	return strings.TrimSpace(builder.String())
}

const minimumAffixLength = 12

func titlesDescribeSameEvent(left, right string) bool {
	leftKey, rightKey := titleKey(left), titleKey(right)
	if leftKey == "" || rightKey == "" {
		return false
	}
	if leftKey == rightKey {
		return true
	}

	shorter, longer := leftKey, rightKey
	if len(shorter) > len(longer) {
		shorter, longer = longer, shorter
	}
	if len(shorter) < minimumAffixLength {
		return false
	}

	switch {
	case strings.HasPrefix(longer, shorter):
		return longer[len(shorter)] == ' '
	case strings.HasSuffix(longer, shorter):
		return longer[len(longer)-len(shorter)-1] == ' '
	}
	return false
}

const separateVenuesMetres = 250
