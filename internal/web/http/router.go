package http

import (
	"log/slog"
	"net/http"
	"unnamed-app-back/internal/common/auth"
	"unnamed-app-back/internal/web/http/handler"
	"unnamed-app-back/internal/web/http/middleware"
)

func NewRouter(
	log *slog.Logger,
	jwt *auth.JWTManager,
	docsHandler *handler.DocsHandler,
	authHandler *handler.AuthHandler,
	categoryHandler *handler.CategoryHandler,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /openapi.yaml", docsHandler.OpenAPI)
	mux.HandleFunc("GET /scalar", docsHandler.Scalar)

	mux.HandleFunc("POST /auth/login", authHandler.Login)

	authMW := middleware.Auth(jwt)

	mux.Handle("GET /categories", authMW(http.HandlerFunc(categoryHandler.List)))
	mux.Handle("POST /categories", authMW(http.HandlerFunc(categoryHandler.Create)))
	mux.Handle("PATCH /categories/{category_id}", authMW(http.HandlerFunc(categoryHandler.Patch)))
	mux.Handle("DELETE /categories/{category_id}", authMW(http.HandlerFunc(categoryHandler.Delete)))

	var h http.Handler = mux
	h = middleware.Recovery(log)(h)
	return h
}
