package user

import (
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux, h *Handler, authenticate func(http.Handler) http.Handler) {
	mux.HandleFunc("POST /register", h.RegisterUser)
	mux.HandleFunc("POST /login", h.LoginUser)
	mux.Handle("GET /me", authenticate(http.HandlerFunc(h.GetMe)))
}
