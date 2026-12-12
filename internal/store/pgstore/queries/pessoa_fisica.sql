-- name: CreatePessoaFisica :one
INSERT INTO pessoa_fisica (renda_mensal, idade, nome_completo, celular, email, categoria, saldo)
VALUES ($1, $2, $3, $4, $5, $6, 0)
RETURNING *;

-- name: GetPessoaFisicaByID :one
SELECT * FROM pessoa_fisica
WHERE id = $1;

-- name: GetSaldoPessoaFisica :one
SELECT saldo FROM pessoa_fisica
WHERE id = $1;

-- name: DepositarPessoaFisica :one
UPDATE pessoa_fisica
SET saldo = saldo + $2
WHERE id = $1
RETURNING *;

-- name: SacarPessoaFisica :one
UPDATE pessoa_fisica
SET saldo = saldo - $2
WHERE id = $1 AND saldo >= $2
RETURNING *;

-- name: DeletePessoaFisica :exec
DELETE FROM pessoa_fisica
WHERE id = $1;
