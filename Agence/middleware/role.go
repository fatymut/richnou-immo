package middleware

import "net/http"

type RoleMiddleware struct {
    requiredRole string
    next         http.Handler
}

func (middleware RoleMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {

    role, ok := r.Context().Value(roleKey).(string)

    if !ok {
        http.Error(w, "Authentification requise", http.StatusUnauthorized)
        return
    }

    if role != middleware.requiredRole {
        http.Error(w, "Accès interdit", http.StatusForbidden)
        return
    }

    middleware.next.ServeHTTP(w, r)
}

func RequireRole(requiredRole string, next http.Handler) http.Handler {

    return RoleMiddleware{
        requiredRole: requiredRole,
        next:         next,
    }
}