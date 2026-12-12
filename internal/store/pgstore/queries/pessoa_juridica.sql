-- name: CreatePessoaJuridica :one
INSERT INTO pessoa_juridica (faturamento, idade, nome_fantasia, celular, email_corporativo, categoria, saldo)
VALUES ($1, $2, $3, $4, $5, $6, 0)
RETURNING *;

-- name: GetPessoaJuridicaByID :one
SELECT * FROM pessoa_juridica
WHERE id = $1;

-- name: GetSaldoPessoaJuridica :one
SELECT saldo FROM pessoa_juridica
WHERE id = $1;

-- name: DepositarPessoaJuridica :one
UPDATE pessoa_juridica
SET saldo = saldo + $2
WHERE id = $1
RETURNING *;

-- name: SacarPessoaJuridica :one
UPDATE pessoa_juridica
SET saldo = saldo - $2
WHERE id = $1 AND saldo >= $2
RETURNING *;

-- name: DeletePessoaJuridica :exec
DELETE FROM pessoa_juridica
WHERE id = $1;
