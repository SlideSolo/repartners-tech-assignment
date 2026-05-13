package httpapi

import (
	"io/fs"
	"net/http"
)

func NewRouter(h *Handler, staticFS fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/pack-sizes", h.GetPackSizes)
	mux.HandleFunc("PUT /api/pack-sizes", h.UpdatePackSizes)
	mux.HandleFunc("POST /api/calculate", h.Calculate)
	mux.HandleFunc("GET /healthz", h.Health)

	if staticFS != nil {
		mux.Handle("/", StaticHandler(staticFS))
	}

	return mux
}
