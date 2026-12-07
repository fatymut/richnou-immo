
package main

import "fmt"

func main() {

	for {
		fmt.Println("\n     RICHNOU IMMO     \n")
		fmt.Println("1. Se connecter")
		fmt.Println("2. Afficher les annonces")
		fmt.Println("3. Rechercher des annonces")
		fmt.Println("4. Exporter les annonces (admin)")
		fmt.Println("5. Importer des annonces (admin)")
		fmt.Println("6. Quitter")

		var choix int

		fmt.Print("\nVotre choix : ")
		fmt.Scanln(&choix)

		switch choix {

		case 1:
			Login()

			if tokenSession != "" {
				fmt.Println("Session active : oui")
			} else {
				fmt.Println("Session active : non")
			}

		case 2:
			if tokenSession == "" {
				fmt.Println("Vous devez vous connecter.")
				break
			}

			AfficherAnnonces("http://localhost:8080/annonces")

		case 3:
			if tokenSession == "" {
				fmt.Println("Vous devez vous connecter.")
				break
			}

			RechercherAnnonces()

		case 4:
			if tokenSession == "" {
				fmt.Println("Vous devez vous connecter.")
				break
			}

			ExporterAnnonces()

		case 5:
			if tokenSession == "" {
				fmt.Println("Vous devez vous connecter.")
				break
			}

			ImporterAnnonces()

		case 6:
			fmt.Println("Au revoir !")
			return

		default:
			fmt.Println("Choix invalide")
		}
	}
}
