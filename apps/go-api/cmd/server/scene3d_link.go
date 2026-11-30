package main

// Lie l'adaptateur de la scène 3D au serveur : avec l'étiquette `scene3d` (build de l'application de
// bureau), le serveur compile et lie la scène et son code C++ ; sans elle, l'adaptateur est un
// bouchon. L'ouverture de l'hôte se câble avec le réglage du rejeu 3D ; cet import en tient la place
// jusque-là, et se retire quand un appel d'`internal/scene3d` entre dans le câblage.
import _ "levelup/go-api/internal/scene3d"
