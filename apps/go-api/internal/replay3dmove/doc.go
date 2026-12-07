// Package replay3dmove — LE DÉPLACEMENT DU DOSSIER DES FICHIERS 3D (`levelup replay3d move`).
//
// Le dossier des fichiers 3D (réglage `replay_3d.dossier`, par défaut `<données>/cache/replay3d`) porte les cartes,
// les matchs et les bibliothèques de la scène : des gigaoctets qui se reconstruisent, mais lentement. Deux serveurs
// peuvent le partager. Changer le réglage ne déplace rien ; ce paquet est le geste qui déplace, ou qui rejoint un
// dossier existant :
//
//   - [Deplacer] copie le dossier vers une cible absente ou vide, vérifie la copie, pose le réglage, puis retire
//     l'origine ;
//   - [Adopter] pose seulement le réglage sur un dossier 3D qui existe déjà (second serveur), sans rien copier.
//
// GARANTIES. Aucune scène ouverte, dans ce serveur comme dans un autre, ni à l'origine ni à la cible (verrou de
// présence, [port.Scene3DPresence]) ; cible absente ou vide ; un marqueur de reprise dans la cible pendant tout le
// geste ; aucun lien suivi (un lien dans l'arbre est refusé avant toute écriture) ; chaque fichier copié sous un nom
// temporaire puis renommé ; un nombre de fichiers et des tailles vérifiés avant le réglage ; le réglage posé à la
// fin seulement, l'origine retirée après lui, et le marqueur en dernier.
//
// REPRISE DU RETRAIT. Une fois le réglage posé, le marqueur le dit (seconde ligne) : la cible est alors le dossier en
// service, et une reprise du seul retrait de l'origine ne rejoue pas l'inclusion de l'origine dans la cible, que
// l'application a pu modifier entre-temps (carte retirée, carte reconstruite). Un marqueur sans cette ligne, laissé
// par un arrêt avant le réglage, garde le contrôle strict.
//
// CE QUI NE VOYAGE PAS. Le sous-dossier des verrous (il se recrée à l'ouverture) et les anciens fichiers de file et
// d'index que d'anciennes versions rangeaient à la racine : la file et l'index sont ceux d'un serveur, ils vivent
// dans son dossier d'état et jamais dans le dossier des fichiers 3D. Ces anciens fichiers restent à l'origine et le
// rapport les signale.
//
// C'est un geste de l'utilisateur, jamais du programme : aucun démarrage, aucune tâche de fond ne l'appelle
// (garde-rail `archlint/no_auto_replay3d_move_test.go`).
package replay3dmove
