package config_test

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"yadro.com/course/update/config"
)

func TestMustLoad_Success(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "config-*.yaml")
	require.NoError(t, err)

	t.Cleanup(func() {
		require.NoError(t, os.Remove(tmpFile.Name()))
	})

	configContent := `
log_level: INFO
update_address: "localhost:8080"

xkcd:
  url: "xkcd.com"
  concurrency: 3
  timeout: 10s
  check_period: 1h

db_address: "db:5432"
words_address: "words:9000"
maxPhraseSize: 1234
nats_address: "nats://localhost:4222"
`

	_, err = tmpFile.Write([]byte(configContent))
	require.NoError(t, err)
	require.NoError(t, tmpFile.Close())

	cfg := config.MustLoad(tmpFile.Name())

	require.Equal(t, "INFO", cfg.LogLevel)
	require.Equal(t, "localhost:8080", cfg.Address)

	require.Equal(t, "xkcd.com", cfg.XKCD.URL)
	require.Equal(t, 3, cfg.XKCD.Concurrency)
	require.Equal(t, 10*time.Second, cfg.XKCD.Timeout)
	require.Equal(t, 1*time.Hour, cfg.XKCD.CheckPeriod)

	require.Equal(t, "db:5432", cfg.DBAddress)
	require.Equal(t, "words:9000", cfg.WordsAddress)
	require.Equal(t, 1234, cfg.MaxPhraseSize)
	require.Equal(t, "nats://localhost:4222", cfg.NATSAddress)
}
