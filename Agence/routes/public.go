package routes

import (
    "net/http"

    "richnou-immo/agence/handler"
    "richnou-immo/agence/middleware"
)

func RegisterPublicRoutes(mux *http.ServeMux) {

    mux.HandleFunc("GET /health", handler.HealthCheck)

    mux.HandleFunc("POST /login", handler.Login)

    mux.Handle(
        "GET /annonces",
        middleware.AuthMiddleware(
            http.HandlerFunc(handler.GetAnnonces),
        ),
    )

    mux.Handle(
        "GET /annonces/{id}",
        middleware.AuthMiddleware(
            http.HandlerFunc(handler.GetAnnonceByID),
        ),
    )
}