package config_test

import (
	"testing"

	"ordering-system-goleng/internal/infrastructure/config"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setValidEnv define variáveis válidas só durante o teste.
func setValidEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DB_USER", "user")
	t.Setenv("DB_PASSWORD", "p@ss#1")
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_NAME", "ordering")
	t.Setenv("DB_SSLMODE", "disable")
}

func TestLoadDatabase(t *testing.T) {
	setValidEnv(t)

	database, err := config.LoadDatabase()

	require.NoError(t, err)
	assert.Equal(t, "postgres://user:p%40ss%231@localhost:5432/ordering?sslmode=disable", database.URL())
}

func TestLoadDatabaseWithInvalidValues(t *testing.T) {
	setValidEnv(t)
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PORT", "abc")

	_, err := config.LoadDatabase()

	require.Error(t, err)
	assert.ErrorContains(t, err, "DB_USER")
	assert.ErrorContains(t, err, "DB_PORT")
}