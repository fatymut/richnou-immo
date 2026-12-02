package routes

import (
    "net/http"

    "richnou-immo/agence/handler"
    "richnou-immo/agence/middleware"
)

func RegisterAdminRoutes(mux *http.ServeMux) {

    mux.Handle(
        "GET /admin/export",
        middleware.AuthMiddleware(
            middleware.RequireRole(
                "admin",
                http.HandlerFunc(handler.ExportAnnonces),
            ),
        ),
    )

    mux.Handle(
        "POST /admin/import",
        middleware.AuthMiddleware(
            middleware.RequireRole(
                "admin",
                http.HandlerFunc(handler.ImportAnnonces),
            ),
        ),
    )

    mux.Handle(
        "DELETE /admin/annonces/{id}",
        middleware.AuthMiddleware(
            middleware.RequireRole(
                "admin",
                http.HandlerFunc(handler.DeleteAnnonceById),
            ),
        ),
    )

    mux.Handle(
        "GET /admin/stats",
        middleware.AuthMiddleware(
            middleware.RequireRole(
                "admin",
                http.HandlerFunc(handler.GetStats),
            ),
        ),
    )

    mux.Handle(
        "PUT /admin/annonces/{id}",
        middleware.AuthMiddleware(
            middleware.RequireRole(
                "admin",
                http.HandlerFunc(handler.UpdateAnnonce),
            ),
        ),
    )
}