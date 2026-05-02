package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/user/csv-json-api/converter"
	"github.com/user/csv-json-api/database"
	"github.com/user/csv-json-api/models"
)

type Handler struct {
	DB *database.DB
}

func New(database *database.DB) *Handler {
	return &Handler{DB: database}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, models.ErrorResponse{Error: msg})
}

const maxBodyBytes = 5 << 20 // 5 MB

func decodeBody(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	return json.NewDecoder(r.Body).Decode(v)
}

func (h *Handler) ConvertCSVToJSON(w http.ResponseWriter, r *http.Request) {
	var req models.ConversionRequest
	if err := decodeBody(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if strings.TrimSpace(req.Content) == "" {
		writeError(w, http.StatusUnprocessableEntity, "CSV está vazio")
		return
	}

	result, err := converter.CSVToJSON(req.Content)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	saved, err := h.DB.SaveConversion(
		models.CSVToJSON, req.Content, result.Output,
		result.RowCount, result.ColCount,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro ao salvar no banco")
		return
	}

	writeJSON(w, http.StatusCreated, models.ConversionResponse{Conversion: *saved})
}

func (h *Handler) ConvertJSONToCSV(w http.ResponseWriter, r *http.Request) {
	var req models.ConversionRequest
	if err := decodeBody(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "corpo da requisição inválido")
		return
	}
	if strings.TrimSpace(req.Content) == "" {
		writeError(w, http.StatusUnprocessableEntity, "JSON está vazio")
		return
	}

	result, err := converter.JSONToCSV(req.Content)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	saved, err := h.DB.SaveConversion(
		models.JSONToCSV, req.Content, result.Output,
		result.RowCount, result.ColCount,
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro ao salvar no banco")
		return
	}

	writeJSON(w, http.StatusCreated, models.ConversionResponse{Conversion: *saved})
}

func (h *Handler) ListHistory(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	offset, _ := strconv.Atoi(q.Get("offset"))
	if offset < 0 {
		offset = 0
	}

	direction := q.Get("direction")

	conversions, total, err := h.DB.ListConversions(limit, offset, direction)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro ao buscar histórico")
		return
	}

	if conversions == nil {
		conversions = []models.Conversion{}
	}

	writeJSON(w, http.StatusOK, models.HistoryResponse{
		Conversions: conversions,
		Total:       total,
	})
}

func (h *Handler) GetConversion(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id inválido")
		return
	}

	c, err := h.DB.GetConversionByID(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro ao buscar conversão")
		return
	}
	if c == nil {
		writeError(w, http.StatusNotFound, "conversão não encontrada")
		return
	}

	writeJSON(w, http.StatusOK, models.ConversionResponse{Conversion: *c})
}

func (h *Handler) DeleteConversion(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "id inválido")
		return
	}

	deleted, err := h.DB.DeleteConversion(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro ao deletar conversão")
		return
	}
	if !deleted {
		writeError(w, http.StatusNotFound, "conversão não encontrada")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ClearHistory(w http.ResponseWriter, r *http.Request) {
	count, err := h.DB.DeleteAllConversions()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro ao limpar histórico")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"deleted": count,
		"message": "histórico limpo com sucesso",
	})
}

func parseID(r *http.Request) (int64, error) {
	raw := r.PathValue("id")
	return strconv.ParseInt(raw, 10, 64)
}
