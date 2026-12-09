package handler

import (
	"encoding/json"
	"net/http"
	"richnou-immo/agence/database"
	"richnou-immo/agence/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func Login(w http.ResponseWriter, r *http.Request) {
    var loginReq models.LoginRequest
    if err := json.NewDecoder(r.Body).Decode(&loginReq); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }

    user, err := database.GetUserByUsername(r.Context(), loginReq.Username)
    if err != nil {
        http.Error(w, "Mot de passe ou identifiant incorrect", http.StatusUnauthorized)
        return
    }

    if err := bcrypt.CompareHashAndPassword(
        []byte(user.PasswordHash),
        []byte(loginReq.Password),
    ); err != nil {
        http.Error(w, "Mot de passe ou identifiant incorrect", http.StatusUnauthorized)
        return
    }

token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{		"username": user.Username,
		"role":     user.Role,
		"exp": time.Now().Add(time.Hour).Unix(),
	})

	tokenString, err := token.SignedString([]byte("laclesecretebtw"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{
        "token": tokenString,
    })
}