import requests
import json
import requests

URL = (
    "https://data.education.gouv.fr/api/explore/v2.1/catalog/datasets/"
    "fr-en-annuaire-education/records"
)


def recuperer_etablissements():
    categories = {"Ecole", "Collège", "Lycée"}
    etablissements = []
    offset = 0

    while True:
        params = {
            "refine": "code_departement:031",
            "limit": 100,
            "offset": offset,
            "order_by": "identifiant_de_l_etablissement",
        }

        response = requests.get(URL, params=params, timeout=30)
        response.raise_for_status()
        data = response.json()
        page = data["results"]

        for etablissement in page:
            if etablissement["type_etablissement"] in categories:
                etablissements.append(etablissement)

        offset = offset + len(page)
        if not page or offset >= data["total_count"]:
            break

    return etablissements


etablissements = recuperer_etablissements()
print("Total retenu :", len(etablissements))

for categorie in ("Ecole", "Collège", "Lycée"):
    nombre = 0

    for etablissement in etablissements:
        if etablissement["type_etablissement"] == categorie:
            nombre += 1

    print(categorie, ":", nombre)

with open("Data/education.json", "w", encoding="utf-8") as fichier:
    json.dump(etablissements, fichier, ensure_ascii=False, indent=2)

print("Fichier cree : Data/education.json")