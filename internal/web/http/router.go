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
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /openapi.yaml", docsHandler.OpenAPI)
	mux.HandleFunc("GET /scalar", docsHandler.Scalar)

	mux.HandleFunc("POST /auth/login", authHandler.Login)

	var h http.Handler = mux
	h = middleware.Recovery(log)(h)
	return h
}
