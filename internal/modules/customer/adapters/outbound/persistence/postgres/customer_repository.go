// Package postgres guarda e consulta clientes no banco Postgres.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"ordering-system-goleng/internal/modules/customer/application/ports/outbound"
	"ordering-system-goleng/internal/modules/customer/domain"
	"ordering-system-goleng/internal/modules/customer/domain/entities"
	"ordering-system-goleng/internal/modules/customer/domain/valueobjects"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// uniqueViolationCode é o código do Postgres para "valor repetido".
	uniqueViolationCode = "23505"
	// emailUniqueConstraint é o nome do índice criado na migração.
	emailUniqueConstraint = "customers_email_unique"
)

// Garante, na compilação, que o repositório cumpre a porta.
var _ outbound.CustomerRepository = (*CustomerRepository)(nil)

// CustomerRepository implementa a porta usando o Postgres.
type CustomerRepository struct {
	// pool é o conjunto de conexões com o banco.
	pool *pgxpool.Pool
}

// NewCustomerRepository cria o repositório com o pool recebido.
func NewCustomerRepository(pool *pgxpool.Pool) *CustomerRepository {
	return &CustomerRepository{pool: pool}
}

// Save grava um cliente novo.
// Se o e-mail já existir, retorna domain.ErrEmailAlreadyExists.
func (r *CustomerRepository) Save(ctx context.Context, customer *entities.Customer) error {
	// $1, $2... são parâmetros: o banco nunca confunde dados com SQL.
	const query = `
		INSERT INTO customers (id, name, email, phone, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.pool.Exec(ctx, query,
		customer.ID(),
		customer.Name().String(),
		customer.Email().String(),
		customer.Phone().String(),
		string(customer.Status()),
		customer.CreatedAt(),
		customer.UpdatedAt(),
	)
	if err != nil {
		// Dois cadastros simultâneos podem passar pela conferência prévia;
		// aqui o índice único do banco é a proteção final.
		if isEmailDuplicated(err) {
			return domain.ErrEmailAlreadyExists
		}
		return fmt.Errorf("insert customer: %w", err)
	}

	return nil
}

// ExistsByEmail informa se já existe um cliente com o e-mail,
// ignorando maiúsculas e minúsculas.
func (r *CustomerRepository) ExistsByEmail(
	ctx context.Context,
	email valueobjects.Email,
) (bool, error) {
	const query = `SELECT EXISTS (SELECT 1 FROM customers WHERE LOWER(email) = LOWER($1))`

	var exists bool
	if err := r.pool.QueryRow(ctx, query, email.String()).Scan(&exists); err != nil {
		return false, fmt.Errorf("check customer email: %w", err)
	}

	return exists, nil
}

// isEmailDuplicated informa se o erro veio do índice único do e-mail.
func isEmailDuplicated(err error) bool {
	var pgErr *pgconn.PgError

	// errors.As procura um erro do Postgres dentro da cadeia de erros.
	return errors.As(err, &pgErr) &&
		pgErr.Code == uniqueViolationCode &&
		pgErr.ConstraintName == emailUniqueConstraint
}