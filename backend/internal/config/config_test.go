package config

import (
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMustLoad(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	path := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte("env: local\nhttp_server:\n  address: localhost:8081\n"), 0600))
	t.Setenv("CONFIG_PATH", path)
	t.Setenv("DB_USER", "app")
	t.Setenv("DB_PASSWORD", "@secret:/")
	t.Setenv("DB_NAME", "test")
	t.Setenv("DB_ADDRESS", "localhost:5555")
	t.Setenv("HTTP_ADDRESS", "localhost:8082")
	cfg := MustLoad()
	require.Equal(t, "localhost:8082", cfg.HTTPServer.Address)
	dsn, err := url.Parse(cfg.DBConnString())
	require.NoError(t, err)
	require.Equal(t, "localhost:5555", dsn.Host)
	require.Equal(t, "/test", dsn.Path)
	require.Equal(t, "app", dsn.User.Username())
	pw, ok := dsn.User.Password()
	require.True(t, ok)
	require.Equal(t, "@secret:/", pw)
}
