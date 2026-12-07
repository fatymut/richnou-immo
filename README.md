
# Richnou Immo

Projet ESGI développé en groupe, permettant de consulter des annonces immobilières en Haute-Garonne et de récupérer les établissements présents dans le même secteur.

## Architecture

Le projet est composé de deux microservices :

- **Agence (Go)** : API REST qui gère les annonces immobilières, les recherches, la pagination, l'authentification JWT et les fonctionnalités administrateur.
- **Réseau (Python)** : service qui récupère et met à disposition les établissements (écoles, collèges, lycées, mairies et gares) depuis MongoDB.

Les deux microservices communiquent avec **gRPC**, à partir du contrat défini dans `proto/reseau.proto`.

Chaque microservice possède sa propre base MongoDB.

## Technologies

- Go : API REST Agence et client CLI
- Python : services Réseau
- Flask : API REST Réseau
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

Après l'importation, la base contient 1 779 établissements uniques.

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

Les comptes de démonstration sont :

- Administrateur : `admin`
- Vendeur : `vendeur`

Revenir ensuite à la racine du projet.

Ces commandes nécessitent une installation locale de Go compatible avec le fichier `Agence/go.mod`.

Le script d'insertion des annonces ne doit pas être relancé si les annonces existent déjà, afin d'éviter les erreurs de doublons.

## Endpoints Agence

L'API Agence est accessible sur `http://localhost:8080`.

| Méthode | Route | Description | Accès |
|---|---|---|---|
| GET | `/health` | Vérification de l'API | Public |
| POST | `/login` | Authentification et génération du JWT | Public |
| GET | `/annonces` | Liste des annonces avec filtres, tri et pagination | Connecté |
| GET | `/annonces/{id}` | Détail d'une annonce et établissements du secteur | Connecté |
| GET | `/admin/export` | Export des annonces | Admin |
| POST | `/admin/import` | Import des annonces | Admin |
| DELETE | `/admin/annonces/{id}` | Suppression d'une annonce | Admin |
| PUT | `/admin/annonces/{id}` | Modification d'une annonce | Admin |
| GET | `/admin/stats` | Statistiques de démonstration | Admin |

### Sécurité des routes

Les routes `/health` et `/login` sont publiques.

Les routes `/annonces` et `/annonces/{id}` nécessitent un token JWT valide.

Un vendeur ou un administrateur connecté peut consulter les annonces.

Les routes `/admin` sont réservées aux administrateurs.

Deux middlewares permettent de contrôler les accès :

- `AuthMiddleware` : vérifie la présence et la validité du JWT.
- `RequireRole` : vérifie que l'utilisateur possède le rôle administrateur.

Le JWT doit être envoyé dans l'en-tête HTTP :

```http
Authorization: Bearer TOKEN_JWT
```

### Recherche et pagination

La route `GET /annonces` permet de rechercher des annonces avec plusieurs paramètres :

- `ville`
- `prix_min`
- `prix_max`
- `surface_min`
- `type`
- `page`
- `limit`
- `sort`

Exemple :

```http
GET /annonces?ville=Toulouse&page=1&limit=5&sort=-prix
```

La route nécessite un JWT valide.

## Endpoints Réseau

Le service REST Python est accessible sur le port `8000`.

Exemple :

```http
GET http://localhost:8000/villes/31000/etablissements
```

Cette route permet de récupérer les établissements correspondant à un code postal.

Elle valide le code postal, interroge MongoDB et renvoie les résultats au format JSON.

Le serveur gRPC Python utilise le port `50051` et expose la méthode :

```text
ReseauService.GetEtablissements
```

Cette méthode reçoit un code postal dans un message `CodePostalRequest` et renvoie les établissements dans un message `EtablissementsResponse`.

## Communication gRPC

Lorsqu'un utilisateur connecté consulte une annonce :

```http
GET http://localhost:8080/annonces/1
Authorization: Bearer TOKEN_JWT
```

1. Agence vérifie le token JWT.
2. Agence recherche l'annonce dans MongoDB Agence.
3. Agence récupère le code postal de l'annonce.
4. Le client gRPC Go appelle `GetEtablissements` sur Réseau Python.
5. Réseau recherche les établissements dans MongoDB Réseau.
6. Réseau renvoie les établissements au format Protobuf.
7. Agence conserve au maximum deux établissements par catégorie.
8. Agence construit une réponse JSON contenant l'annonce et les établissements sélectionnés.

Les catégories sont :

- `gare`
- `mairie`
- `ecole`
- `college`
- `lycee`

La réponse contient donc au maximum 10 établissements, selon les catégories disponibles.

Cette limitation est réalisée côté Agence après l'appel gRPC. Le service Réseau continue de renvoyer tous les établissements correspondant au code postal.

Dans Docker Compose, Agence contacte le serveur Python avec l'adresse `reseau-grpc:50051`.

Si le service Réseau est indisponible, Agence renvoie une erreur HTTP `502 Bad Gateway`.

## Client CLI

Un client en ligne de commande développé en Go est disponible dans `Agence/client`.

Depuis le dossier Agence :

```bash
go run ./client
```

Le client propose les fonctionnalités suivantes :

1. Se connecter avec un compte vendeur ou administrateur.
2. Afficher les annonces.
3. Rechercher des annonces avec des filtres.
4. Exporter les annonces au format JSON (admin).
5. Importer des annonces depuis un fichier JSON (admin).
6. Quitter.

Les requêtes utilisent le JWT obtenu lors de la connexion.

Les opérations d'import et d'export sont réservées aux administrateurs.

L'export crée un fichier `annonces_export.json` dans le dossier depuis lequel le client est lancé.

L'import lit un fichier JSON contenant une liste d'annonces et l'envoie à l'API Agence.

## Tests

Vérifier l'API Agence :

```bash
curl -i http://localhost:8080/health
```

Vérifier la protection des annonces sans JWT :

```bash
curl -i http://localhost:8080/annonces
```

Résultat attendu : `401 Unauthorized`.

Pour consulter les annonces avec un JWT :

```bash
curl -i http://localhost:8080/annonces \
  -H "Authorization: Bearer TOKEN_JWT"
```

Tester l'intégration gRPC :

```bash
curl -i http://localhost:8080/annonces/1 \
  -H "Authorization: Bearer TOKEN_JWT"
```

Tester une annonce inexistante :

```bash
curl -i http://localhost:8080/annonces/999999 \
  -H "Authorization: Bearer TOKEN_JWT"
```

Tester le service REST Réseau :

```bash
curl -i http://localhost:8000/villes/31000/etablissements
```

Un fichier `Richnou_Immo_Demo_Soutenance.http` est également disponible pour les tests depuis VS Code avec REST Client.

Ce fichier permet de tester les routes publiques, les routes protégées, la communication gRPC, les erreurs HTTP et les fonctionnalités administrateur.

## Gestion des erreurs

- `400 Bad Request` : requête invalide.
- `401 Unauthorized` : authentification absente ou invalide.
- `403 Forbidden` : rôle insuffisant.
- `404 Not Found` : annonce inexistante.
- `409 Conflict` : identifiant déjà utilisé lors de l'import.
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
