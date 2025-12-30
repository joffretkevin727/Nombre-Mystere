# Projet Nombre Mystère

Ce projet est une application web interactive de jeu de devinettes développée en **Go**. Le but est de trouver un nombre généré aléatoirement entre deux bornes définies par l'utilisateur via une interface fluide et réactive.

---

## 🚀 Fonctionnalités
* **Configuration personnalisée** : L'utilisateur définit lui-même l'intervalle de recherche (minimum et maximum) dès le départ.
* **Validation intelligente** : Utilisation de contraintes HTML pour bloquer la saisie de nombres négatifs ou hors de l'intervalle durant le jeu.
* **Indices en temps réel** : Le programme guide l'utilisateur après chaque essai en indiquant si le nombre mystère est "Plus grand" ou "Plus petit".
* **Compteur de tentatives** : Suivi précis du nombre d'essais nécessaires pour trouver la solution, affiché dynamiquement.
* **Interface Moderne** : Design soigné avec retour visuel (bordures rouges pour les erreurs, boîtes de score vertes pour la victoire).

---

## 🛠️ Technologies utilisées
* **Backend** : Go (Golang) .
* **Frontend** : HTML et CSS .

---

## 📁 Structure du projet
```text
Nombre-Mystere/
├── controller/
│   └── controller.go        # Logique métier et gestion des requêtes
├── router/
│   └── router.go            # Configuration des routes et ressources statiques
├── structure/
│   └── structure.go         # Définition du modèle de données (PageData)
├── static/
│   └── style.css            # Mise en page et design responsive
├── template/
│   ├── home.html
│   └── nombremystere.html   # Interface utilisateur via Go Templates
└── main.go                  # Point d'entrée de l'application

🛠️ Installation et Lancement
1. Cloner le dépôt :
    git clone https://github.com/joffretkevin727/Nombre-Mystere.git

2. Lancer le serveur :
    cd .\Nombre-Mystere\
    go run main.go

3. Accéder à l'application :
    Rendez-vous sur http://localhost:8080/home
