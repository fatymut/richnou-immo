package middleware

import (
    "context"
  
    "net/http"
    "strings"

    "github.com/golang-jwt/jwt/v5"
)

type contextKey string

const roleKey contextKey = "role"

type AuthHandler struct {
    next http.Handler
}

func getJWTKey(token *jwt.Token) (interface{}, error) {
    return []byte("laclesecretebtw"), nil
}

func (middleware AuthHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {

    authHeader := r.Header.Get("Authorization")

    if authHeader == "" {
        http.Error(w, "Token manquant", http.StatusUnauthorized)
        return
    }

    parts := strings.SplitN(authHeader, " ", 2)

    if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
        http.Error(w, "Format du token invalide", http.StatusUnauthorized)
        return
    }

    tokenString := parts[1]

    token, err := jwt.Parse(
        tokenString,
        getJWTKey,
        jwt.WithValidMethods([]string{"HS256"}),
        jwt.WithExpirationRequired(),
    )

    if err != nil || !token.Valid {
        http.Error(w, "Token invalide ou expiré", http.StatusUnauthorized)
        return
    }

    claims, ok := token.Claims.(jwt.MapClaims)

    if !ok {
        http.Error(w, "Claims invalides", http.StatusUnauthorized)
        return
    }

    role, ok := claims["role"].(string)

    if !ok || (role != "admin" && role != "vendeur") {
        http.Error(w, "Rôle invalide", http.StatusUnauthorized)
        return
    }

    ctx := context.WithValue(r.Context(), roleKey, role)

    middleware.next.ServeHTTP(w, r.WithContext(ctx))
}

func AuthMiddleware(next http.Handler) http.Handler {
    return AuthHandler{
        next: next,
    }
}