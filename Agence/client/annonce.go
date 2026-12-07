
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"richnou-immo/agence/models"
	reseau "richnou-immo/agence/proto"
)

func AfficherAnnonces(address string) {

	req, err := http.NewRequest("GET", address, nil)
	if err != nil {
		fmt.Println("Erreur de création de la requête :", err)
		return
	}

	req.Header.Set("Authorization", "Bearer "+tokenSession)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("Erreur de récupération des annonces :", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Println("Erreur HTTP :", resp.StatusCode)
		return
	}

	var resultat struct {
		Annonces []models.Annonce `json:"annonces"`
	}

	err = json.NewDecoder(resp.Body).Decode(&resultat)
	if err != nil {
		fmt.Println("Erreur de décodage JSON :", err)
		return
	}

	annonces := resultat.Annonces

	if len(annonces) == 0 {
		fmt.Println("Aucune annonce trouvée.")
		return
	}

	for _, annonce := range annonces {
		fmt.Printf(
			"ID : %d | Titre : %s | Description : %s | Ville : %s | Prix : %.2f €\n",
			annonce.ID,
			annonce.Titre,
			annonce.Description,
			annonce.Ville,
			annonce.Prix,
		)
	}
}

func AfficherUneAnnonce(address string) {

	req, err := http.NewRequest("GET", address, nil)
	if err != nil {
		fmt.Println("Erreur de création de la requête :", err)
		return
	}

	req.Header.Set("Authorization", "Bearer "+tokenSession)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("Erreur de récupération de l'annonce :", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Println("Erreur HTTP :", resp.StatusCode)
		return
	}

	var resultat struct {
		Annonce        models.Annonce        `json:"annonce"`
		Etablissements []reseau.Etablissement `json:"etablissements"`
	}

	err = json.NewDecoder(resp.Body).Decode(&resultat)
	if err != nil {
		fmt.Println("Erreur de décodage JSON :", err)
		return
	}

	annonce := resultat.Annonce

	fmt.Printf(
		"ID : %d | Titre : %s | Description : %s | Ville : %s | Prix : %.2f €\n",
		annonce.ID,
		annonce.Titre,
		annonce.Description,
		annonce.Ville,
		annonce.Prix,
	)

	fmt.Println("\nÉtablissements à proximité :")

	if len(resultat.Etablissements) == 0 {
		fmt.Println("Aucun établissement trouvé.")
		return
	}

	for _, etablissement := range resultat.Etablissements {
		fmt.Printf(
			"Titre : %s | Catégorie : %s\n",
			etablissement.Titre,
			etablissement.Categorie,
		)
	}
}

func RechercherAnnonces() {

	var ville string
	var prixMax string
	var surfaceMin string
	var page string
	var limit string
	var sort string
	var id string

	fmt.Print("ID recherché : ")
	fmt.Scanln(&id)

	if id != "" {
		AfficherAnnonceParID(id)
		return
	}

	fmt.Print("Ville recherchée : ")
	fmt.Scanln(&ville)

	fmt.Print("Prix max : ")
	fmt.Scanln(&prixMax)

	fmt.Print("Surface minimum : ")
	fmt.Scanln(&surfaceMin)

	fmt.Print("Page : ")
	fmt.Scanln(&page)

	fmt.Print("Limit : ")
	fmt.Scanln(&limit)

	fmt.Print("Sort : ")
	fmt.Scanln(&sort)

	filtres := url.Values{}

	if ville != "" {
		filtres.Set("ville", ville)
	}
	if prixMax != "" {
		filtres.Set("prix_max", prixMax)
	}
	if surfaceMin != "" {
		filtres.Set("surface_min", surfaceMin)
	}
	if page != "" {
		filtres.Set("page", page)
	}
	if limit != "" {
		filtres.Set("limit", limit)
	}
	if sort != "" {
		filtres.Set("sort", sort)
	}

	adresse := "http://localhost:8080/annonces"

	if len(filtres) > 0 {
		adresse += "?" + filtres.Encode()
	}

	fmt.Println("URL générée :", adresse)

	AfficherAnnonces(adresse)
}

func AfficherAnnonceParID(id string) {

	adresse := "http://localhost:8080/annonces/" + id

	AfficherUneAnnonce(adresse)
}

