# Revue du plan du rejeu 3D réécrit (grille `plan-review` + `levelup-plan`)

Date : 2026-11-29. Objet : `.ai/PLAN_REJEU_3D_2026-11-15.md`, sections 0, 1 bis, 1 ter et 2 à 9 réécrites ce
jour. Revue faite par l'auteur de la réécriture : ce n'est pas un regard neuf.
Légende : OK, CORRIGÉ (défaut trouvé par la grille et corrigé dans le plan), OUVERT (reste à traiter, avec
celui qui le traite).

## 1. Structure

| Point | Résultat |
|---|---|
| Objectif en une phrase, critère observable | OK (section 0) |
| Étapes ordonnées, risque croissant | OK : étape 0 et socle d'abord, synchronisation et web ensuite |
| Blocages connus écrits | OK (fin de la section 1 bis : deux plans voisins sur `features/match-replay`, décodeur v1.7.0, PR.4, sortie possible de la 8.3.0 sans la 3D) |
| Effort estimé | OK (table de la section 0) |
| Branche nommée | OK (`feat/rejeu-3d`, rebase et sort de ses deux commits écrits) |

## 2. Décisions

| Point | Résultat |
|---|---|
| Décisions tranchées avant l'exécution | OUVERT : D-28 à D-34 sont proposées, D-19 se tranche en L0.3. Le plan interdit tout démarrage avant leur validation ; les items qui attendent L0 sont nommés (L3.5 à L3.7, L4.5, lot 5). À traiter par le user |
| Décisions numérotées | OK (D-28 à D-34 à la suite de D-27) |
| Gestes du user marqués | OK : go de la recuisson (L1.6), validation du prototype (L0.3), fusion dans `main` (Gate R). OUVERT : qui publie les versions du fork (question de D-29) |

## 3. Parallélisme et modèles

| Point | Résultat |
|---|---|
| Pistes parallèles, un worktree par agent | OK (table et règles de la section 1 bis ; worktrees dans le dossier parent du dépôt, jamais `C:\t`) |
| Chemin critique nommé | OK (L1.1, L1.2, lot 3, L4.3 ; lot 0 lancé dès le go) |
| Modèle par item | OK (Sonnet ; Haiku pour L2.1, L4.8, R.3 ; Fable pour L0.1 et R.1 ; aucun Opus) |
| Vérifications coûteuses regroupées | OK : vitest complet une fois, `gate-push` une fois avant `main`, `gamefiles` une fois en Gate 1 |

## 4. Gates et preuves

| Point | Résultat |
|---|---|
| Gate vérifiable par étape | CORRIGÉ : la Gate 4 disait « le lint des couleurs » et lançait `make check-types` depuis `apps/web` ; commande exacte et dossier rectifiés |
| Témoins avant / après | OK : `go list -m all` (L1.1), document servi inchangé à l'octet (L3.8), tests de `replaybuild` sans fichier de référence modifié (Gate 3), témoins du moteur 2D (Gate 4), dépendances du binaire hébergé (Gate 1) |
| Lot de performance sur mesure seulement | OK : aucun lot de performance |
| Moment de la revue adversariale | OK : par lot pour L3.2 et L3.5, finale en R.1 |
| Tests étiquetés joués en CI | CORRIGÉ : rien ne jouait les tests `scene3d` hors du poste ; ajoutés à la CI de bureau (L1.4) et à la Gate R (`gate-push` ne les joue pas) |

## 5. Résistance aux dérives

| Point | Résultat |
|---|---|
| Périmètre fermé par étape | OK ; L0.1 a une liste de sept points et dix états ; L1.4 ferme sa liste par une commande |
| Statuts et règle « aucune case vide » | CORRIGÉ : la définition des statuts et de « clos » manquait pour les nouveaux items ; ajoutée en section 1 bis. Les anciens items sont tous statués (section 3) |
| Règle d'ordre, définition de « clos » | OK après la correction ci-dessus |
| Section « Découvertes », correctifs hors périmètre interdits | OK (section 8, trois entrées ajoutées) |
| Protocole de reprise | OK (section 9, côté fork compris) |
| Renvoi à `plan-execution` | OK (en-tête) |
| Décision que l'agent prendrait seul | CORRIGÉ : L3.5 supposait un lecteur d'archive réutilisable ; l'agent doit désormais le dire au pilote s'il n'existe pas |

## 6. Définition de « fini »

| Point | Résultat |
|---|---|
| Critères de complétion par étape | OK (gates) |
| Entrée au journal | OK (à chaque gate, et en R.4) |
| Dépendances externes documentées | OK : PR.4, étiquette de la brique `halo-api`, publication du contributeur, décodeur v1.7.0 |

## 7. Grille LevelUp

| Point | Résultat |
|---|---|
| Couches Go | CORRIGÉ : L3.7 ne disait pas où vivent les types de réponse (`internal/domain`). Le reste : règles pures dans `analysis/`, ports dans `port/`, service, handlers minces, `api/wire` assemble |
| Gardes `archlint` | OK : garde d'import neuf (L1.3) ; handlers sans `sync` ni paquet d'adaptation |
| Multi-titre | OK : chemins par `PathResolver`, clé fine `film.replay_3d`, `ErrCapabilityNotSupported` testée (L3.4) |
| Écritures DuckDB | OK : aucune écriture en base (L3.5, question 4) |
| Tests par couche | OK ; `-tags=integration` sur les paquets de `sync` et `persist` touchés (Gate 3) |
| Web | CORRIGÉ : L4.4 ajoutait un paramètre de route sans rappeler la règle des routes en fichiers. Clés de requête, langues et tokens : OK |
| Journalisation | OK |
| Disque | OK : `GOCACHE` dédié par piste, `disk-hygiene` à la clôture |

## 8. Constats laissés ouverts

1. **Sept décisions proposées et D-19 attendent le user.** Sans elles, rien ne démarre : c'est voulu.
2. **La façade ne sait ni mesurer la place ni supprimer.** D-11 (plafond, « Libérer l'espace ») ne peut pas
   se tenir sans une addition sur le fork ou sans que LevelUp supprime dans des dossiers dont il ne tient pas
   le format. Instruit en L0.1, point 3.
3. **Fluidité jamais mesurée dans la fenêtre de l'application.** L'ancienne mesure M-3 devient une
   vérification à l'écran du lot R, donc tardive. Si le user accepte un contrôle isolé plus tôt, le faire
   juste après L4.3.
4. **Aucune mesure propre sur carte native** (durée, taille). L0.1 doit la faire, une carte à la fois.
5. **PR.4 n'a ni pilote ni date dans ce plan.** Elle bloque la Gate 4 par L4.7.
6. **Les tests étiquetés `scene3d` ne tournent qu'en CI de bureau.** Vérifié : rien d'autre ne les joue. La
   forme exacte de cette CI se lit en L1.4, avant de coder.
7. **Le plan maître du 2026-11-17 cite des items qui n'existent plus.** Noté en découverte, non corrigé ici.
8. **Revue faite par l'auteur.** Un regard neuf (agent Sonnet, lecture seule) avant le go coûterait peu.
