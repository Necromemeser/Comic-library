package config_test

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"yadro.com/course/search/config"
)

func TestMustLoad_Success(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "config-*.yaml")
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, os.Remove(tmpFile.Name()))
	})

	configContent := `
log_level: INFO
words_address: "words:9000"
db_address: "db:5432"
search_address: "search:8080"
maxPhraseSize: 1234
index_ttl: 12h
nats_address: "nats://localhost:4222"
`

	_, err = tmpFile.Write([]byte(configContent))
	require.NoError(t, err)
	require.NoError(t, tmpFile.Close())

	cfg := config.MustLoad(tmpFile.Name())

	require.Equal(t, "INFO", cfg.LogLevel)
	require.Equal(t, "words:9000", cfg.WordsAddress)
	require.Equal(t, "db:5432", cfg.DBAddress)
	require.Equal(t, "search:8080", cfg.Address)
	require.Equal(t, 1234, cfg.MaxPhraseSize)
	require.Equal(t, 12*time.Hour, cfg.IndexTTL)
	require.Equal(t, "nats://localhost:4222", cfg.NATSAddress)
}
