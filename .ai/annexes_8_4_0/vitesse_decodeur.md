# Vitesse du décodeur : notre v1.12.2 contre la copie du contributeur (Hindsight)

Date : 2026-12-29. Étude en lecture seule : aucun dépôt modifié, aucun commit. Les essais ont tourné sur des copies jetables.
« vérifié » = relu dans le code ou sorti d'une commande de cette étude. « déduit » = raisonné sans preuve directe.

## 1. En bref

- **Pommes et poires ? En partie.** Les deux chaînes font les mêmes passes (vérifié). Mais sa copie descend de notre v1.3.x,
  d'avant notre travail de vitesse de la v1.6.0, et il y a ajouté deux couches coûteuses. Le « 2 fois plus lent » compare donc
  surtout notre décodeur d'aujourd'hui à notre décodeur d'il y a six semaines, alourdi.
- **L'écart est réel.** Remesuré machine calme, en temps processeur, sur 6 films : 63 s chez nous, 146 s chez lui (vérifié).
- **Ses optimisations ajoutées aux nôtres : gain nul.** Il n'a aucune optimisation du décodage que nous n'ayons pas (vérifié).
  Sa seule nouveauté de vitesse est un cache pour suivre un film en cours d'écriture, cas que LevelUp n'a pas.
- **Attention à l'inverse.** Reprendre telles quelles ses couches « postures » et « horloge de manche » nous ralentirait
  de 10 à 25 % (déduit de son profil).
- **Dans notre propre profil : 20 % de gain prouvé.** Quatre correctifs de quelques lignes, sortie identique octet pour octet
  sur 6 films : 133,6 s deviennent 106,5 s. Sur les films de drapeau : 23 à 25 %.
- **Ce gain se sent peu.** Il raccourcit la régénération du parc d'environ 18 minutes sur 92 (déduit). Il ne change ni
  l'ouverture d'un match ni la synchronisation.

## 2. Suppositions et limites

- La machine était chargée par d'autres agents pendant une partie de l'étude (processeur à 100 %, un programme tiers a tenu
  11 Go pendant dix minutes). Sous charge, le temps processeur d'un même décodage gonfle jusqu'à 60 %. Les chiffres retenus
  viennent des passes faites machine calme ; les autres sont signalés.
- Sous charge, le profileur de Go sous Windows compte trop d'échantillons. Les six profils ont été refaits machine calme
  (échantillons égaux au temps processeur à 5 % près).
- 6 films profilés, pas le parc. Les estimations « parc » sont des extrapolations (déduit).
- Un seul fil partout, sauf mention. Un décodage à la fois, 6 Go libres vérifiés avant chacun.
- Son hôte complet (serveur, scène 3D) n'a pas tourné : seul son chemin de construction `internal/build` est mesuré, par le
  même petit programme que la première mesure, qui écrit le document comme son import le fait (JSON puis gzip).
- Son programme se compile avec Go 1.26.11, le nôtre avec Go 1.27.5 : c'est ainsi que chaque projet se construit. L'effet est
  mesuré au paragraphe 4.2.

## 3. Ce que fait chaque chaîne

Les deux hôtes enchaînent les mêmes étapes, dans le même ordre (vérifié : `internal/replaybuild` chez nous,
`internal/build/build.go` chez lui, qui en est une adaptation).

| Étape | Nous (LevelUp + décodeur v1.12.2) | Lui (hôte + copie `4a2f260e`) |
|---|---|---|
| Chargement et décompression du film | oui | oui |
| Fil des morts, tableau des scores (statborg) | oui | oui |
| Source des frags (`decfilm.Decode`) | oui ; sa marche des trames est gardée pour l'étape suivante | oui ; sa marche est jetée |
| Construction du rejeu (`replay.BuildFromFilm`) | réutilise la marche (option `Contexte`, depuis la v1.6.0) | refait la marche des trames une seconde fois |
| Couches publiées | les nôtres : précision par arme, touches, zones du corps, rechargements, médailles, etc. | les siennes : postures de contrôle, horloge de manche, actions, activations d'équipement, etc. |
| Faits du film gardés sur disque | oui : une nouvelle publication sans changement de lecture ne relit pas le film | non : son hôte n'appelle jamais `BuildFromFacts` |
| Écriture du document | JSON puis gzip niveau 6 | JSON puis gzip niveau 6 |
| Version de Go à la compilation | 1.27.5 | 1.26.11 (celle de son `go.mod`) |
| Plusieurs fils dans un décodage | oui, option `Fils` (4 sur le bureau, 1 sur le serveur) | non : aucune goroutine dans sa copie |
| Plusieurs films à la fois | non, volontairement : un verrou borne la machine à un décodage | oui dans son outil de masse (`pro-decode --jobs`, 2 par défaut) |

Sa copie est née de notre v1.3.2, puis recalée sur la v1.3.6 (vérifié : `third_party/REBASE-v1.3.6.md`, historique du dossier).
Notre campagne de vitesse est postérieure : v1.6.0 du 24/11, « 13 films en 35,8 s contre 71,6 s en v1.5.0 » (vérifié :
`bench/releves/` du décodeur). Il ne l'a jamais reprise.

## 4. Mesure à travail égal

### 4.1 Chaînes complètes, machine calme (vérifié, temps processeur, un fil, avec profil)

| Film | Type | Nous | Lui | Rapport |
|---|---|---|---|---|
| `bf15f7ab` | Slayer d'arène, court | 2,3 s | 3,9 s | 1,7 |
| `fb1a1a72` | drapeau d'arène | 5,5 s | 9,7 s | 1,8 |
| `60ae07c4` | crâne classé, build 1.8 | 3,7 s | 6,5 s | 1,8 |
| `084a804d` | drapeau de grande bataille, build 1.10 | 14,3 s | 25,8 s | 1,8 |
| `58d09c44` | drapeau de grande bataille, build 1.13, long | 16,5 s | 31,5 s | 1,9 |
| `a349fea8` | grande bataille, très vieux film (v33) | 20,8 s | 68,3 s | 3,3 |
| Total | | 63,0 s | 145,6 s | 2,3 |

Pic mémoire : équivalent des deux côtés (2,5 Go contre 2,3 Go sur le plus gros).

La première mesure (63 films) donne en temps processeur 315 s contre 675 s, soit 2,1 : 1,8 sur les 47 films d'arène, 2,5 sur les
16 films de grande bataille et autres, 1,9 sans les trois plus vieux films (vérifié, recalculé depuis ses relevés).
Une passe alternée A, B, A, B sur 9 films, faite sous forte charge, donne 1,6 : la charge gonfle davantage nos temps que les
siens, ce chiffre n'est pas retenu.

### 4.2 D'où vient son surplus (vérifié sur profils propres)

Le code commun coûte la même chose des deux côtés (par exemple le balayage des propriétés d'objectif sur `58d09c44` : 4,2 s
chez nous, 4,4 s chez lui ; le statborg : 2,3 s contre 2,6 s). Son surplus tient en cinq postes :

| Poste de son surplus | bf15 | fb1a | 60ae | 084a | 58d0 | a349 | Nature |
|---|---|---|---|---|---|---|---|
| Seconde marche des trames | 0,4 s | 0,9 s | 0,7 s | 3,3 s | 2,7 s | 21,6 s | notre optimisation v1.6.0, qu'il n'a pas |
| Marche de la source des frags plus lente sur vieux film | 0 | 0,2 s | 0 | 0 | 0 | 11,9 s | notre optimisation, qu'il n'a pas |
| Couche « postures de contrôle » | 0,2 s | 0,8 s | 0,7 s | 3,4 s | 4,5 s | 0 | SA couche, écrite sans index |
| Couche « horloge de manche » (balayage bit à bit) | 0,4 s | 1,1 s | 0,8 s | 2,0 s | 3,4 s | 2,4 s | SA couche |
| Écriture JSON + gzip, au-delà de la nôtre | 0,3 s | 0,6 s | 0,6 s | 1,9 s | 2,4 s | 1,5 s | sa version de Go : le compresseur de la 1.26 est bien plus lent que celui de la 1.27 |

- Films récents : environ un tiers du surplus vient de notre avance (seconde marche), les deux tiers de ses deux couches et de
  son écriture.
- La version de Go n'explique que ce dernier poste : recompilée en Go 1.27.5, son écriture passe de 2,5 s à 0,8 s sur
  `084a804d`, et sa chaîne gagne 4 % sur cinq films (83,8 s -> 80,6 s, une passe alternée), rien de mesurable sur le très vieux
  film (vérifié).
- Très vieux films : presque tout vient de notre avance. Sa copie y alloue 45 Go au total contre 10,5 Go chez nous, dont la
  moitié dans une copie répétée de la table des entités (`World.cloneSlots`).
- En retirant de son côté ses deux couches et l'écart d'écriture, et du nôtre l'écriture des faits : rapport de 1,3 à 1,5 sur
  les cinq films récents, 2,8 sur le très vieux (déduit des profils ; nous calculons aussi des couches qu'il n'a pas, donc ce
  rapport nous défavorise un peu).

## 5. Profils : les cinq plus gros postes

Parts du temps processeur, sur les six films cumulés (vérifié, profils propres).

| Rang | Nous (66,6 s d'échantillons) | Part | Lui (147,6 s) | Part |
|---|---|---|---|---|
| 1 | Marche commune des trames (lancée par la source des frags) | 23 % | Source des frags, marche comprise | 24 % |
| 2 | Balayage bit à bit des propriétés d'objectif, films de drapeau seulement | 13 % (21 à 25 % sur un film de drapeau) | Seconde marche des trames | 20 % |
| 3 | Tableau des scores (statborg), balayage bit à bit | 11 % | Balayage du monde (objets, objectifs) | 13 % |
| 4 | Calibrage de la source des frags (marche des images-clés) | 8,5 % | Horloge de manche | 7 % |
| 5 | Positions des joueurs | 6,6 % | Postures de contrôle | 6,5 % |

Suivent chez nous : identité des joueurs par motif (4 %), assemblage (4 %), écriture des faits (3 %), JSON et gzip (3 %).
Suit chez lui : JSON et gzip (6 %).

Mémoire, allocations cumulées sur les six films : 34 Go chez nous, 97 Go chez lui.

| Rang | Nous | Lui |
|---|---|---|
| 1 | Lecteur de bits créé à chaque lecture (`LecteurSur`) : 8 à 19 % | Index des positions par place refait à chaque appel (`indexBySlot`) : 10 à 18 % |
| 2 | Boucles de composants (`traverseComponentLoopFrom`) : 5 à 14 % | Copie de la table des entités (`cloneSlots`) : 5 à 50 % |
| 3 | Inférence des boucles (`decodeInferLoop`) : 7 à 9 % | Boucles de composants : 7 à 20 % |
| 4 | États de mort, vieux film seulement (`BalayerLesEtatsDeMort`) : 27 % | Occupants des places (`slotsDe`) : 11 % en grande bataille |
| 5 | Positions de véhicule par place : 6 à 8 % | Lecteur de bits : 12 à 13 % |

Le ramasse-miettes pèse peu dans notre temps (2 % en fond, 3 % dans les allocations) : réduire nos allocations ne
rapporterait presque rien en vitesse (déduit).

## 6. Ses optimisations, les nôtres

**Chez lui, que nous n'avons pas** (vérifié : lecture des 807 marques `LOCAL-CHANGE` de sa copie, de son historique complet et
de son hôte) :

- Un cache par morceau de film, gardé dans le processus (`internal/source/chunk_cache.go`), pour trois lectures : fil des
  temps forts, tables d'entités des images-clés, statborg. Il sert à suivre un film qui grandit, redécodé à chaque mise à jour.
  Dans un décodage unique il ne rattrape que ce que notre contexte partagé évite déjà. LevelUp décode un film fini, un film par
  processus : gain nul.
- Deux films décodés en même temps dans son outil de masse. Ce n'est pas le décodeur, c'est l'hôte.
- Rien d'autre : aucun commit de vitesse, aucune goroutine, aucune passe fusionnée, aucune allocation réduite.

**Chez nous, qu'il n'a pas** (vérifié) :

- La marche des trames partagée entre la source des frags et le rejeu.
- La lecture sur plusieurs fils, à sortie identique.
- Les faits gardés : rejouer depuis eux prend 2,6 s au lieu de 20,1 s sur `58d09c44`, 0,4 s au lieu de 2,4 s sur `bf15f7ab`,
  0,6 s au lieu de 5,1 s sur `fb1a1a72` (mesuré).
- Une table des entités non recopiée, un index des positions fait une fois.
- Un banc de mesure versionné (`cmd/film-bench`, `bench/releves/`).

## 7. Essais

Chaque essai a tourné dans la vraie chaîne (`replay-build` de LevelUp, compilé contre une copie modifiée du tag v1.12.2),
en alternance avec le témoin, deux tours par film. « Sortie identique » = même empreinte des trois fichiers produits (document
de rejeu, faits du film, fiche de l'artefact). La copie non modifiée rend la même empreinte que le module publié (vérifié).

| Idée | Gain mesuré | Taille | Risque | Avis |
|---|---|---|---|---|
| Son cache par morceau, transposé | non essayé : nul par construction, chaque lecture visée n'apparaît qu'une fois dans notre profil (vérifié) | moyen | faible | ne pas reprendre |
| E1. Rejet rapide d'un enregistrement d'objet : une fenêtre de 21 bits lue une fois, avant la table des places (`matchWorldObjectRecord`) | 6 % sur 4 films ; 12 % sur le drapeau d'arène ; sortie identique | 12 lignes | faible | à faire |
| E3. Même rejet rapide pour le statborg (`matchRecordHeader`) | 6 % sur 4 films ; sortie identique | 8 lignes | faible | à faire |
| E2. Mémoire des motifs d'identité déjà cherchés, pour la seconde recherche | aucun (dans le bruit) ; sortie identique | 40 lignes | faible | abandonner : les deux recherches ne portent pas sur les mêmes joueurs |
| E1 + E2 + E3 ensemble | 13 % sur 6 films (133,6 s -> 116,5 s) ; sortie identique | | | |
| E4. En plus : rejets faits dans la boucle sans appel, bande des places en tableau, fenêtre glissante pour le fil des temps forts | 20 % sur 6 films (133,6 s -> 106,5 s) ; 23 à 25 % sur les trois films de drapeau, 11 à 17 % sur le très vieux film ; sortie identique | 45 lignes en tout | faible à moyen : six lectures de bits réécrites à la main, à couvrir par un test d'égalité avec l'ancienne forme | à faire, dans une version du décodeur sans changement de sortie |
| Quatre fils chez nous (réglage du bureau) | 12 à 15 % de temps écoulé sur 4 films, rien sur les 2 plus gros ; une seule passe, incertain | déjà fait | aucun | laisser tel quel |

Détail par film de l'essai final (temps processeur, minimum des deux tours) :

| Film | Témoin | E1+E2+E3 | E4 | Gain E4 |
|---|---|---|---|---|
| `bf15f7ab` | 2,33 s | 2,02 s | 2,13 s | 9 % |
| `60ae07c4` | 4,73 s | 3,70 s | 3,45 s | 27 % |
| `fb1a1a72` | 4,58 s | 3,95 s | 3,47 s | 24 % |
| `084a804d` | 14,50 s | 12,56 s | 10,86 s | 25 % |
| `58d09c44` | 16,95 s | 14,17 s | 13,03 s | 23 % |
| `a349fea8` | 21,05 s | 19,64 s | 17,45 s | 17 % |
| Total | 64,1 s | 56,0 s | 50,4 s | 21 % |

Les petits films varient de 10 % d'un tour à l'autre : les gains de `bf15f7ab` et `60ae07c4` sont à prendre à 10 points près.
Les correctifs ne changent aucune sortie, donc aucune révision de couche ne devrait monter ; l'empreinte des couches, elle,
se recalcule sur le texte du code (à vérifier au moment de l'écrire).

## 8. Nos meilleures pistes, sans lui

1. **Rejets rapides des balayages bit à bit** (E1, E3, E4) : 20 % prouvé. Trois autres balayages de la même forme
   (`equipment_state.go`, `navpoint_radial_scan.go`, `objective_scan.go`) profitent déjà de E1 et peuvent recevoir la boucle de E4.
2. **Fil des frags lu dans tous les morceaux** (`FilDesKills` analyse chaque morceau du film et garde le meilleur) : 4 à 8 % du
   temps. Le limiter au morceau des temps forts gagnerait presque tout ce poste, mais change la règle : à prouver sur le parc.
   Non essayé.
3. **Images-clés marchées plusieurs fois** (calibrage, préliminaires de la marche, états) : 8 à 12 % du temps ; une fusion en
   gagnerait environ la moitié, soit 4 à 6 % (déduit). Chantier moyen, non essayé.
4. Seconde recherche des motifs d'identité : 3 à 8 % ; demande de chercher les deux listes de joueurs en une passe. Non essayé.

Hors décodeur : décoder deux films à la fois diviserait par presque deux la régénération du parc (déduit, non essayé : la
consigne de l'étude était un décodage à la fois). C'est le verrou posé après les incidents mémoire d'août ; le lever est une
décision de l'utilisateur, pas un réglage.

## 9. Où le temps compte

| Usage | Durée aujourd'hui | Avec les 20 % | Se sent ? |
|---|---|---|---|
| Régénération du parc (1 629 films présents) | environ 92 min de décodage à un fil (déduit : modèle sur la taille des films, calé sur les 63 films mesurés, R² 0,82) ; médiane 3,4 s par film, 6 s au 90e centile | environ 74 min | un peu : 18 minutes sur une opération faite une fois par version |
| Nouvelle publication sans changement de lecture | 6 à 8 fois plus rapide grâce aux faits gardés (mesuré) | inchangé | déjà réglé |
| Ouverture d'un match déjà généré | aucun décodage : le rejeu est lu sur le disque (vérifié dans le code) | inchangé | non |
| Ouverture d'un match sans rejeu, sur le bureau | génération à la demande : 2 à 6 s en arène, 15 à 20 s en grande bataille | 0,5 à 4 s de moins | à peine |
| Synchronisation | un film par nouveau match, en tâche de fond, 3,4 s en médiane | 0,7 s de moins | non |

## 10. Reproduire

Tout est dans `C:/Users/Guillaume/AppData/Local/Temp/claude/s/928362192579/scratchpad/v1-vitesse` (dossier temporaire, à copier
pour le garder) :

- `C:/Users/Guillaume/AppData/Local/Temp/claude/s/928362192579/scratchpad/v1-vitesse/essai-e4.patch` : les quatre correctifs
  (E2 compris, à retirer), sur le tag v1.12.2.
- `C:/Users/Guillaume/AppData/Local/Temp/claude/s/928362192579/scratchpad/v1-vitesse/run.js` (alternance nous, lui, profils),
  `C:/Users/Guillaume/AppData/Local/Temp/claude/s/928362192579/scratchpad/v1-vitesse/essai.js` (témoin contre essais, empreintes),
  `C:/Users/Guillaume/AppData/Local/Temp/claude/s/928362192579/scratchpad/v1-vitesse/phases.js` (tableau des postes).
- `C:/Users/Guillaume/AppData/Local/Temp/claude/s/928362192579/scratchpad/v1-vitesse/prof/` : profils processeur et mémoire des
  six films, des deux côtés (le profil `084a804d.lui` d'origine a été remplacé par celui de sa chaîne recompilée en Go 1.27,
  nommé `084a804d.lui-go127`).
- Journaux : `essai1.log`, `essai2.log`, `essai3.log`, `prof2.log`, `fils1.log`, `fils4.log`, `ab.log` au même endroit.

Les copies de base et le cache de compilation `go-build-v840-v1` ont été supprimés. Les trois dépôts lus sont intacts
(`git status` vide, vérifié).

## 11. Décisions attendues

- **Intégrer E1, E3 et E4 au décodeur** (prochaine version, sortie inchangée) : 20 % de temps de décodage en moins, pour
  45 lignes et un test d'égalité.
- **Ses couches « postures » et « horloge de manche »** : si la 8.4.0 les reprend, les réécrire avec un index plutôt que les
  copier, sinon le décodage ralentit de 10 à 25 %.
- **Deux décodages à la fois pour régénérer le parc** : seul levier qui diviserait vraiment la durée ; il touche au verrou
  mémoire, donc à trancher par l'utilisateur.
