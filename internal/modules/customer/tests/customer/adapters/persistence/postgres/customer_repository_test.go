package postgres_test

import (
	"context"
	"os"
	"testing"

	"ordering-system-goleng/internal/infrastructure/config"
	"ordering-system-goleng/internal/infrastructure/database"
	"ordering-system-goleng/internal/modules/customer/adapters/outbound/persistence/postgres"
	"ordering-system-goleng/internal/modules/customer/domain"
	"ordering-system-goleng/internal/modules/customer/domain/entities"
	"ordering-system-goleng/internal/modules/customer/domain/valueobjects"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// setup abre o banco de TESTE e deixa a tabela vazia.
func setup(t *testing.T) (*postgres.CustomerRepository, *pgxpool.Pool) {
	t.Helper()

	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("integration test: use ./scripts/test.sh")
	}

	settings, err := config.LoadDatabase()
	require.NoError(t, err)

	// Trava de segurança: o TRUNCATE nunca roda no banco de desenvolvimento.
	require.Equal(t, "ordering_test", settings.Name, "refusing to clean a non-test database")

	pool, err := database.Open(context.Background(), settings.URL())
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	_, err = pool.Exec(context.Background(), "TRUNCATE customers")
	require.NoError(t, err)

	return postgres.NewCustomerRepository(pool), pool
}

// newCustomer cria um cliente válido com o e-mail informado.
func newCustomer(t *testing.T, emailValue string) *entities.Customer {
	t.Helper()

	name, err := valueobjects.NewCustomerName("Otto Agnelo")
	require.NoError(t, err)
	email, err := valueobjects.NewEmail(emailValue)
	require.NoError(t, err)
	phone, err := valueobjects.NewPhone("+5512999999999")
	require.NoError(t, err)

	customer, err := entities.NewCustomer(name, email, phone)
	require.NoError(t, err)

	return customer
}

// TestSave confere se o cliente foi gravado corretamente.
func TestSave(t *testing.T) {
	repo, pool := setup(t)
	customer := newCustomer(t, "otto@email.com")

	require.NoError(t, repo.Save(context.Background(), customer))

	var name, email, status string
	err := pool.QueryRow(context.Background(),
		"SELECT name, email, status FROM customers WHERE id = $1", customer.ID(),
	).Scan(&name, &email, &status)

	require.NoError(t, err)
	assert.Equal(t, "Otto Agnelo", name)
	assert.Equal(t, "otto@email.com", email)
	assert.Equal(t, "active", status)
}

// TestSaveDuplicatedEmail confere a proteção contra e-mail repetido,
// mesmo com letras maiúsculas.
func TestSaveDuplicatedEmail(t *testing.T) {
	repo, _ := setup(t)
	require.NoError(t, repo.Save(context.Background(), newCustomer(t, "otto@email.com")))

	err := repo.Save(context.Background(), newCustomer(t, "OTTO@email.com"))

	require.ErrorIs(t, err, domain.ErrEmailAlreadyExists)
}

// TestExistsByEmail confere a consulta por e-mail.
func TestExistsByEmail(t *testing.T) {
	repo, _ := setup(t)
	require.NoError(t, repo.Save(context.Background(), newCustomer(t, "otto@email.com")))

	tests := []struct {
		name  string
		email string
		want  bool
	}{
		{name: "existing email", email: "otto@email.com", want: true},
		{name: "different letter case", email: "OTTO@email.com", want: true},
		{name: "unknown email", email: "other@email.com", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			email, err := valueobjects.NewEmail(tt.email)
			require.NoError(t, err)

			exists, err := repo.ExistsByEmail(context.Background(), email)

			require.NoError(t, err)
			assert.Equal(t, tt.want, exists)
		})
	}
}