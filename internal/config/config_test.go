package config_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"smol-url/internal/config"

	"github.com/go-openapi/testify/v2/require"
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

	return path
}

func unsetEnv(t *testing.T, key string) {
	t.Helper()

	value, ok := os.LookupEnv(key)
	require.NoError(t, os.Unsetenv(key))

	t.Cleanup(func() {
		if ok {
			_ = os.Setenv(key, value)
			return
		}
		_ = os.Unsetenv(key)
	})
}

func TestLoad(t *testing.T) {
	t.Run("Loads HTTP server credentials from YAML", func(t *testing.T) {
		unsetEnv(t, "HTTP_SERVER_PASSWORD")

		path := writeConfig(t, `
env: 'local'
storage_path: './storage/storage.db'
http_server:
  address: 'localhost:8080'
  timeout: 4s
  idle_timeout: 30s
  user: 'admin'
  password: 'secret'
`)

		cfg, err := config.Load(path)
		require.NoError(t, err)

		require.Equal(t, config.EnvLocal, cfg.Env)
		require.Equal(t, "admin", cfg.User)
		require.Equal(t, "secret", cfg.Password)
		require.Equal(t, "localhost:8080", cfg.Address)
		require.Equal(t, 4*time.Second, cfg.ReadWriteTimeout)
		require.Equal(t, 30*time.Second, cfg.IdleTimeout)
	})

	t.Run("Overrides password from environment", func(t *testing.T) {
		t.Setenv("HTTP_SERVER_PASSWORD", "from-env")

		path := writeConfig(t, `
storage_path: './storage/storage.db'
http_server:
  user: 'admin'
  password: 'from-yaml'
`)

		cfg, err := config.Load(path)
		require.NoError(t, err)

		require.Equal(t, config.EnvDev, cfg.Env)
		require.Equal(t, "from-env", cfg.Password)
	})

	t.Run("Rejects missing required fields", func(t *testing.T) {
		unsetEnv(t, "HTTP_SERVER_PASSWORD")

		cases := []struct {
			name string
			yaml string
		}{
			{
				name: "Missing user",
				yaml: `
storage_path: './storage/storage.db'
http_server:
  password: 'secret'
`,
			},
			{
				name: "Missing password",
				yaml: `
storage_path: './storage/storage.db'
http_server:
  user: 'admin'
`,
			},
			{
				name: "Missing storage path",
				yaml: `
http_server:
  user: 'admin'
  password: 'secret'
`,
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				path := writeConfig(t, tc.yaml)

				_, err := config.Load(path)
				require.Error(t, err)
			})
		}
	})

	t.Run("Rejects unknown environment", func(t *testing.T) {
		path := writeConfig(t, `
env: 'staging'
storage_path: './storage/storage.db'
http_server:
  user: 'admin'
  password: 'secret'
`)

		_, err := config.Load(path)
		require.ErrorContains(t, err, `unknown environment "staging"`)
	})

	t.Run("Rejects empty config path", func(t *testing.T) {
		_, err := config.Load("")
		require.ErrorContains(t, err, "configuration path is required")
	})

	t.Run("Rejects missing config file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "missing.yaml")
		_, err := config.Load(path)
		require.ErrorIs(t, err, os.ErrNotExist)
		require.ErrorContains(t, err, path)
	})
}
