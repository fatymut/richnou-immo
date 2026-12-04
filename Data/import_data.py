import json

from pymongo import MongoClient

with open("Data/etablissements.json", "r", encoding="utf-8") as fichier:
    etablissements = json.load(fichier)

with MongoClient("mongodb://127.0.0.1:27018") as client:
    base = client["richnou_reseau"]
    collection = base["etablissements"]

    for etablissement in etablissements:
        etablissement["_id"] = etablissement["id"]

        collection.replace_one(
            {"_id": etablissement["_id"]},
            etablissement,
            upsert=True,
        )

    print("Docs envoyes dans MongoDB :", collection.count_documents({}))