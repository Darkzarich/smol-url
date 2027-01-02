package sqlite_test

import (
	"path/filepath"
	"testing"

	"smol-url/internal/storage"
	"smol-url/internal/storage/sqlite"

	"github.com/go-openapi/testify/v2/require"
)

func TestDeleteURL(t *testing.T) {
	s, err := sqlite.New(filepath.Join(t.TempDir(), "storage.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, s.Close())
	})

	_, err = s.SaveURL(t.Context(), "https://google.com", "test_alias")
	require.NoError(t, err)

	err = s.DeleteURL(t.Context(), "test_alias")
	require.NoError(t, err)

	_, err = s.GetURL(t.Context(), "test_alias")
	require.ErrorIs(t, err, storage.ErrURLNotFound)
}

func TestDeleteURLNotFound(t *testing.T) {
	s, err := sqlite.New(filepath.Join(t.TempDir(), "storage.db"))
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, s.Close())
	})

	err = s.DeleteURL(t.Context(), "missing_alias")
	require.ErrorIs(t, err, storage.ErrURLNotFound)
}
