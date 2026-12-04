import json
import requests

URL = (
    "https://ressources.data.sncf.com/api/explore/v2.1/"
    "catalog/datasets/gares-de-voyageurs/records"
)

gares = []
offset = 0

while True:
    params = {
        "where": 'startswith(codeinsee, "31")',
        "limit": 100,
        "offset": offset,
        "order_by": "id",
    }

    response = requests.get(URL, params=params, timeout=30)
    response.raise_for_status()
    data = response.json()
    page = data["results"]

    gares.extend(page)

    offset = offset + len(page)
    if not page or offset >= data["total_count"]:
        break

with open("Data/gares.json", "w", encoding="utf-8") as fichier:
    json.dump(gares, fichier, ensure_ascii=False, indent=2)

print("Total de gares enregistrées :", len(gares))
print("Fichier créé : Data/gares.json")