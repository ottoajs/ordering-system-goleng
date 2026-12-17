// Package database abre a conexão com o banco.
package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// maxConnections limita as conexões abertas ao mesmo tempo.
	maxConnections = 10
	// connectTimeout é o tempo máximo para o banco responder.
	connectTimeout = 5 * time.Second
)

// Open cria o pool e confirma que o banco está respondendo.
// Quem chamar deve executar pool.Close() ao terminar.
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	config.MaxConns = maxConnections

	// Cancela a tentativa se passar do tempo limite.
	ctx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}

	// Ping testa a conexão de verdade.
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return pool, nil
}