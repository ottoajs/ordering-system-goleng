package database_test

import (
	"context"
	"os"
	"testing"

	"ordering-system-goleng/internal/infrastructure/config"
	"ordering-system-goleng/internal/infrastructure/database"

	"github.com/stretchr/testify/require"
)

// TestOpen é um teste de integração: usa um banco de verdade.
func TestOpen(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("integration test: use ./scripts/test.sh")
	}

	settings, err := config.LoadDatabase()
	require.NoError(t, err)

	pool, err := database.Open(context.Background(), settings.URL())
	require.NoError(t, err)
	pool.Close()
}