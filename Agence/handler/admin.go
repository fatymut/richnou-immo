package handler

import (
	"encoding/json"
	"net/http"
	"richnou-immo/agence/database"
	"richnou-immo/agence/models"
	"strconv"

	// "go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func ExportAnnonces(w http.ResponseWriter, r *http.Request) {

	file, err := database.ExportAnnonces(r.Context())

	if err != nil {
		http.Error(w, "Erreur dans la creation du fichier json", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Disposition", `attachment; filename="annonces.json"`)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(file)

}

func ImportAnnonces(w http.ResponseWriter, r *http.Request) {

	var annonces = []models.Annonce{}

	err := json.NewDecoder(r.Body).Decode(&annonces)

	if err != nil {
		http.Error(w, "erreur decodage annonces", http.StatusBadRequest)
		return
	}

	if len(annonces) == 0 {
		http.Error(w, "annonce vide", http.StatusBadRequest)
		return
	}

	err = database.ImportAnnonces(r.Context(), annonces)

	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			http.Error(w, "Une annonce possède déjà cet ID", http.StatusConflict)
			return
		}

		http.Error(w, "Erreur lors de l'import", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]int{
		"annonces_importees": len(annonces),
	})

}

func DeleteAnnonceById(w http.ResponseWriter, r *http.Request) {

	ctx := r.Context()

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		http.Error(w, "erreur recuperation id", 400)
		return
	}

	res, err := database.DeleteAnnonceByID(ctx, id)

	if err != nil {
		http.Error(w, "erreur suppression bdd", 400)
		return
	}

	if res == 0 {
		http.Error(w, "Annonce introuvable", 404)
		return
	}
	w.WriteHeader(http.StatusNoContent)

}

func GetStats(w http.ResponseWriter, r *http.Request) {
	stats := map[string]interface{}{
		"total_annonces":  20,
		"prix_moyen":      262500,
		"surface_moyenne": 82.5,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)

}

func UpdateAnnonce(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Id invalide", http.StatusBadRequest)
		return
	}

	var annonce models.Annonce
	if err := json.NewDecoder(r.Body).Decode(&annonce); err != nil {
		http.Error(w, "Erreur de décodage JSON", http.StatusBadRequest)
		return
	}

	if annonce.Titre == "" || annonce.Ville == "" || len(annonce.CodePostal) != 5 ||
		annonce.Surface <= 0 || annonce.Prix <= 0 ||
		(annonce.Type != "appartement" && annonce.Type != "maison") {
		http.Error(w, "Un PUT doit contenir tous les champs : titre, ville, code_postal, surface, prix, type", http.StatusBadRequest)
		return
	}
	annonce.ID = id

	res, err := database.UpdateAnnonce(ctx, annonce)
	if err != nil {
		http.Error(w, "Erreur lors de la mise à jour de l'annonce", http.StatusInternalServerError)
		return
	}

	if res == 0 {
		http.Error(w, "Annonce introuvable", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
