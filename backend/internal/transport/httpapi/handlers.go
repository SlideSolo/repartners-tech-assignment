package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/SlideSolo/repartners-tech-assignment/backend/internal/domain/packs"
)

type Handler struct {
	repo packs.PackSizeRepository
}

const maxRequestBody = 64 * 1024

func NewHandler(repo packs.PackSizeRepository) *Handler {
	return &Handler{repo: repo}
}

// GET /api/pack-sizes
func (h *Handler) GetPackSizes(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, toPackSizesDTO(h.repo.Get()))
}

// PUT /api/pack-sizes
func (h *Handler) UpdatePackSizes(w http.ResponseWriter, r *http.Request) {
	var dto packSizesDTO
	if err := decodeJSON(w, r, &dto); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.repo.Replace(dto.toDomain()); err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}

	writeJSON(w, http.StatusOK, toPackSizesDTO(h.repo.Get()))
}

// POST api/calculate
func (h *Handler) Calculate(w http.ResponseWriter, r *http.Request) {
	var dto calculateRequestDTO
	if err := decodeJSON(w, r, &dto); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	res, err := packs.Calculate(dto.Order, h.repo.Get())
	if err != nil {
		writeError(w, statusForError(err), err.Error())
		return
	}
	writeJSON(w, http.StatusOK, toCalculateResponseDTO(res))
}

// GET /healthz
func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

// HELPERS

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorDTO{Error: msg})
}

func statusForError(err error) int {
	switch {
	case errors.Is(err, packs.ErrOrderNegative),
		errors.Is(err, packs.ErrOrderTooLarge),
		errors.Is(err, packs.ErrPackSizeNotPositive),
		errors.Is(err, packs.ErrPackSizeTooLarge),
		errors.Is(err, packs.ErrEmptyPackSizes),
		errors.Is(err, packs.ErrTooManyPackSizes),
		errors.Is(err, packs.ErrDuplicatePackSize):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}
