package middleware

import (
	"context"
	"net/http"
	"strings"

	"gameshub/internal/database"
	"gameshub/internal/models"
)

type contextKey string

const GameContextKey contextKey = "game"

// WithGame adds a game to the context (useful for testing)
func WithGame(ctx context.Context, game *models.Game) context.Context {
	return context.WithValue(ctx, GameContextKey, game)
}

func AuthMiddleware(db *database.DB) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract API key and secret from Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, `{"error": "missing authorization header"}`, http.StatusUnauthorized)
				return
			}

			// Expected format: "Bearer <api_key>:<api_secret>"
			if !strings.HasPrefix(authHeader, "Bearer ") {
				http.Error(w, `{"error": "invalid authorization format"}`, http.StatusUnauthorized)
				return
			}

			credentials := strings.TrimPrefix(authHeader, "Bearer ")
			parts := strings.SplitN(credentials, ":", 2)
			if len(parts) != 2 {
				http.Error(w, `{"error": "invalid credentials format, expected api_key:api_secret"}`, http.StatusUnauthorized)
				return
			}

			apiKey := parts[0]
			apiSecret := parts[1]

			// Validate credentials against database
			game, err := db.GetGameByAPIKey(apiKey)
			if err != nil {
				http.Error(w, `{"error": "internal server error"}`, http.StatusInternalServerError)
				return
			}

			if game == nil || game.APISecret != apiSecret {
				http.Error(w, `{"error": "invalid credentials"}`, http.StatusUnauthorized)
				return
			}

			// Add game to context
			ctx := context.WithValue(r.Context(), GameContextKey, game)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
