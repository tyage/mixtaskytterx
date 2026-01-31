package graph

import (
	"graphql-memo-server/storage"
	"net/http"
	"strings"
)

func AuthMiddleware(userStorage *storage.UserStorage) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader != "" {
				token := strings.TrimPrefix(authHeader, "Bearer ")
				if token != authHeader {
					userID, err := userStorage.GetUserIDByToken(token)
					if err == nil {
						ctx := SetUserIDInContext(r.Context(), userID)
						r = r.WithContext(ctx)
					}
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
