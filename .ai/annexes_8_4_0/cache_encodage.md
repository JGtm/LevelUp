# Cache d'encodage des textures : branchement, plafond, mesures (2026-12-29)

Dépôt `installation-08-wt-840-go`, branche `feat/amont-go`, un commit local, rien poussé.

## Correction de l'étude `vitesse_cartes.md`

Le cache N'EST PAS limité aux armes. Le serveur autonome et l'hôte le branchent sur toutes les
constructions, cartes et couches comprises (`serve_jobs.go`, depuis la 0.2.0, donc aussi dans notre
`v0.2.10-levelup.5` ; vérifié à `acb62008`). Seules les commandes `build-mesh` et `build-variant`
ne l'avaient pas, et l'étude a mesuré avec elles. Le gain annoncé (second mode 23,5 -> 4 s) est donc
DÉJÀ celui du serveur : la fusion ne l'ajoute pas. L'optimisation 1 de la section 4 de l'étude est à
retirer des « à faire ».

## Ce qui est fait

- `build-mesh` et `build-variant` utilisent le même cache.
- Plafond de 2 Gio (`EncodeCacheMaxBytes`). Il n'y en avait aucun, et aucun nettoyage. Passage en
  fond quand plus aucune construction n'utilise le dossier, arrêté dès qu'une reprend ; retire les
  entrées les moins récemment utilisées et les fichiers temporaires de plus de 6 h.
- Entrée tronquée ou illisible : refaite, journalisée (une ligne par construction).
- Écriture refusée, disque plein, ou moins de 1 Gio libre : plus d'écriture pour cette construction.
- `Usage` de l'hôte : nouveau champ `EncodeCache`, part de `Other` (les totaux de LevelUp ne
  changent pas). Suppression d'une carte ou d'un match : cache intact (testé).
- Test qui épingle la sortie de l'encodeur à la révision de la clé, et test que chaque réglage de
  l'encodeur entre dans la clé.

## Mesures

Commandes, qualité standard, 8 cœurs, une construction à la fois, charge 59 à 79 %, 9,7 à 13,3 Go
libres. « Sans cache » = exécutable de la tête d'origine. Un lancement par cas.

| Cas | Sans cache | Avec cache | sha256 (16 premiers) |
|---|---|---|---|
| Aquarius carte, cache vide | 12,7 s | 11,7 s | C5CE65C0990BDE2F (les trois) |
| Aquarius carte, reconstruite | 12,7 s | 6,2 s | idem |
| Solitude couche koth, cache vide | 30,2 s | 28,3 s | 750E4D2D44239099 (les trois) |
| Solitude couche koth, cache plein | 30,2 s | 2,9 s | idem |
| Solitude second mode (ctf) | 26,6 s | 3,7 s (processeur 6 s contre 192) | 63C90528F297F9E0 (les deux) |
| Fortitude couche ctf, après Solitude | 24,1 s | 14,5 s | 1F12F59245B34821 (les deux) |

Cache après ces constructions : 111 Mo, 1 152 fichiers. Aucun surcoût visible à cache vide.
Dossiers de mesure supprimés.

## Contrôles

`go build`, `go vet`, `genhostserver --check` verts ; tests verts sur texcompress, texdepot,
mapmesh, meshbuild, meshjobs, store, hostserver, theater. `cmd/infinite-theater-3d` : deux tests de
mise à jour automatique échouent (chemin court Windows dans le dossier temporaire), à l'identique
sur la tête d'origine.

## Limites

- Une construction en cours peut dépasser le plafond de ce qu'elle écrit.
- Deux serveurs : le nettoyage de l'un peut retirer une entrée pendant que l'autre construit ; elle
  est alors réencodée (déduit, non rejoué à deux processus).
- La place libre est lue une fois par construction.
- La mesure d'un nettoyage sur un dossier de 2 Gio n'a pas été faite.
