package router

import (
	"inventory-management/internal/category"
	"inventory-management/internal/user"
	"net/http"
)

func New(
	authenticate func(http.Handler) http.Handler,
	userHandler *user.Handler,
	categoryHandler *category.Handler,

) *http.ServeMux {
	mux := http.NewServeMux()

	user.RegisterRoutes(mux, userHandler, authenticate)

	return mux
}
