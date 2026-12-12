package auth

import (
	"context"
	"net/http"
	"strings"
	"encoding/json"
)

type APIResponse[T any] struct {
	Success bool   `json:"success"`
	Data    T      `json:"data"`
}

type ErrorResponse struct {
	Success bool	`json:"success"`
	Error	string	`json:"error"`
}

func writeJSON[T any](w http.ResponseWriter, status int, data T) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(APIResponse[T]{
		Success: true,
		Data: data,
	})
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{
		Success: false,
		Error: msg,
	})
}


type User struct {
    ID   string
    Role string
}

var tokens = map[string]User{
    "alice-token": {ID: "user-1", Role: "user"},
    "bob-token":   {ID: "user-2", Role: "user"},
    "admin-token": {ID: "admin-1", Role: "admin"},
}

type ctxKey string
const userKey ctxKey = "auth_user"

func UserFromContext(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(userKey).(User)
	return u, ok
}

func Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		token, found := strings.CutPrefix(header, "Bearer ")
		user, ok := tokens[token]

		if !found || !ok {
			writeError(w, http.StatusUnauthorized, "unauthorised")
			return
		}

		ctx := context.WithValue(r.Context(), userKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}