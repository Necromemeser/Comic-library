package words

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizedPhrase_Basic(t *testing.T) {
	res, err := NormalizedPhrase(context.Background(),
		"Running runs runner")

	require.NoError(t, err)

	require.ElementsMatch(t, []string{"run", "runner"}, res)
}

func TestNormalizedPhrase_StopWords(t *testing.T) {
	res, err := NormalizedPhrase(context.Background(),
		"the cat and the dog")

	require.NoError(t, err)

	require.NotContains(t, res, "the")
	require.NotContains(t, res, "and")
}

func TestNormalizedPhrase_SplitBySymbols(t *testing.T) {
	res, err := NormalizedPhrase(context.Background(),
		"hello,world!go-lang")

	require.NoError(t, err)

	require.Contains(t, res, "hello")
	require.Contains(t, res, "world")
	require.Contains(t, res, "go")
	require.Contains(t, res, "lang")
}

func TestNormalizedPhrase_Deduplication(t *testing.T) {
	res, err := NormalizedPhrase(context.Background(),
		"run running runs run")

	require.NoError(t, err)

	require.Len(t, res, 1)
}

func TestNormalizedPhrase_ContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	cancel()

	_, err := NormalizedPhrase(ctx, "hello world")

	require.Error(t, err)
	require.Equal(t, context.Canceled, err)
}
