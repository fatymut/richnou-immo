# Richnou Immo

Projet ESGI (groupe 09) sur les annonces immobilières en Haute-Garonne. Agence affiche les annonces. Réseau fournit les écoles, les mairies et les gares proches, selon le code postal.

## Lancer le projet

Il faut Docker avec Compose, Python 3 et Go. Depuis la racine du projet :

```bash
docker build -t richnou-reseau ./Reseau
docker compose up -d mongodb-agence mongodb-reseau reseau-rest reseau-grpc
```

Préparer l’environnement Python :

```bash
python3 -m venv .venv
source .venv/bin/activate
python -m pip install -r Data/requirements.txt
```

Si `Data/etablissements.json` est absent, le créer en suivant les étapes du [dossier Data](Data/README.md). Puis importer les établissements :

```bash
python Data/import_data.py
```

Aller dans `Agence`. Lancer le script d’insertion une seule fois si la base des annonces est vide, puis démarrer le serveur.

```bash
cd Agence
MONGO_URI=mongodb://127.0.0.1:27017 go run ./scripts/seed.go
MONGO_URI=mongodb://127.0.0.1:27017 go run .
```

## Tester une annonce

Laisser le serveur tourner et lancer cette commande dans un autre terminal :

```bash
curl -i http://127.0.0.1:8080/annonces/1
```

Avec les données de démonstration, la réponse est `200 OK`. Elle contient l’annonce de Toulouse (`31000`) et 65 établissements récupérés par gRPC.

Voir aussi les README [Agence](Agence/README.md) et [Réseau](Reseau/README.md).
