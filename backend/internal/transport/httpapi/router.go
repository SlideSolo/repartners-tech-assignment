package httpapi

import "net/http"

func NewRouter(h *Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/pack-sizes", h.GetPackSizes)
	mux.HandleFunc("PUT /api/pack-sizes", h.UpdatePackSizes)
	mux.HandleFunc("POST /api/calculate", h.Calculate)
	mux.HandleFunc("GET /healthz", h.Health)
	return mux
}
