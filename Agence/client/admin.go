
package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
)

func ExporterAnnonces() {

	req, err := http.NewRequest(
		"GET",
		"http://localhost:8080/admin/export",
		nil,
	)
	if err != nil {
		fmt.Println("Erreur de creation de la requete :", err)
		return
	}

	req.Header.Set("Authorization", "Bearer "+tokenSession)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("Erreur lors de l'export :", err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Println("Export refuse Statut HTTP :", resp.StatusCode)
		return
	}

	fichier, err := os.Create("annonces_export.json")
	if err != nil {
		fmt.Println("Erreur de creation du fichier :", err)
		return
	}
	defer fichier.Close()

	_, err = io.Copy(fichier, resp.Body)
	if err != nil {
		fmt.Println("Erreur ecriture du fichier :", err)
		return
	}

	fmt.Println("Export reussi : annonces_export.json")
}

func ImporterAnnonces() {

	var chemin string

	fmt.Print("Nom du fichier JSON à importer : ")
	fmt.Scanln(&chemin)

	data, err := os.ReadFile(chemin)
	if err != nil {
		fmt.Println("Impossible de lire le fichier :", err)
		return
	}

	req, err := http.NewRequest(
		"POST",
		"http://localhost:8080/admin/import",
		bytes.NewReader(data),
	)
	if err != nil {
		fmt.Println("Erreur de creation de la requête :", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+tokenSession)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println("Erreur import :", err)
		return
	}
	defer resp.Body.Close()

	reponse, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Erreur de lecture de la réponse :", err)
		return
	}

	if resp.StatusCode != http.StatusCreated {
		fmt.Println("Import refuse  Statut HTTP :", resp.StatusCode)
		fmt.Println(string(reponse))
		return
	}

	fmt.Println("Import réussi !")
	fmt.Println(string(reponse))
}
