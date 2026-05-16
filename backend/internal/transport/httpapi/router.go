package httpapi

import (
	"io/fs"
	"net/http"
)

func NewRouter(h *Handler, staticFS fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/pack-sizes", h.GetPackSizes)
	mux.HandleFunc("PUT /api/v1/pack-sizes", h.UpdatePackSizes)
	mux.HandleFunc("POST /api/v1/calculate", h.Calculate)
	mux.HandleFunc("GET /healthz", h.Health)

	if staticFS != nil {
		mux.Handle("/", StaticHandler(staticFS))
	}

	return Chain(mux,
		Recovery,
		RequestID,
		AccessLog,
		SecurityHeaders,
	)
}
