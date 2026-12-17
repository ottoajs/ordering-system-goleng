// Package config lê as configurações da aplicação.
package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Database guarda os dados de acesso ao banco.
type Database struct {
	User     string
	Password string
	Host     string
	Port     string
	Name     string
	SSLMode  string
}

// URL monta o endereço de conexão do Postgres.
// O pacote url trata caracteres especiais da senha, como "@" e "#".
func (d Database) URL() string {
	address := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(d.User, d.Password),
		Host:     net.JoinHostPort(d.Host, d.Port),
		Path:     d.Name,
		RawQuery: url.Values{"sslmode": {d.SSLMode}}.Encode(),
	}
	return address.String()
}

// LoadDatabase lê e valida as variáveis do banco.
func LoadDatabase() (Database, error) {
	var problems []error

	// required lê uma variável e anota o problema se ela estiver vazia.
	required := func(key string) string {
		value := os.Getenv(key)
		if strings.TrimSpace(value) == "" {
			problems = append(problems, fmt.Errorf("%s is required", key))
		}
		return value
	}

	database := Database{
		User:     required("DB_USER"),
		Password: required("DB_PASSWORD"),
		Host:     required("DB_HOST"),
		Port:     required("DB_PORT"),
		Name:     required("DB_NAME"),
		SSLMode:  required("DB_SSLMODE"),
	}

	// A porta precisa ser um número válido.
	if database.Port != "" {
		port, err := strconv.Atoi(database.Port)
		if err != nil || port < 1 || port > 65535 {
			problems = append(problems, errors.New("DB_PORT must be between 1 and 65535"))
		}
	}

	// errors.Join junta os problemas; sem problemas, o resultado é nil.
	if err := errors.Join(problems...); err != nil {
		return Database{}, fmt.Errorf("load database config: %w", err)
	}

	return database, nil
}