# Réseau

Réseau cherche les établissements dans MongoDB par code postal. Il propose une API REST et un service gRPC.

Lancer le projet et importer les données en suivant le [README principal](../README.md).

## Tester REST

```bash
curl -i http://127.0.0.1:8000/villes/31000/etablissements
```

La requête renvoie `200 OK` et la liste des établissements pour `31000`.

## Tester gRPC avec Postman

1. Créer une requête gRPC vers `127.0.0.1:50051` avec TLS désactivé.
2. Importer `proto/reseau.proto` dans **Service Definition**.
3. Choisir `GetEtablissements` et envoyer `{"code_postal": "31000"}`.

La requête renvoie `0 OK` avec une liste d’établissements.
