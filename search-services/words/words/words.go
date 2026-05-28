package words

import (
	"context"
	"strings"
	"unicode"

	"github.com/kljensen/snowball"
	"github.com/kljensen/snowball/english"
)

func NormalizedPhrase(ctx context.Context, phrase string) ([]string, error) {
	words := strings.FieldsFunc(phrase, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})

	var normalized []string
	seen := make(map[string]struct{})

	for _, word := range words {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}
		lower := strings.ToLower(word)
		if english.IsStopWord(lower) {
			continue
		}
		stemmed, err := snowball.Stem(lower, "english", true)
		if err != nil {
			return nil, err
		}
		if _, exists := seen[stemmed]; exists {
			continue
		}
		seen[stemmed] = struct{}{}
		normalized = append(normalized, stemmed)
	}
	return normalized, nil
}
