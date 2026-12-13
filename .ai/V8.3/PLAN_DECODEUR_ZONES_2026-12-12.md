# Plan : zone du corps et os de chaque touche dans le décodeur (v1.12.0)

Statut : complété le 2026-12-12. v1.12.0 publiée (squash 5d0fe99, tag annoté posé par la session du rejeu 3D) ; require monté dans release/v8.3.0. Demande du user du 2026-12-12 (« On met tout dans le décodeur » ; « tu peux me faire le travail du
décodeur »). Entrée de backlog `[décodeur/zones]` (section 3 de `.ai/BACKLOG.md`).

## Objectif

Le décodeur publie, pour chaque dégât et chaque touche sur un Spartan, la zone du corps touchée et l'os, et compte les
touches par zone dans le bilan par arme. Il chiffre les touches marquées `HeadshotMultiplier` par la vie relue. Livré dans
la v1.12.0 (PR #52 du dépôt du décodeur, accord de la session du rejeu 3D du 2026-12-12), une seule régénération du parc.

## Décisions

- D-1 Étape 0 = l'étude du 2026-12-12 (mémoire `project_zone_touchee_film_2026_12_12.md`) : champs R(4) de
  `FUN_1407f1f24` (zone) et porte inversée + R(10) de `FUN_1407f1e4c` (os) du message `damage_aftermath`. Zones : 1 bassin,
  2 torse, 3 tête, 5 bras gauche, 9 bras droit, 7 jambe gauche, 11 jambe droite, 0 et autres valeurs = sans zone.
- D-2 Contrat publié : `damage[].zone` et `hits[].zone` (`head`, `chest`, `pelvis`, `leftArm`, `rightArm`, `leftLeg`,
  `rightLeg`, absent sinon) ; `damage[].bone` et `hits[].bone` (nom de l'os, absent quand le film n'en écrit pas ou que
  l'index est hors table) ; `shotStats[].weapons[].zones` (objet zone -> touches, mêmes règles et même arrondi que `hits`)
  et `zoneUnknown`, avec somme des zones + `zoneUnknown` = `hits`. Une touche de `hits[]` prend la zone et l'os du message
  qui lui donne sa catégorie quand cette zone est nommée, sinon la première zone nommée de son groupe (règle affinée
  après la vérification sur films, voir le journal) ; les bots gardent la zone que le film écrit.
- D-3 Table des os : index -> nom des 120 os du render_model du Spartan (`mode` 3db5318c), noms retrouvés par hachage d'un
  vocabulaire (méthode de `himap/noms_os.go`), sans copier de fichier du jeu.
- D-4 Branche `feat/zones-touchees` partie de 894555e (tête de la PR #52), schéma 156, puis fusion dans
  `fix/chute-drapeau-crane`. Tag v1.12.0 : posé par la session du rejeu 3D après sa relecture de la PR (autorisation du user du 2026-12-12, relayée par cette session), jamais par nous.

## Étapes

- [x] E1 Grammaire : lire zone et os (au lieu de les sauter), les porter jusqu'à `grammar.DegatLu` et aux faits persistés ;
  révisions de couche selon les règles du dépôt ; test rouge puis vert.
- [x] E2 Document : champs de D-2, table des os, chiffrage mesuré des touches `HeadshotMultiplier` ; schéma 156, chronique,
  FORMAT.md, goldens et empreintes refigés ; tests rouges puis verts.
- [x] E3 Vérification sur films réels (pilote) : zone tête vs `Headshot` = 100 % hors non-Spartan ; somme des zones +
  `zoneUnknown` = `hits` ; Fusil électrique tête sur bouclier chiffré vers 57 points.
- [x] E4 Revue adversariale du diff (Fable), correction des P0 et P1.
- [x] E5 Fusion dans `fix/chute-drapeau-crane`, `go test ./...`, poussée, CI de la PR #52 verte, titre et description de
  la PR mis à jour ; messages aux sessions du rejeu 3D et de la précision (noms définitifs).

Gate de chaque étape : `go build ./...`, `go vet ./...`, `go vet -tags=research ./...`, tests ciblés ; suite complète
`go test ./... -timeout 600s -count=1` à E2 et E5, par le pilote.

## Découvertes

- Une touche de `hits[]` peut porter `Headshot` avec une autre zone que `head` (8 sur 3 993 sur 119 films) : catégorie et zone viennent de messages différents du groupe. Voir E4.
- Lignes `damage[]` avec un os et sans zone : 5 915 sur 324 600 (zone 0 écrite avec un os) ; conforme à la décision « une ligne garde son os ».

- Décodeur, prochaine version : `replay/filmfacts_schemas.go:149`, la note « SCHEMA 38 » est collée au bout du commentaire du schéma 36 (retour à la ligne manquant ; relevé par la session du rejeu 3D).

## Journal

- 2026-12-12 : plan écrit, worktree `halo-infinite-film-decoder-wt-zones` créé sur 894555e.
- 2026-12-12 : E1 et E2 codés par un agent Sonnet (f129572, 3bd5cea, 5669d68). Suite complète du pilote : 2 échecs non vus par l agent (taille de `DegatDeJoueur` 24 octets au lieu de 20, golden des formes de `types`), corrigés par f7dcc52 ; suite rejouée par le pilote : 39 paquets ok, 0 échec. Table des os identique à l extraction (diff vide). Choix de l agent retenus : une touche sans zone nommée n a pas d os ; note v1.12.0 = entrées v155 + v156.
- 2026-12-12 : E3 sur 119 films (instrument jetable non commité) : `Headshot` 4 047/4 047 et `HeadshotMultiplier` 2 093/2 093 en zone tête sur `damage[]` ; somme des zones + `zoneUnknown` = `hits` sur les 12 167 bilans d arme ; Fusil électrique bouclier tenant : tête médiane 57,3 (608), corps 23,3 (1 704) ; aucune paire zone-os incohérente au-dessus de 50 touches. Revue Fable lancée.
- 2026-12-12 : revue Fable (une ronde) : 3 constats recevables, 11 conditions tenues (bits consommés, codec, somme par arme, révisions...). P1 retenu : fixtures de dégâts figées avant le reclassement des touches à multiplicateur -> régénération, goldens d assemblage (au schéma 154, périmés avant ce lot) régénérés avec. P2 tranchés par le pilote : zone gardée sur les bots (le film en écrit ; décision D-2 corrigée, plus de « bot = sans zone ») ; partage à parts égales d un même instant accepté et annoncé dans la chronique. Règle de zone d une touche affinée : zone du message qui donne la catégorie s il en a une (les 8 touches Headshot hors tête). Corrections confiées à l agent Sonnet.
- 2026-12-12 : corrections b329c22 (zone du message de la catégorie, bots gardent la zone, partage annoncé) et 24827c8 (fixtures de dégâts et goldens d assemblage régénérés : 68 touches à multiplicateur changent de montant, 5 autres messages sur 12 625 par le partage). Pilote : suite complète 39 ok, vet research propre ; E3 rejouée : `Headshot` de `hits[]` 3 993/3 993 en tête. Avance rapide de `fix/chute-drapeau-crane` 894555e -> 24827c8 poussée, titre et description de la PR #52 mis à jour, CI verte (6 jobs). Messages envoyés aux sessions du rejeu 3D (relecture, fusion, tag) et de la précision (noms définitifs). Entrée `[décodeur/zones]` du backlog complétée ; gardée après le tag, la session de la précision en repartira pour la morphologie (son message du 12/12).
- 2026-12-12 : tag v1.12.0 vérifié (annoté, 5d0fe99, contenu identique à 24827c8). Require de LevelUp monté de v1.11.2 à v1.12.0 (go.mod, go.sum), build et vet verts, suite Go de LevelUp jouée. Worktrees `-wt-zones` et `-wt-etude-tete` retirés (aucune jonction vérifiée avant), branches locales supprimées. Parc non régénéré (règle 19).
- 2026-12-13 : CI de la release rouge après la montée (fixtures de contrat web restées au schéma 154), corrigée par 371d4fecb0, CI verte (un test d arrêt du bureau relancé, lenteur ponctuelle). Revue finale Fable demandée par le user : 0 défaut de code ou de donnée, 17 conditions tenues, 2 constats de texte (P2) corrigés : décision D-2 alignée sur la règle publiée, motif des zones sorti du bloc commenté « v1.5.0 ».
