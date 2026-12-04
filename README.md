# Richnou Immo

Projet ESGI développé en groupe, permettant de consulter des annonces immobilières en Haute-Garonne et de récupérer les établissements présents dans le même secteur.

## Architecture

Le projet est composé de deux microservices :

- **Agence (Go)** : API REST qui gère les annonces immobilières, les recherches, la pagination, l'authentification JWT et les fonctionnalités administrateur.
- **Réseau (Python)** : service qui récupère les établissements (écoles, collèges, lycées, mairies et gares) depuis MongoDB.

Les deux microservices communiquent avec **gRPC**, à partir du contrat défini dans `proto/reseau.proto`.

Chaque microservice possède sa propre base MongoDB.

## Technologies

- Go : API REST Agence
- Python : services Réseau
- MongoDB : stockage des données
- gRPC et Protocol Buffers : communication entre microservices
- JWT et bcrypt : authentification et contrôle des accès
- Docker et Docker Compose : conteneurisation et orchestration

## Démarrage du projet

Docker Desktop doit être démarré.

Depuis la racine du projet, construire l'image Python :

```bash
docker build -t richnou-reseau ./Reseau
```

Puis démarrer les services :

```bash
docker compose up -d --build
```

Vérifier que les cinq conteneurs fonctionnent :

```bash
docker compose ps
```

Les services sont :

- `agence`
- `mongodb-agence`
- `mongodb-reseau`
- `reseau-rest`
- `reseau-grpc`

## Initialisation des données

### Données Réseau

Installer les dépendances Python nécessaires à l'importation depuis la racine :

```bash
python3 -m pip install -r Data/requirements.txt
```

Puis importer les établissements :

```bash
python3 Data/import_data.py
```

Le fichier `Data/etablissements.json` contient les établissements à importer dans la base `richnou_reseau`.

L'import utilise `replace_one` avec `upsert=True`, pour ajouter ou remplacer un établissement selon son identifiant.

### Données Agence

Si la base Agence est vide, les annonces peuvent être insérées depuis le dossier `Agence` :

```bash
cd Agence
MONGO_URI=mongodb://localhost:27017 go run ./scripts/seed.go
```

Pour initialiser les utilisateurs de démonstration :

```bash
MONGO_URI=mongodb://localhost:27017 go run ./scripts/seed_users
```

Revenir ensuite à la racine du projet.

Ces commandes nécessitent une installation locale de Go compatible avec le fichier `Agence/go.mod`.

## Endpoints Agence

L'API Agence est accessible sur `http://localhost:8080`.

| Méthode | Route | Description |
|---|---|---|
| GET | `/health` | Vérification de l'API |
| GET | `/annonces` | Liste des annonces avec filtres, tri et pagination |
| GET | `/annonces/{id}` | Détail d'une annonce et établissements du secteur |
| POST | `/login` | Authentification et génération du JWT |
| GET | `/admin/export` | Export des annonces |
| POST | `/admin/import` | Import des annonces |
| DELETE | `/admin/annonces/{id}` | Suppression d'une annonce |
| PUT | `/admin/annonces/{id}` | Modification d'une annonce |
| GET | `/admin/stats` | Statistiques de démonstration |

Les routes `/admin` sont protégées par les middlewares `AuthMiddleware` et `RequireRole`, qui vérifient le JWT et le rôle administrateur.

## Endpoints Réseau

Le service REST Python est accessible sur le port `8000`.

```http
GET http://localhost:8000/villes/31000/etablissements
```

Le serveur gRPC Python utilise le port `50051` et expose la méthode :

```text
ReseauService.GetEtablissements
```

Cette méthode reçoit un code postal et renvoie les établissements correspondants depuis MongoDB Réseau.

## Communication gRPC

Lorsqu'un client appelle :

```http
GET http://localhost:8080/annonces/1
```

1. Agence recherche l'annonce dans MongoDB Agence.
2. Agence récupère son code postal.
3. Le client gRPC Go appelle `GetEtablissements` sur Réseau Python.
4. Réseau recherche les établissements dans MongoDB Réseau.
5. Réseau renvoie les établissements au format Protobuf.
6. Agence construit une réponse JSON contenant l'annonce et les établissements.

Dans Docker Compose, Agence contacte directement le serveur Python avec l'adresse `reseau-grpc:50051`.

## Tests

Vérifier l'API Agence :

```bash
curl -i http://localhost:8080/health
```

Consulter les annonces :

```bash
curl -i http://localhost:8080/annonces
```

Tester l'intégration gRPC :

```bash
curl -i http://localhost:8080/annonces/1
```

Tester une annonce inexistante :

```bash
curl -i http://localhost:8080/annonces/999999
```

Tester le service REST Réseau :

```bash
curl -i http://localhost:8000/villes/31000/etablissements
```

Un fichier `Richnou_Immo_Demo_Soutenance.http` est également disponible pour les tests depuis VS Code avec REST Client.

## Gestion des erreurs

- `400 Bad Request` : requête invalide.
- `401 Unauthorized` : authentification absente ou invalide.
- `403 Forbidden` : rôle insuffisant.
- `404 Not Found` : annonce inexistante.
- `502 Bad Gateway` : service Réseau indisponible lors d'un appel gRPC.

## Arrêter le projet

```bash
docker compose down
```

Les données MongoDB restent conservées dans les volumes Docker.

## Documentation

- [Agence](Agence/README.md)
- [Réseau](Reseau/README.md)
- [Préparation des données](Data/README.md)