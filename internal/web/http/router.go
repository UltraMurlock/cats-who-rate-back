package http

import (
	"cats-who-rate-back/internal/common/auth"
	"cats-who-rate-back/internal/common/config"
	"cats-who-rate-back/internal/web/http/handler"
	"cats-who-rate-back/internal/web/http/middleware"
	"log/slog"
	"net/http"
)

func NewRouter(
	log *slog.Logger,
	jwt *auth.JWTManager,
	corsCfg config.CORSConfig,
	docsHandler *handler.DocsHandler,
	authHandler *handler.AuthHandler,
	categoryHandler *handler.CategoryHandler,
	restaurantHandler *handler.RestaurantHandler,
	ratingHandler *handler.RatingHandler,
	visitHandler *handler.VisitHandler,
	commentHandler *handler.CommentHandler,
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

	mux.Handle("GET /restaurants", authMW(http.HandlerFunc(restaurantHandler.List)))
	mux.Handle("POST /restaurants", authMW(http.HandlerFunc(restaurantHandler.Create)))
	mux.Handle("PATCH /restaurants/{restaurant_id}", authMW(http.HandlerFunc(restaurantHandler.Patch)))
	mux.Handle("DELETE /restaurants/{restaurant_id}", authMW(http.HandlerFunc(restaurantHandler.Delete)))

	mux.Handle("GET /restaurants/{restaurant_id}/ratings", authMW(http.HandlerFunc(ratingHandler.ListByRestaurantID)))
	mux.Handle("POST /restaurants/{restaurant_id}/ratings", authMW(http.HandlerFunc(ratingHandler.Create)))
	mux.Handle("DELETE /restaurants/{restaurant_id}/ratings/{rating_id}", authMW(http.HandlerFunc(ratingHandler.Delete)))

	mux.Handle("GET /restaurants/{restaurant_id}/visits", authMW(http.HandlerFunc(visitHandler.ListByRestaurantID)))
	mux.Handle("POST /restaurants/{restaurant_id}/visits", authMW(http.HandlerFunc(visitHandler.Create)))
	mux.Handle("DELETE /restaurants/{restaurant_id}/visits/{visit_id}", authMW(http.HandlerFunc(visitHandler.Delete)))

	mux.Handle("GET /restaurants/{restaurant_id}/comments", authMW(http.HandlerFunc(commentHandler.ListByRestaurantID)))
	mux.Handle("POST /restaurants/{restaurant_id}/comments", authMW(http.HandlerFunc(commentHandler.Create)))
	mux.Handle("PATCH /restaurants/{restaurant_id}/comments/{comment_id}", authMW(http.HandlerFunc(commentHandler.Patch)))
	mux.Handle("DELETE /restaurants/{restaurant_id}/comments/{comment_id}", authMW(http.HandlerFunc(commentHandler.Delete)))

	var h http.Handler = mux
	h = middleware.Recovery(log)(h)
	h = middleware.CORS(corsCfg)(h)
	return h
}
