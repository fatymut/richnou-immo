import json
import requests

URL = "https://data.geopf.fr/geocodage/reverse"

with open("Data/gares.json", "r", encoding="utf-8") as fichier:
    gares = json.load(fichier)

nombre_geocodees = 0

for gare in gares:
    gare["adresse"] = None
    position = gare["position_geographique"]

    if not position:
        print("Coordonnees manquants :", gare["nom"])
        continue

    params = {
        "lon": position["lon"],
        "lat": position["lat"],
        "index": "address",
        "citycode": gare["codeinsee"],
        "limit": 1,
    }

    response = requests.get(URL, params=params, timeout=30)
    response.raise_for_status()
    resultats = response.json()["features"]

    if not resultats:
        print("Adresse introuvable :", gare["nom"])
        continue

    adresse = resultats[0]["properties"]

    gare["adresse"] = {
        "rue": adresse["name"],
        "code_postal": adresse["postcode"],
        "ville": adresse["city"],
    }

    nombre_geocodees += 1

with open("Data/gares_geocodees.json", "w", encoding="utf-8") as fichier:
    json.dump(gares, fichier, ensure_ascii=False, indent=2)

print("Gares avec adresse :", nombre_geocodees, "/", len(gares))
print("Fichier cree : Data/gares_geocodees.json")