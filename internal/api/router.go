package api

import (
	"net/http"

	"github.com/user/goblog/internal/api/handlers"
	"github.com/user/goblog/internal/api/middleware"
	"github.com/user/goblog/internal/config"
	"github.com/user/goblog/internal/repository"
)

func NewRouter(
	userRepo repository.UserRepository,
	postRepo repository.PostRepository,
	tagRepo repository.TagRepository,
	commentRepo repository.CommentRepository,
	cfg *config.Config,
) http.Handler {
	mux := http.NewServeMux()

	userHandler := handlers.NewUserHandler(userRepo, cfg)
	postHandler := handlers.NewPostHandler(postRepo, cfg)

	// Auth routes
	mux.HandleFunc("POST /auth/register", userHandler.Register)
	mux.HandleFunc("POST /auth/login", userHandler.Login)

	// Post routes
	mux.HandleFunc("GET /posts", postHandler.List)
	mux.HandleFunc("GET /posts/{id}", postHandler.GetByID)

	// Protected routes
	authMiddleware := middleware.Auth(cfg)

	mux.Handle("POST /posts", authMiddleware(http.HandlerFunc(postHandler.Create)))
	mux.Handle("PUT /posts/{id}", authMiddleware(http.HandlerFunc(postHandler.Update)))
	mux.Handle("DELETE /posts/{id}", authMiddleware(http.HandlerFunc(postHandler.Delete)))

	// Health check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	return middleware.Logger(mux)
}
