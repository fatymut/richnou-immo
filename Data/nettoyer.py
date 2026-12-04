import json

with open("Data/gares_geocodees.json", "r", encoding="utf-8") as fichier:
    gares = json.load(fichier)

etablissements = []

for gare in gares:
    position = gare["position_geographique"]
    adresse = gare["adresse"]

    if not position or not adresse:
        print("Gare ignored, donnees manquants :", gare["nom"])
        continue

    etablissement = {
        "id": gare["id"],
        "titre": gare["nom"],
        "categorie": "gare",
        "position": {
            "lon": round(position["lon"], 6),
            "lat": round(position["lat"], 6),
        },
        "adresse": {
            "rue": adresse["rue"],
            "code_postal": adresse["code_postal"],
            "ville": adresse["ville"],
            "departement": "31",
        },
    }

    etablissements.append(etablissement)

print("Gares normalisees :", len(etablissements))


with open("Data/mairies.json", "r", encoding="utf-8") as fichier:
    mairies = json.load(fichier)

nombre_mairies = 0

for mairie in mairies:
    adresses = json.loads(mairie["adresse"] or "[]")

    for adresse in adresses:
        if not adresse["longitude"] or not adresse["latitude"] or not adresse["code_postal"]:
            continue
        

        etablissement = {
            "id": mairie["id"],
            "titre": mairie["nom"],
            "categorie": "mairie",
            "position": {
                "lon": round(float(adresse["longitude"]), 6),
                "lat": round(float(adresse["latitude"]), 6),
            },
            "adresse": {
                "rue": adresse["numero_voie"],
                "code_postal": adresse["code_postal"],
                "ville": adresse["nom_commune"],
                "departement": "31",
            },
        }

        etablissements.append(etablissement)
        nombre_mairies += 1
        break

print("Mairies normalisees :", nombre_mairies, "/", len(mairies))

with open("Data/education.json", "r", encoding="utf-8") as fichier:
    ecoles = json.load(fichier)

categories = {
    "Ecole": "ecole",
    "Collège": "college",
    "Lycée": "lycee",
}

nombre_ecoles = 0

for ecole in ecoles:
    position = ecole.get("position")

    if not position or not ecole.get("code_postal"):
        continue

    etablissement = {
        "id": ecole["identifiant_de_l_etablissement"],
        "titre": ecole["nom_etablissement"],
        "categorie": categories[ecole["type_etablissement"]],
        "position": {
            "lon": round(position["lon"], 6),
            "lat": round(position["lat"], 6),
        },
        "adresse": {
            "rue": ecole.get("adresse_1") or "",
            "code_postal": ecole["code_postal"],
            "ville": ecole["nom_commune"],
            "departement": "31",
        },
    }

    etablissements.append(etablissement)
    nombre_ecoles += 1

print("Etablissements normalises :", nombre_ecoles, "/", len(ecoles))

with open("Data/etablissements.json", "w", encoding="utf-8") as fichier:
    json.dump(etablissements, fichier, ensure_ascii=False, indent=2)

print("Total normalise :", len(etablissements))
print("Fichier cree : Data/etablissements.json")