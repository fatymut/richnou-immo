
# Richnou Immo - API Agence

API REST développée en Go pour consulter et gérer des annonces immobilières en Haute-Garonne.

Le microservice Agence communique avec le microservice Réseau Python grâce à gRPC pour récupérer les établissements correspondant au code postal d'une annonce.

## Technologies

- Go
- MongoDB
- Docker et Docker Compose
- JWT pour l'authentification
- bcrypt pour les mots de passe
- gRPC et Protocol Buffers

## Fonctionnalités

- Liste des annonces immobilières
- Consultation d'une annonce par ID
- Recherche par ville, prix, surface et type
- Pagination et tri
- Authentification JWT pour les vendeurs et administrateurs
- Protection des routes avec des middlewares
- Import et export JSON réservés à l'administrateur
- Modification et suppression des annonces par l'administrateur
- Communication gRPC avec Réseau
- Limitation à deux établissements par catégorie
- Client CLI développé en Go

## Architecture

Le code est organisé dans plusieurs dossiers :

- `routes` : déclaration des routes HTTP.
- `handler` : traitement des requêtes HTTP.
- `database` : interactions avec MongoDB.
- `models` : structures représentant les annonces.
- `middleware` : authentification JWT et vérification des rôles.
- `grpc` : client permettant de communiquer avec Réseau.
- `proto` : fichiers Go générés depuis le contrat Protobuf.
- `client` : application en ligne de commande.
- `scripts` : initialisation des annonces et utilisateurs.

## Démarrage avec Docker

Depuis la racine du projet :

```bash
docker build -t richnou-reseau ./Reseau
docker compose up -d --build
```

L'API Agence est accessible sur :

```text
http://localhost:8080
```

Vérifier son fonctionnement :

```bash
curl http://localhost:8080/health
```

## Initialisation des données

Depuis le dossier `Agence`, lorsque MongoDB Agence est démarré :

```bash
MONGO_URI=mongodb://localhost:27017 go run ./scripts/seed.go
```

Cette commande insère les annonces de démonstration.

Pour créer les utilisateurs :

```bash
MONGO_URI=mongodb://localhost:27017 go run ./scripts/seed_users
```

Ne pas relancer l'import des annonces si elles existent déjà afin d'éviter les erreurs liées aux identifiants en doublon.

## Endpoints REST

| Méthode | Endpoint | Description | Accès |
|---|---|---|---|
| GET | `/health` | Vérifier le serveur | Public |
| POST | `/login` | Authentification | Public |
| GET | `/annonces` | Lister et rechercher les annonces | Connecté |
| GET | `/annonces/{id}` | Consulter une annonce et ses établissements | Connecté |
| GET | `/admin/export` | Exporter les annonces | Admin |
| POST | `/admin/import` | Importer des annonces | Admin |
| PUT | `/admin/annonces/{id}` | Modifier une annonce | Admin |
| DELETE | `/admin/annonces/{id}` | Supprimer une annonce | Admin |
| GET | `/admin/stats` | Afficher les statistiques | Admin |

## Authentification JWT

Les routes `/health` et `/login` sont accessibles sans authentification.

Pour consulter les annonces, l'utilisateur doit être connecté avec un token JWT valide.

Les comptes vendeur et administrateur peuvent consulter les annonces.

Les opérations administrateur nécessitent le rôle `admin`.

Deux middlewares sont utilisés :

### AuthMiddleware

Ce middleware vérifie le token JWT envoyé dans l'en-tête `Authorization`.

Si le token est absent ou invalide, il renvoie une erreur `401 Unauthorized`.

### RequireRole

Ce middleware vérifie le rôle de l'utilisateur authentifié.

Si l'utilisateur ne possède pas le rôle demandé, il renvoie une erreur `403 Forbidden`.

Les routes administrateur utilisent les deux middlewares.

## Paramètres de recherche

La route `/annonces` accepte les paramètres suivants :

- `ville`
- `prix_min`
- `prix_max`
- `surface_min`
- `type`
- `page`
- `limit`
- `sort`

Exemple :

```bash
curl "http://localhost:8080/annonces?ville=Toulouse&limit=5&sort=-prix" \
  -H "Authorization: Bearer TOKEN_JWT"
```

Le paramètre `limit` accepte une valeur comprise entre 1 et 10.

## Intégration gRPC

Lorsqu'un utilisateur consulte une annonce par son ID, Agence récupère le code postal de cette annonce.

Le client gRPC Go appelle ensuite la méthode `GetEtablissements` du microservice Réseau Python.

Réseau interroge sa base MongoDB et renvoie les établissements correspondant au code postal sous forme de messages Protobuf.

Agence parcourt les établissements reçus et utilise une `map[string]int` pour compter les résultats par catégorie.

Elle conserve au maximum deux établissements de chaque catégorie :

- Gare
- Mairie
- École
- Collège
- Lycée

Cette limitation permet de réduire la quantité de données affichées dans la réponse HTTP.

La réponse JSON contient l'annonce et les établissements sélectionnés.

Si le serveur Réseau est indisponible, Agence renvoie une erreur HTTP `502 Bad Gateway`.

## Client CLI

Un client en ligne de commande développé en Go est disponible dans le dossier `Agence/client`.

Pour le lancer depuis le dossier `Agence` :

```bash
go run ./client
```

Le client propose le menu suivant :

```text
RICHNOU IMMO

1. Se connecter
2. Afficher les annonces
3. Rechercher des annonces
4. Exporter les annonces (admin)
5. Importer des annonces (admin)
6. Quitter
```

### Connexion

Le client permet de se connecter avec un compte vendeur ou administrateur.

Après une connexion réussie, le JWT est conservé dans la variable `tokenSession`.

Le token est envoyé dans les requêtes HTTP avec l'en-tête :

```http
Authorization: Bearer TOKEN_JWT
```

### Affichage et recherche

Les options 2 et 3 nécessitent une connexion.

Le client peut afficher les annonces et effectuer une recherche avec différents filtres.

Il peut également récupérer le détail d'une annonce et afficher les établissements associés, grâce à la communication gRPC entre Agence et Réseau.

### Export des annonces

L'option 4 permet à un administrateur d'exporter les annonces depuis l'API :

```http
GET /admin/export
```

Le résultat est enregistré dans un fichier :

```text
annonces_export.json
```

Ce fichier est créé dans le dossier de lancement du client.

### Import des annonces

L'option 5 permet à un administrateur d'importer des annonces depuis un fichier JSON.

Le client lit le fichier avec `os.ReadFile`, puis envoie son contenu à l'API :

```http
POST /admin/import
```

Le JSON doit contenir une liste d'annonces.

Si une annonce possède un identifiant déjà utilisé, l'import peut être refusé avec une erreur `409 Conflict`.

### Contrôle des accès

Les utilisateurs non connectés ne peuvent pas consulter les annonces depuis le menu CLI.

Les opérations d'import et d'export sont protégées côté serveur par `AuthMiddleware` et `RequireRole`.

Un vendeur connecté peut consulter les annonces, mais ne peut pas accéder aux fonctions administrateur.

## Tests

Un fichier `Richnou_Immo_Demo_Soutenance.http` est disponible à la racine du projet.

Il permet de tester les fonctionnalités avec REST Client dans VS Code :

- Vérification du serveur
- Connexion vendeur et administrateur
- Consultation des annonces avec JWT
- Recherche, filtres, tri et pagination
- Consultation d'une annonce enrichie par gRPC
- API REST Réseau
- Import et export
- Modification et suppression
- Gestion des erreurs HTTP

## Arrêter Docker

Depuis la racine du projet :

```bash
docker compose down
```

Les données MongoDB restent conservées dans les volumes Docker.
