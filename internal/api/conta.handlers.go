package api

import (
	"errors"
	jsonutils "http-opt/internal/json"
	"http-opt/internal/services"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type criarContaReq struct {
	Tipo             string  `json:"tipo"`
	RendaMensal      float64 `json:"renda_mensal"`
	Faturamento      float64 `json:"faturamento"`
	Idade            int32   `json:"idade"`
	NomeCompleto     string  `json:"nome_completo"`
	NomeFantasia     string  `json:"nome_fantasia"`
	Celular          string  `json:"celular"`
	Email            string  `json:"email"`
	EmailCorporativo string  `json:"email_corporativo"`
}

type valorReq struct {
	Tipo  string  `json:"tipo"`
	Valor float64 `json:"valor"`
}

type transferenciaReq struct {
	DeID     int32   `json:"de_id"`
	DeTipo   string  `json:"de_tipo"`
	ParaID   int32   `json:"para_id"`
	ParaTipo string  `json:"para_tipo"`
	Valor    float64 `json:"valor"`
}

func (api *Api) handleCriarConta(w http.ResponseWriter, r *http.Request) {
	data, err := jsonutils.DecodeJson[criarContaReq](r)
	if err != nil {
		encodeJSON(w, http.StatusBadRequest, map[string]any{"error": "json inválido"})
		return
	}

	tipo, err := services.NormalizeTipo(data.Tipo)
	if err != nil {
		encodeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}

	var conta services.ContaCriada
	switch tipo {
	case services.TipoFisica:
		conta, err = api.ContaService.CriarFisica(r.Context(), services.CriarContaFisicaInput{
			RendaMensal:  data.RendaMensal,
			Idade:        data.Idade,
			NomeCompleto: data.NomeCompleto,
			Celular:      data.Celular,
			Email:        data.Email,
		})
	case services.TipoJuridica:
		conta, err = api.ContaService.CriarJuridica(r.Context(), services.CriarContaJuridicaInput{
			Faturamento:      data.Faturamento,
			Idade:            data.Idade,
			NomeFantasia:     data.NomeFantasia,
			Celular:          data.Celular,
			EmailCorporativo: data.EmailCorporativo,
		})
	}

	if err != nil {
		writeServiceError(w, err)
		return
	}

	encodeJSON(w, http.StatusCreated, conta)
}

func (api *Api) handleConsultarSaldo(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		encodeJSON(w, http.StatusBadRequest, map[string]any{"error": "id inválido"})
		return
	}

	tipo := r.URL.Query().Get("tipo")
	saldo, err := api.ContaService.ConsultarSaldo(r.Context(), id, tipo)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	encodeJSON(w, http.StatusOK, map[string]any{
		"id":    id,
		"tipo":  tipo,
		"saldo": saldo,
	})
}

func (api *Api) handleDepositar(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		encodeJSON(w, http.StatusBadRequest, map[string]any{"error": "id inválido"})
		return
	}

	data, err := jsonutils.DecodeJson[valorReq](r)
	if err != nil {
		encodeJSON(w, http.StatusBadRequest, map[string]any{"error": "json inválido"})
		return
	}

	saldo, err := api.ContaService.Depositar(r.Context(), id, data.Tipo, data.Valor)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	encodeJSON(w, http.StatusOK, map[string]any{
		"id":    id,
		"tipo":  data.Tipo,
		"saldo": saldo,
	})
}

func (api *Api) handleSacar(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		encodeJSON(w, http.StatusBadRequest, map[string]any{"error": "id inválido"})
		return
	}

	data, err := jsonutils.DecodeJson[valorReq](r)
	if err != nil {
		encodeJSON(w, http.StatusBadRequest, map[string]any{"error": "json inválido"})
		return
	}

	saldo, err := api.ContaService.Sacar(r.Context(), id, data.Tipo, data.Valor)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	encodeJSON(w, http.StatusOK, map[string]any{
		"id":    id,
		"tipo":  data.Tipo,
		"saldo": saldo,
	})
}

func (api *Api) handleTransferencia(w http.ResponseWriter, r *http.Request) {
	data, err := jsonutils.DecodeJson[transferenciaReq](r)
	if err != nil {
		encodeJSON(w, http.StatusBadRequest, map[string]any{"error": "json inválido"})
		return
	}

	err = api.ContaService.Transferir(
		r.Context(),
		data.DeID, data.DeTipo,
		data.ParaID, data.ParaTipo,
		data.Valor,
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	encodeJSON(w, http.StatusOK, map[string]any{
		"message": "transferência realizada",
	})
}

func (api *Api) handleFecharConta(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		encodeJSON(w, http.StatusBadRequest, map[string]any{"error": "id inválido"})
		return
	}

	tipo := r.URL.Query().Get("tipo")
	if tipo == "" {
		data, err := jsonutils.DecodeJson[valorReq](r)
		if err == nil {
			tipo = data.Tipo
		}
	}

	if err := api.ContaService.FecharConta(r.Context(), id, tipo); err != nil {
		writeServiceError(w, err)
		return
	}

	encodeJSON(w, http.StatusOK, map[string]any{
		"message": "conta fechada",
	})
}

func parseID(r *http.Request) (int32, error) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 32)
	return int32(id), err
}

func encodeJSON(w http.ResponseWriter, status int, data any) {
	_ = jsonutils.EncodeJson(w, nil, status, data)
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, services.ErrTipoInvalido),
		errors.Is(err, services.ErrValorInvalido),
		errors.Is(err, services.ErrCamposObrigatorios):
		encodeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
	case errors.Is(err, services.ErrContaNaoEncontrada):
		encodeJSON(w, http.StatusNotFound, map[string]any{"error": err.Error()})
	case errors.Is(err, services.ErrSaldoInsuficiente):
		encodeJSON(w, http.StatusUnprocessableEntity, map[string]any{"error": err.Error()})
	case errors.Is(err, services.ErrEmailDuplicado):
		encodeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
	default:
		encodeJSON(w, http.StatusInternalServerError, map[string]any{"error": "erro interno"})
	}
}
