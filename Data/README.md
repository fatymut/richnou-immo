# Data

Les scripts récupèrent les écoles, les collèges, les lycées, les mairies et les gares de Haute-Garonne. Ils retrouvent aussi l’adresse des gares à partir de leurs coordonnées.

## Préparer les données

Depuis la racine du projet, avec l’environnement Python du [README principal](../README.md) :

```bash
python Data/education.py
python Data/mairies.py
python Data/gares.py
python Data/geocodage.py
python Data/nettoyer.py
```

Le dernier script crée `Data/etablissements.json`.

## Importer dans MongoDB

```bash
docker compose up -d mongodb-reseau
python Data/import_data.py
```

Le jeu de données de démonstration donne 1 779 documents dans MongoDB. Deux entrées du fichier JSON ont le même identifiant.
