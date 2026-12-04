from flask import Flask, jsonify
from pymongo import MongoClient
import os 

MONGO_URI = os.getenv("MONGO_URI", "mongodb://127.0.0.1:27018")
HOST = os.getenv("HOST", "127.0.0.1")

app = Flask(__name__)

client = MongoClient(MONGO_URI)
collection = client["richnou_reseau"]["etablissements"]


@app.get("/villes/<code_postal>/etablissements")
def lire_etablissements(code_postal):
    if len(code_postal) != 5 or not code_postal.isdigit():
        return jsonify({"erreur": "Le code postal doit avoiur 5 chiffres."}), 400

    documents = collection.find(
        {"adresse.code_postal": code_postal},
        {"_id": 0},
    )

    etablissements = list(documents)
    return jsonify(etablissements)


app.run(host=HOST, port=8000)