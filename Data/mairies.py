import json
import requests

URL = (
    "https://api-lannuaire.service-public.gouv.fr/api/explore/v2.1/"
    "catalog/datasets/api-lannuaire-administration/records"
)

mairies = []
offset = 0

while True:
    params = {
        "where": 'pivot LIKE "mairie" AND startswith(code_insee_commune, "31")',
        "limit": 100,
        "offset": offset,
        "order_by": "id",
    }

    response = requests.get(URL, params=params, timeout=30)
    response.raise_for_status()
    data = response.json()
    page = data["results"]

    mairies.extend(page)

    offset = offset + len(page)
    if not page or offset >= data["total_count"]:
        break

with open("Data/mairies.json", "w", encoding="utf-8") as fichier:
    json.dump(mairies, fichier, ensure_ascii=False, indent=2)

print("Total de mairies :", len(mairies))
print("Fichier créé : Data/mairies.json")