package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"smol-url/internal/config"

	"github.com/go-openapi/testify/v2/require"
	"github.com/ilyakaznacheev/cleanenv"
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

func TestReadConfig(t *testing.T) {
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

		var cfg config.Config
		require.NoError(t, cleanenv.ReadConfig(path, &cfg))

		require.Equal(t, "admin", cfg.User)
		require.Equal(t, "secret", cfg.Password)
		require.Equal(t, "localhost:8080", cfg.Address)
	})

	t.Run("Overrides password from environment", func(t *testing.T) {
		t.Setenv("HTTP_SERVER_PASSWORD", "from-env")

		path := writeConfig(t, `
storage_path: './storage/storage.db'
http_server:
  user: 'admin'
  password: 'from-yaml'
`)

		var cfg config.Config
		require.NoError(t, cleanenv.ReadConfig(path, &cfg))

		require.Equal(t, "from-env", cfg.Password)
	})

	t.Run("Rejects missing credentials", func(t *testing.T) {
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
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				path := writeConfig(t, tc.yaml)

				var cfg config.Config
				require.Error(t, cleanenv.ReadConfig(path, &cfg))
			})
		}
	})
}
