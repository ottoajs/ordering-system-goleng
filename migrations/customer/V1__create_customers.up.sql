-- Tabela de clientes, pertencente ao módule customer.
CREATE TABLE IF NOT EXISTS customers (
    id         UUID         NOT NULL,
    name       VARCHAR(150) NOT NULL,
    email      VARCHAR(254) NOT NULL,
    phone      VARCHAR(16) NOT NULL,
    status     VARCHAR(20) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL, -- data com fuso horário
    updated_at TIMESTAMPTZ NOT NULL,

    CONSTRAINT customers_pkey PRIMARY KEY (id),
    CONSTRAINT customers_name_not_black CHECK (BTRIM(name) <> ''),
    -- Formato E.164: "+" seguido de até 15 digitos.
    CONSTRAINT customers_phone_e164 CHECK (phone ~ '^\+[1-9][0-9]{1,14}$'),
    CONSTRAINT customers_status_valid CHECK (status IN ('active', 'inactive')),
    CONSTRAINT customers_dates_valid CHECK (updated_at >= created_at)
);

-- E-mail único, ignorando maiúsculas e minúculas.
    CREATE UNIQUE INDEX IF NOT EXISTS customers_email_unique
        ON customers (LOWER(email)); 