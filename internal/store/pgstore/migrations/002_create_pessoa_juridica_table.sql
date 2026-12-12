CREATE TABLE IF NOT EXISTS pessoa_juridica (
    id SERIAL PRIMARY KEY,
    faturamento NUMERIC(12, 2) NOT NULL,
    idade INT NOT NULL,
    nome_fantasia VARCHAR(255) NOT NULL,
    celular VARCHAR(20) NOT NULL,
    email_corporativo VARCHAR(255) UNIQUE NOT NULL,
    categoria VARCHAR(50) NOT NULL,
    saldo NUMERIC(12, 2) NOT NULL DEFAULT 0.00
);

---- create above / drop below ----

DROP TABLE IF EXISTS pessoa_juridica;
