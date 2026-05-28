package config_test

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"yadro.com/course/api/config"
)

func TestMustLoad_Success(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "config-*.yaml")
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, os.Remove(tmpFile.Name()))
	})

	content := `
log_level: INFO

api_server:
  address: "localhost:8080"
  timeout: 10s

words_address: "words:9000"
update_address: "update:9001"
search_address: "search:9002"

search_concurrency: 20
search_rate: 50
token_ttl: 2h
`

	_, err = tmpFile.Write([]byte(content))
	require.NoError(t, err)
	require.NoError(t, tmpFile.Close())

	cfg := config.MustLoad(tmpFile.Name())

	require.Equal(t, "INFO", cfg.LogLevel)

	require.Equal(t, "localhost:8080", cfg.HTTPConfig.Address)
	require.Equal(t, 10*time.Second, cfg.HTTPConfig.Timeout)

	require.Equal(t, "words:9000", cfg.WordsAddress)
	require.Equal(t, "update:9001", cfg.UpdateAddress)
	require.Equal(t, "search:9002", cfg.SearchAddress)

	require.Equal(t, 20, cfg.SearchConcurrency)
	require.Equal(t, 50, cfg.SearchRate)
	require.Equal(t, 2*time.Hour, cfg.TokenTTL)
}
