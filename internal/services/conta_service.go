package services

import (
	"context"
	"errors"
	"fmt"
	"http-opt/internal/store/pgstore"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrContaNaoEncontrada = errors.New("conta não encontrada")
	ErrTipoInvalido       = errors.New("tipo de conta inválido")
	ErrSaldoInsuficiente  = errors.New("saldo insuficiente")
	ErrValorInvalido      = errors.New("valor deve ser maior que zero")
	ErrEmailDuplicado     = errors.New("email já cadastrado")
	ErrCamposObrigatorios = errors.New("campos obrigatórios ausentes")
)

const (
	TipoFisica   = "fisica"
	TipoJuridica = "juridica"
)

type ContaService struct {
	pool    *pgxpool.Pool
	queries *pgstore.Queries
}

func NewContaService(pool *pgxpool.Pool) ContaService {
	return ContaService{
		pool:    pool,
		queries: pgstore.New(pool),
	}
}

type CriarContaFisicaInput struct {
	RendaMensal  float64
	Idade        int32
	NomeCompleto string
	Celular      string
	Email        string
}

type CriarContaJuridicaInput struct {
	Faturamento      float64
	Idade            int32
	NomeFantasia     string
	Celular          string
	EmailCorporativo string
}

type ContaCriada struct {
	ID        int32   `json:"id"`
	Tipo      string  `json:"tipo"`
	Categoria string  `json:"categoria"`
	Saldo     float64 `json:"saldo"`
}

func NormalizeTipo(tipo string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(tipo)) {
	case TipoFisica, "pf":
		return TipoFisica, nil
	case TipoJuridica, "pj":
		return TipoJuridica, nil
	default:
		return "", ErrTipoInvalido
	}
}

func categoriaPF(renda float64) string {
	switch {
	case renda < 3000:
		return "C"
	case renda < 10000:
		return "B"
	default:
		return "A"
	}
}

func categoriaPJ(faturamento float64) string {
	switch {
	case faturamento < 100000:
		return "MEI"
	case faturamento < 1000000:
		return "PME"
	default:
		return "Grande"
	}
}

func (s *ContaService) CriarFisica(ctx context.Context, in CriarContaFisicaInput) (ContaCriada, error) {
	if in.NomeCompleto == "" || in.Email == "" || in.Celular == "" || in.Idade <= 0 {
		return ContaCriada{}, ErrCamposObrigatorios
	}

	categoria := categoriaPF(in.RendaMensal)
	conta, err := s.queries.CreatePessoaFisica(ctx, pgstore.CreatePessoaFisicaParams{
		RendaMensal:  in.RendaMensal,
		Idade:        in.Idade,
		NomeCompleto: in.NomeCompleto,
		Celular:      in.Celular,
		Email:        in.Email,
		Categoria:    categoria,
	})
	if err != nil {
		return ContaCriada{}, mapPgError(err)
	}

	return ContaCriada{
		ID:        conta.ID,
		Tipo:      TipoFisica,
		Categoria: conta.Categoria,
		Saldo:     conta.Saldo,
	}, nil
}

func (s *ContaService) CriarJuridica(ctx context.Context, in CriarContaJuridicaInput) (ContaCriada, error) {
	if in.NomeFantasia == "" || in.EmailCorporativo == "" || in.Celular == "" || in.Idade <= 0 {
		return ContaCriada{}, ErrCamposObrigatorios
	}

	categoria := categoriaPJ(in.Faturamento)
	conta, err := s.queries.CreatePessoaJuridica(ctx, pgstore.CreatePessoaJuridicaParams{
		Faturamento:      in.Faturamento,
		Idade:            in.Idade,
		NomeFantasia:     in.NomeFantasia,
		Celular:          in.Celular,
		EmailCorporativo: in.EmailCorporativo,
		Categoria:        categoria,
	})
	if err != nil {
		return ContaCriada{}, mapPgError(err)
	}

	return ContaCriada{
		ID:        conta.ID,
		Tipo:      TipoJuridica,
		Categoria: conta.Categoria,
		Saldo:     conta.Saldo,
	}, nil
}

func (s *ContaService) ConsultarSaldo(ctx context.Context, id int32, tipo string) (float64, error) {
	tipo, err := NormalizeTipo(tipo)
	if err != nil {
		return 0, err
	}

	switch tipo {
	case TipoFisica:
		saldo, err := s.queries.GetSaldoPessoaFisica(ctx, id)
		if err != nil {
			return 0, mapNotFound(err)
		}
		return saldo, nil
	case TipoJuridica:
		saldo, err := s.queries.GetSaldoPessoaJuridica(ctx, id)
		if err != nil {
			return 0, mapNotFound(err)
		}
		return saldo, nil
	default:
		return 0, ErrTipoInvalido
	}
}

func (s *ContaService) Depositar(ctx context.Context, id int32, tipo string, valor float64) (float64, error) {
	if valor <= 0 {
		return 0, ErrValorInvalido
	}

	tipo, err := NormalizeTipo(tipo)
	if err != nil {
		return 0, err
	}

	switch tipo {
	case TipoFisica:
		conta, err := s.queries.DepositarPessoaFisica(ctx, pgstore.DepositarPessoaFisicaParams{
			ID:    id,
			Saldo: valor,
		})
		if err != nil {
			return 0, mapNotFound(err)
		}
		return conta.Saldo, nil
	case TipoJuridica:
		conta, err := s.queries.DepositarPessoaJuridica(ctx, pgstore.DepositarPessoaJuridicaParams{
			ID:    id,
			Saldo: valor,
		})
		if err != nil {
			return 0, mapNotFound(err)
		}
		return conta.Saldo, nil
	default:
		return 0, ErrTipoInvalido
	}
}

func (s *ContaService) Sacar(ctx context.Context, id int32, tipo string, valor float64) (float64, error) {
	if valor <= 0 {
		return 0, ErrValorInvalido
	}

	tipo, err := NormalizeTipo(tipo)
	if err != nil {
		return 0, err
	}

	saldo, err := s.ConsultarSaldo(ctx, id, tipo)
	if err != nil {
		return 0, err
	}
	if saldo < valor {
		return 0, ErrSaldoInsuficiente
	}

	switch tipo {
	case TipoFisica:
		conta, err := s.queries.SacarPessoaFisica(ctx, pgstore.SacarPessoaFisicaParams{
			ID:    id,
			Saldo: valor,
		})
		if err != nil {
			return 0, mapSaqueError(err)
		}
		return conta.Saldo, nil
	case TipoJuridica:
		conta, err := s.queries.SacarPessoaJuridica(ctx, pgstore.SacarPessoaJuridicaParams{
			ID:    id,
			Saldo: valor,
		})
		if err != nil {
			return 0, mapSaqueError(err)
		}
		return conta.Saldo, nil
	default:
		return 0, ErrTipoInvalido
	}
}

func (s *ContaService) Transferir(ctx context.Context, deID int32, deTipo string, paraID int32, paraTipo string, valor float64) error {
	if valor <= 0 {
		return ErrValorInvalido
	}

	deTipo, err := NormalizeTipo(deTipo)
	if err != nil {
		return err
	}
	paraTipo, err = NormalizeTipo(paraTipo)
	if err != nil {
		return err
	}

	saldoOrigem, err := s.ConsultarSaldo(ctx, deID, deTipo)
	if err != nil {
		return err
	}
	if saldoOrigem < valor {
		return ErrSaldoInsuficiente
	}
	if _, err := s.ConsultarSaldo(ctx, paraID, paraTipo); err != nil {
		return err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	qtx := s.queries.WithTx(tx)

	if err := sacarTx(ctx, qtx, deID, deTipo, valor); err != nil {
		return err
	}
	if err := depositarTx(ctx, qtx, paraID, paraTipo, valor); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *ContaService) FecharConta(ctx context.Context, id int32, tipo string) error {
	tipo, err := NormalizeTipo(tipo)
	if err != nil {
		return err
	}

	switch tipo {
	case TipoFisica:
		if _, err := s.queries.GetPessoaFisicaByID(ctx, id); err != nil {
			return mapNotFound(err)
		}
		return s.queries.DeletePessoaFisica(ctx, id)
	case TipoJuridica:
		if _, err := s.queries.GetPessoaJuridicaByID(ctx, id); err != nil {
			return mapNotFound(err)
		}
		return s.queries.DeletePessoaJuridica(ctx, id)
	default:
		return ErrTipoInvalido
	}
}

func sacarTx(ctx context.Context, q *pgstore.Queries, id int32, tipo string, valor float64) error {
	switch tipo {
	case TipoFisica:
		_, err := q.SacarPessoaFisica(ctx, pgstore.SacarPessoaFisicaParams{ID: id, Saldo: valor})
		return mapSaqueError(err)
	case TipoJuridica:
		_, err := q.SacarPessoaJuridica(ctx, pgstore.SacarPessoaJuridicaParams{ID: id, Saldo: valor})
		return mapSaqueError(err)
	default:
		return ErrTipoInvalido
	}
}

func depositarTx(ctx context.Context, q *pgstore.Queries, id int32, tipo string, valor float64) error {
	switch tipo {
	case TipoFisica:
		_, err := q.DepositarPessoaFisica(ctx, pgstore.DepositarPessoaFisicaParams{ID: id, Saldo: valor})
		return mapNotFound(err)
	case TipoJuridica:
		_, err := q.DepositarPessoaJuridica(ctx, pgstore.DepositarPessoaJuridicaParams{ID: id, Saldo: valor})
		return mapNotFound(err)
	default:
		return ErrTipoInvalido
	}
}

func mapNotFound(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrContaNaoEncontrada
	}
	return err
}

func mapSaqueError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		// pode ser conta inexistente ou saldo insuficiente (UPDATE sem match)
		return ErrSaldoInsuficiente
	}
	return err
}

func mapPgError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return ErrEmailDuplicado
	}
	return fmt.Errorf("db: %w", err)
}
