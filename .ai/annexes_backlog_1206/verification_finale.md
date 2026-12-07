# Vérification finale du plan du backlog du 6 décembre

Faite par le pilote le 2026-12-07, sur la branche d'intégration `feat/backlog-2026-12-06`, avant sa fusion dans
`release/v8.3.0`. Une ligne par item du plan, avec sa preuve. « Tests » veut dire : les tests de l'item, rejoués par le
pilote à la fusion de sa piste puis dans les suites de la section « Gates » ci-dessous. « Écran » dit ce que le pilote a
vu au navigateur piloté ; ce qu'il n'a pas pu prouver est une ligne de l'artefact des vérifications, pour le user.

## Gates rejoués sur la branche intégrée

| Gate | Résultat |
|---|---|
| Imports entre features (`tools/lint-cross-feature-imports.mjs`) | 0 violation |
| Typage web (`tsc -b`) | 0 erreur |
| ESLint (`src`, erreurs seules) | aucun constat |
| Vitest complet, avant les retouches de la revue finale | 18 015 tests verts |
| Vitest, gardes et rejeu, après les retouches | 669 fichiers, 7 866 tests verts |
| `go build ./...` | propre |
| `go test ./...` | aucun échec |
| `go test -tags=integration -p 1 ./...`, avant les retouches | aucun échec |
| Intégration ciblée après les retouches (synchronisation, serveur, commande `levelup`, partage des rejeux) | aucun échec |
| `golangci-lint` sur le neuf (`--new-from-rev=release/v8.3.0`) | 0 constat |
| Gardes d'architecture (`internal/archlint`) | verts (180 s) |

## Contrôle sur une copie des bases (serveur de la branche, sans jeton, chemins des réglages vers des dossiers vides)

- Démarrage : recalcul complet des notes de chaque joueur (révision des formules changée) et rattrapage des temps
  forts (1 457 fichiers de rejeu, 237 s) ; environ 4 min 30 avant que les pages répondent normalement.
- `levelup backfill-role-timeline --dry-run --limit 5` : 5 matchs mesurés, la dernière tranche égale le badge de fin de
  match. Sans `--dry-run`, serveur arrêté : 1 456 matchs écrits, 593 sans rejeu, 1 sans tableau, 0 échec, 4 min ; sur
  1 447 matchs mesurés, 0 dont la dernière tranche diffère du badge ; 9 non mesurés (6 sans score, 3 avec joueurs sans
  nom). Les rejeux existants (schéma 128) sont lus sans régénération.
- Piège de mesure, sans défaut : `--replays-dir` attend la racine des rejeux, pas le dossier du titre ; une requête
  d'écriture depuis une origine que `LEVELUP_CORS_ORIGINS` ne liste pas est refusée (403), d'où une page Sessions en
  erreur tant que le serveur de contrôle n'admettait pas l'origine du port d'essai.

## Étape 0 et découpes

| Item | Statut | Preuve |
|---|---|---|
| 0.1 à 0.8 | fait | Rapports en annexe (`etape0_*.md`), relus par le pilote ; corrections du plan en section 4 |
| 0.9 | fait | Mesures au navigateur par le pilote (`etape0_mesures_navigateur.md`) |
| 0.10 | fait | Diff du backlog relu |
| E0.1 | fait | Liste triée des routes identique avant et après (témoin) ; tests |
| E0.2 | fait | `go build`, gardes d'architecture |
| E0.3 | fait | Tests de l'Explorateur ; Écran : tableau rendu, 25 colonnes, pas de défilement horizontal à 1 600 px |
| E0.4 | fait | Tests des réglages et du cycle |

## Piste A — justesse

| Item | Statut | Preuve |
|---|---|---|
| A.1 | fait | Tests ; Écran : la page Sessions ouvre la dernière session datée (10 novembre) |
| A.2, A.3 | fait | Tests (emboîtement refusé ; ami planté) ; intégration |
| A.4 | fait | Tests ; mesure : 84 camps sur 4 119 avaient un fantôme compté, aucune note enregistrée ne change |
| A.5 | fait | Tests d'intégration de la synchronisation |
| A.6 | fait | Tests ; à l'écran : ligne `bl06-a6-bots-page-match` du user (pas de match à bots ouvert par le pilote) |
| A.7 à A.14 | fait | Tests ; A.11 : recherche à zéro sur le code retiré |
| A.15 | fait | Brique de l'API Halo v1.3.0 publiée (CI verte, tag, release) et montée ; test du plafond de lecture |
| A.16 | fait | Clôture documentaire fusionnée (backlog, registre, journal) |

## Piste B — bureau

| Item | Statut | Preuve |
|---|---|---|
| B.1 à B.5, B.7 | fait | Tests Rust (`cargo test`, clippy, fmt) et tests web ; le comportement de la fenêtre, de l'icône et des notifications ne se prouve que sur l'application installée : lignes `bl06-b*` du user |
| B.6 | fait | Test du script de préparation du paquet ; ligne `bl06-b6-b7-installeur` |
| B.8 | fait | Tests des parties pures des scripts |
| B.9 | fait | Clôture documentaire |

## Piste C — rejeu

| Item | Statut | Preuve |
|---|---|---|
| C.1 | fait | Exports identiques avant et après (empreintes en témoins) ; ligne `bl06-c1-tailles-200` |
| C.2, C.3 | ouvert | Maquettes publiées, chaque état ouvert avant publication ; le code attend le choix du user |
| C.4, C.6, C.7, C.11, C.12 | fait | Tests ; gardes ; lignes `bl06-c4-*`, `bl06-c11-*` du user |
| C.5 | fait | Mesure : apparitions orientées 0,7 % puis 98,0 % sur 12 matchs de cartes Forge ; ligne `bl06-c5-*` |
| C.8 | fait | Tests du cache ; ligne `bl06-c8-*` (bureau) |
| C.9 | couvert | Par F11 (calque du score publié par le décodeur v1.8.0) ; visible après régénération du rejeu concerné |
| C.10 | non traité | Lenteur non reproduite (16 à 32 ms mesurés) ; registre des reports |
| C.13 | fait | Clôture documentaire |

## Piste D — retouches web

| Item | Statut | Preuve |
|---|---|---|
| D.1 | fait | Tests ; Écran : texte clair confirmé, mais l'image de la plaque manque sur la copie : non concluant, ligne `bl06-d1-*` ; découverte versée au backlog |
| D.2 à D.4, D.7, D.16, D.17 | fait | Tests ; parité des dictionnaires par typage ; Écran : accueil en anglais sans reste français sur l'échantillon lu ; lignes `bl06-d-textes-anglais`, `bl06-d17-*` |
| D.5, D.6, D.12 | fait | Tests ; lignes `bl06-d5-*`, `bl06-d6-*`, `bl06-d12-*` |
| D.8 à D.11, D.13 à D.15 | fait | Tests et gardes ; recherches à zéro sur le code retiré |
| D.18 | fait | Clôture documentaire |

## Piste S — synchronisation et lectures

| Item | Statut | Preuve |
|---|---|---|
| S.1 | fait | Tests sous `-race` ; relecture indépendante sans P0 ni P1 |
| S.2 | fait | Tests ; contournement trouvé en relecture, corrigé et testé |
| S.3, S.5, S.6 | fait | Tests ; intégration ; Écran : pendant les travaux de démarrage, la page du match répond et dit ce qui manque |
| S.4 | fait | Notes identiques avant et après sur quatre joueurs ; un point sur cinq non retenu sur mesure (registre) |
| S.7 | fait | Tests ; P1 de la revue finale corrigé (cycle en cours vu sans suivi de présence), test ajouté |
| S.8 | fait | Tests ; P2 de la revue finale corrigé (une empreinte plus récente n'est pas supprimée) ; Écran : rejeux existants lus |
| S.9 | fait | Clôture documentaire |

## Piste T — temps forts

| Item | Statut | Preuve |
|---|---|---|
| T.1 à T.10 | fait | Tests ; relecture indépendante de T.1 et T.2 ; rattrapage de la révision 4 vu sur la copie (1 457 fichiers) ; clips et miniatures : lignes `bl06-t*` du user (bureau) |
| T.11 | fait | Clôture documentaire |

## Piste M — MVP et LVP dans le temps

| Item | Statut | Preuve |
|---|---|---|
| M.1, M.2 | fait | Tests ; contrat ; rattrapage sur la copie (voir plus haut) |
| M.3 | fait | Écran : carte « MVP / LVP au fil du match » sur un match à 8 joueurs, tranches, légende, temps par rôle ; absente tant que le rattrapage n'a pas tourné ; 16 joueurs et match sans rejeu : ligne `bl06-m3-*` |
| M.4 | fait | Écran : « MVP / LVP sur la session » présent ; tiroir de comparaison : ligne `bl06-m4-*` |
| M.5 | fait | Écran : « MVP / LVP par période » présent |
| M.6 | fait | Écran : « MVP / LVP par membre » présent (Escouade, Dynamique) |
| M.7 | fait | Écran : lignes « Part MVP » et « Part LVP » avec valeurs par mois et par horizon |
| M.8 | fait | Écran : colonne « Placement » à 109 px sur 30 lignes, « Contexte » en symbole |
| M.9 | fait | Parité des dictionnaires par typage ; titres « MVP / LVP … » lus sur les cinq surfaces |

## Piste R — rejeu 3D

| Item | Statut | Preuve |
|---|---|---|
| R.1 à R.7 | fait | Tests ; garde d'import de la scène ; R.7 : geste écrit dans `gestes_prod_8_3_0.md` ; lignes `bl06-r3-*`, `bl06-r5-*` du user (bureau) |

## Décodeur v1.8.0 et fonds de carte v1.6.0

| Item | Statut | Preuve |
|---|---|---|
| F1 à F5, F6b, F8, F9, F11 | fait | Tests du dépôt du décodeur ; `replay-equiv` refigé ; gate du corpus |
| F6a, F7 | non traité | Preuves au registre des reports |
| F10 | fait | Demande de fusion, CI verte, tag et release v1.8.0 (schéma 129, aucune révision de couche) |
| K.1 à K.3, K.6 | fait | Tests de la brique |
| K.4 | fait | Tests web ; ligne `bl06-k4-*` (visible après recuisson des fonds) |
| K.5 | fait | Brique des fichiers du jeu v1.4.0 publiée ; garde par positions jouées non faite (registre) |
| K.7 | fait | CI verte, tag et release v1.6.0 |
| K.8 | fait | Clôture documentaire |

## Piste G — montées, régénération, recuisson

| Item | Statut | Preuve |
|---|---|---|
| G.1 | fait | `go.mod` relu (décodeur v1.8.0) ; test de la clé de saut à trois révisions |
| G.2 | fait | Tests du rejeu ; code sans lecteur retiré après la revue finale |
| G.3 | geste du user | Un film à la fois ; `gestes_prod_8_3_0.md`, section « Plan du backlog du 6 décembre » |
| G.4 | fait | `go.mod` relu (brique des cartes v1.6.0) |
| G.5 | geste du user | Carte par carte ; même section |
| G.6 | fait | Clôture documentaire |

## Revue adversariale finale (V.4)

Une ronde, contexte frais, lecture seule. Aucun P0. Un P1 (la vérification rapide ne voyait pas un cycle en cours sans
suivi de présence) : corrigé et testé. Quatre P2 : deux corrigés (suppression d'empreintes plus récentes, code sans
lecteur), deux au backlog (budget de lecture hérité par un travail détaché ; match ancien sans marque de rejeu des
notes). P3 versés au backlog.

## Témoins avant et après (V.3)

Routes triées (E0.1), exports du rejeu (C.1), notes de quatre joueurs (S.4), lecture des places (M.8) : identiques.
Items `[!]` relus avec leur preuve : C.10, F6a, F7, et les points non retenus de S.4 et K.5.
