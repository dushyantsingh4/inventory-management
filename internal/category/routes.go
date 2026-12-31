package category

import (
	"inventory-management/internal/middleware"
	"net/http"
)

func RegisterRoutes(mux *http.ServeMux, h *Handler, authenticate func(http.Handler) http.Handler) {
	mux.Handle("POST /categories", middleware.Chain(
		http.HandlerFunc(h.Create),
		authenticate,
		middleware.AdminAccessRequired,
	))
	mux.Handle("GET /categories", middleware.Chain(
		http.HandlerFunc(h.List),
		authenticate,
		middleware.StaffAccessRequired,
	))
	mux.Handle("GET /categories/{id}", middleware.Chain(
		http.HandlerFunc(h.GetByID),
		authenticate,
		middleware.StaffAccessRequired,
	))
	mux.Handle("PUT /categories/{id}", middleware.Chain(
		http.HandlerFunc(h.Update),
		authenticate,
		middleware.ManagerAccessRequired,
	))
	mux.Handle("DELETE /categories/{id}", middleware.Chain(
		http.HandlerFunc(h.Delete),
		authenticate,
		middleware.AdminAccessRequired,
	))
}
