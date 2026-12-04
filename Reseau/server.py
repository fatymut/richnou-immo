from concurrent import futures

import grpc
from pymongo import MongoClient

import reseau_pb2
import reseau_pb2_grpc
import os

MONGO_URI = os.getenv("MONGO_URI", "mongodb://127.0.0.1:27018")
HOST = os.getenv("HOST", "127.0.0.1")


class ReseauService(reseau_pb2_grpc.ReseauServiceServicer):
    def __init__(self, collection):
        self.collection = collection

    def GetEtablissements(self, request, context):
        code_postal = request.code_postal
        documents = self.collection.find({"adresse.code_postal": code_postal})

        etablissements = []

        for document in documents:
            adresse = document["adresse"]
            position = document["position"]

            etablissement = reseau_pb2.Etablissement(
                id=document["id"],
                titre=document["titre"],
                categorie=document["categorie"],
                longitude=position["lon"],
                latitude=position["lat"],
                rue=adresse["rue"],
                code_postal=adresse["code_postal"],
                ville=adresse["ville"],
                departement=adresse["departement"],
            )

            etablissements.append(etablissement)

        return reseau_pb2.EtablissementsResponse(
            etablissements=etablissements
        )


with MongoClient(MONGO_URI) as client:
    collection = client["richnou_reseau"]["etablissements"]

    serveur = grpc.server(futures.ThreadPoolExecutor(max_workers=4))
    reseau_pb2_grpc.add_ReseauServiceServicer_to_server(
        ReseauService(collection), serveur
    )

    serveur.add_insecure_port(f"{HOST}:50051")
    serveur.start()
    print(f"Serveur gRPC demarre sur le port 50051")
    serveur.wait_for_termination()