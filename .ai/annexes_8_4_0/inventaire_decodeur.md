# Inventaire du décodeur : ce que le contributeur a changé depuis notre dernière reprise (étape 0, 8.4.0)

Date : 2026-12-29. Lecture seule, aucun film décodé, aucun code modifié.

- Sa copie : `installation-08-wt-amont`, commit `4a2f260e`, dossier `third_party/film-decoder/`. Plage lue : `v0.2.10..4a2f260e`,
  60 commits hors fusions (65 avec). Chaque message de commit a été lu en entier.
- Notre décodeur : `halo-infinite-film-decoder`, tag `v1.12.2`, lu sur une extraction du tag (le dépôt local est détaché sur
  `v1.8.0`, je n'y ai pas touché). Les chemins « chez nous » sont relatifs à ce dépôt, lignes du tag `v1.12.2`.
- « vérifié » = relu dans le code des deux côtés ou obtenu par une commande rejouée. « déduit » = raisonné sans preuve.

## 0. Suppositions, et cinq constats qui changent le plan

Suppositions :

- Les chiffres d'effet (films corrigés, événements gagnés) sont SES mesures, sur SES films. Aucune n'est refaite sur notre parc.
- « Sa scène lit le canal » = un fichier de `web/src` (hors `generated.ts` et tests) ou de `cmd/`, `internal/` (hors tests) nomme
  le champ. Je n'ai pas compilé son hôte contre notre décodeur : c'est le travail de l'agent de fusion.
- La doctrine du 09/12 s'applique telle quelle : un seul décodeur, le nôtre (D-3) ; aucun canal en double ni changement
  cassant, son hôte est adapté à sa frontière de lecture (D-15) ; ouverture d'un genre build par build (D-17) ; commentaires en
  français (D-20).

Constats (tous vérifiés) :

1. **Sa copie n'a jamais repris la nôtre.** Elle est restée à `profile-2026-11-12.2` et au résumé d'usage `us7` (nous :
   `profile-2026-11-29`, `us9`). Les numéros de schéma 152 à 157 existent des deux côtés avec des sens différents. Son schéma
   est à 176, le nôtre à 157 : la prochaine version doit sauter à **177** (même raison que le saut à 151 du 09/12).
2. **Trois changements de la plage sont déjà chez nous** depuis la v1.12.0 (portage du crâne, zone du corps), et deux
   « nouveautés » existent chez nous sous une autre forme : l'horloge de manche (`roundClock`) et l'entrée du tableau des
   scores (`i57`).
3. **`roundClock` entre en collision.** Nous publions `roundClock` comme une LISTE (`replay/document.go:467`,
   `[]ClockSample {t, left, limit, state}`). Lui publie `roundClock` comme un OBJET (`{points[], overtime[]}`, champs
   `remainingS`, `limitS`, `rate`). Même clé, deux formes. Sa scène lit la sienne dans 14 fichiers.
4. **Le défaut de lecture des vieux films (1.8, 1.9, 1.10) qu'il a trouvé est chez nous à l'identique**, et il explique deux
   de nos mesures restées sans cause : le genre 30 « qui ne se ferme pas » (`internal/grammar/rev_chronique.go:449`) et la
   vue A « qui contredit la vue B » sur ces builds (`internal/profile/ecriture.go:93-94`, `:160-161`).
5. **Notre libellé des pings est faux**, de la même erreur qu'il a corrigée (`internal/grammar/pings.go:82-83`).

Numéros 162 à 165, 167, 170 et 171 de son schéma : aucune entrée dans sa chronique, « pris par d'autres lignes » (branches
non fusionnées). D'autres changements arrivent donc chez lui : la veille est à rejouer avant de poser le tag.

## 1. Inventaire, changement par changement

Légende de chaque fiche : **Quoi** (ce que ça corrige ou ajoute) ; **Chez nous** (déjà fait / en partie / absent, avec la
ligne lue) ; **Sert à** (2D et stats de LevelUp, 3D seule, rien) ; **Scène** (sa scène ou son hôte lit-il le canal) ;
**Risque** ; **Taille** ; **Couches** (G = `grammar.Rev`, K = `killsource.Rev`, O = `objectives.Rev`, P = `profile.Rev`,
F = schéma des faits, D = schéma du document). Une montée de G entraîne K et O (ils hachent sa valeur).

### A. Déjà chez nous, ou sans objet

**E01. Tests de mesure des touches explosives** (`3c5b5bca`, `658c8546`).
Quoi : deux tests de recherche (Disrupteur, Cindershot) ; aucun code de production. Constat utile : les touches du Cindershot
ne se voient pas dans les messages de dégât. Chez nous : sans objet (notre règle du Disrupteur est déjà publiée, v1.11.0,
chronique `replay/document_chronicle.go:5203`). Sert à : rien. Scène : non. Risque : aucun. Taille : nulle. Couches : aucune.

**E02. Portage du crâne borné par la prise et le lâcher de l'arme-balle** (`aebe990c`, `91865563`, `46132b86`).
Chez nous : déjà fait, v1.12.0 (`replay/skull_carries_held.go:40` et `:70`, chronique v155 point 3). Rien à reprendre.

**E03. Zone du corps de chaque touche** (`d862b95a`).
Chez nous : déjà fait, v1.12.0, et plus complet (zone ET os : `internal/grammar/vue_a_charges.go:145-148`, chronique v156).
Notre champ s'appelle `damage[].zone`, le sien `damages[].region` : son hôte (`cmd/infinite-theater-3d/serve_ledger.go:573`)
s'adapte à sa frontière, comme pour `damages` / `damage` (D-15). Rien à reprendre dans le décodeur.

**E08. Genre 13 (interruption du moteur) lu pour ne pas arrêter la trame** (`93eb6c72`).
Chez nous : déjà fait, mêmes largeurs, ouvert build par build (`internal/grammar/vue_a_charges_effets.go:28`,
`vue_a_charges.go:48-52`). Seule différence : il refuse une clé d'action au-dessus de 99 ; nous la traversons. Durcissement
à une ligne, à joindre au lot D1. Sert à : 2D et stats (la suite de la trame). Scène : non. Risque : faible.

**E09. Genre 117 (téléportation du translocateur) lu dans la liste** (`01a6bd22`).
Chez nous : déjà fait, par build (`vue_a_charges_effets.go:68`, `vue_a_charges.go:89-93`). Rien à reprendre.

**E14. Montée des révisions de couche** (`96088855`, et `83884653`, `df4c8d4d`, `c8976349`, `4c071425`, `6f18243a`,
`9cebce18`, `ff381796`, `4eb74309`, `aea867a2` pour leur part mécanique). Sans objet : nos révisions se posent à la clôture.

**E19. Une manche que le film ouvre pour tout le monde d'un coup est une manche** (`c6a16bd2`, troisième cause).
Chez nous : déjà fait autrement (`internal/facts/objectives/round_reset.go:51`). Notre règle est plus stricte (score de mode
et score personnel à zéro, au moins la moitié des sièges, dans la seconde) ; la sienne demande un enregistrement tout à zéro
de chaque siège de la manche d'avant, au même instant, n'importe où dans la manche. À MESURER sur nos films CTF à prolongation
courte (M5) avant de toucher quoi que ce soit. Sert à : 2D et stats. Scène : non.

**E22. Deux armes nommées au ramassage (Heatwave classée, second Bulldog)** (`c13a26be`).
Chez nous : les deux tags sont connus (`weaponcanon/data/canons.tsv:102` et `:180`, vérifié). Le nom au ramassage vient de
la table de l'appelant (déduit) : à contrôler côté LevelUp, pas dans le décodeur.

**E28. Les deux drapeaux placés depuis la variante de carte** (`43e17cf7`).
Changement de son hôte ; dans le décodeur, seul le numéro de schéma monte. LevelUp passe déjà les socles
(`apps/go-api/internal/replaybuild/flagspawns.go:54`, vérifié). Reste à contrôler que les socles neutres
(`ctf_neutral_include`) y sont (déduit : non lu). Sans objet pour le décodeur.

### B. Lecture des vieux films (le plus important pour LevelUp)

**E12. Les films des versions 1.8, 1.9 et 1.10 n'écrivent pas le « genre de coup » dans le message de tir** (`c63876f2`).
Quoi : le message de tir (genre 36) lit 3 bits que ces vieux films n'écrivent pas ; toute la suite de la trame est lue de
travers. Sa mesure sur deux films : 1 823 coups mal lus, 6 492 messages perdus dont 1 748 dégâts et 185 morts.
Chez nous : absent. Nous lisons ces 3 bits sans condition (`internal/grammar/vue_a_charges_tir.go:111`).
Sert à : 2D et stats (tirs, touches, dégâts, précision des vieux matchs). Scène : non (aucun canal neuf).
Risque : lecture prouvée dans l'exécutable et sur film ; la frontière « majeure 40 » est supposée (il n'a aucun film de cette
majeure). Chez nous la porte doit passer par le profil du build (D-17), pas par un seuil de version. Taille : moyen.
Couches : G, K, P. Dépend de : rien.

**E13. Fin du message de tir sur les films 1.8, et table des versions par genre lue genre par genre** (`347ec3c9`, `26e8ee5e`).
Quoi : (a) sur un film 1.8 le message de tir s'arrête avant la position finale ; (b) un film dont UNE entrée de la table des
versions diffère n'est plus refusé en entier : seul le genre concerné s'arrête. Avec les deux portes, son film 1.8 lit
20 898 trames sur 20 962.
Chez nous : absent. La queue est lue sans condition (`vue_a_charges_tir.go:148-171`) et une seule entrée différente rend
toute la vue A illisible (`internal/grammar/vue_a_versions.go:181-189`).
Sert à : 2D et stats, films 1.8 seulement. Scène : non. Risque : (a) est le signal du film lui-même (version 2 du genre 36),
prouvé ; (b) change la classe d'un film, donc touche trois de nos tests de classe. Taille : moyen. Couches : G, K, P.
Dépend de : E12 (mêmes fichiers).

**E04. Messages d'activation d'équipement (genre 30) gardés et publiés bruts** (`9964a1ad`, `6263f7bc`, `ac3cc00a`).
Quoi : canal neuf `equipmentActivations[]` (références, poignée, variante, mode, champs inconnus) et un compteur « listés
contre lus ». Chez nous : absent ; le genre reste fermé, mesure à l'appui (`internal/grammar/rev_chronique.go:449` : 3 trames
fermées sur 543). Cette mesure est faussée par E12 (son constat : « le genre 30 après chaque coup était un artefact »).
Sert à : rien pour LevelUp aujourd'hui (aucun champ n'a de sens établi). Scène : son hôte seul, dans le journal du match
(`cmd/infinite-theater-3d/serve_ledger_more.go:449`) ; sa scène web ne le lit pas (vérifié, 0 fichier).
Risque : champs « INFERRED », référence de l'auteur « non vérifiée sur un film » ; un canal publié sans lecteur de production
chez nous. Taille : moyen. Couches : G, F, D. Dépend de : E12 et E13, puis d'une nouvelle mesure (M2).

**E10. Genre 93 (capacité du Spartan) : formes « désactivation » et « emplacement »** (`58825a09`).
Quoi : il lit trois formes de plus (emplacements -1, 0 et 1) ; l'emplacement 2 reste refusé.
Chez nous : en partie. Seule la forme inhibée se lit (`vue_a_charges_effets.go:57-60`), les autres arrêtent la trame.
Sert à : 2D et stats (suite de la trame). Scène : non. Risque : largeurs lues dans l'exécutable, aucune vue sur film chez
nous ; ouverture par build seulement si des trames se ferment (D-17). Taille : petit. Couches : G, P.

**E11. Téléportations écrites en milieu de trame publiées** (`af6a83ab`).
Quoi : 2 téléportations sur 62 (sa mesure, 97 films) n'étaient pas en tête de trame et manquaient.
Chez nous : absent ; seule la tête de paquet est lue (`internal/grammar/transloc_events.go:135`, réserve écrite en tête du
fichier). Sert à : 2D (`translocations[]`) et résumé d'usage. Scène : oui, canal existant. Risque : faible (même charge, même
règle de rang que les tirs). Taille : petit. Couches : G, F si le fait change de forme, `UsageSummaryRev` si un compte monte.

### C. Objectifs (drapeau), côté stats

**E17. L'enregistrement tout à zéro d'un joueur qui part n'est pas une valeur** (`c6a16bd2`, première cause).
Quoi : ce zéro faisait lire « 1 puis 0 » comme « 0 » : tout ce qu'un joueur avait fait une seule fois était perdu.
Chez nous : en partie. Le siège repris par un remplaçant est traité (`internal/facts/objectives/seat_cuts.go:44`) ; le départ
SANS remplaçant ne l'est pas (`seat_cuts.go:24-25` le dit) et le départage garde la dernière suite (`score.go:260`).
Sert à : 2D et stats (captures, vols, prises par joueur). Scène : non. Risque : règle confirmée par lui sur 200 films ; à
prouver sur notre parc contre l'API. Taille : petit. Couches : O.

**E25. Le compteur de drapeau d'un joueur ne compte que s'il est écrit avec celui de son équipe** (`462a0e98`).
Quoi : écarte les fausses lectures qui devenaient un vol de drapeau, coupaient le portage du vrai porteur et perdaient le
lancer suivant. Sa mesure : 3 fausses lectures sur 3 403 événements, 49 films, vols ensuite égaux à l'API.
Chez nous : absent (aucune garde de ce type dans `named.go`, `named_series.go`, `round_bounds.go`).
Sert à : 2D (portages) et stats. Scène : non. Risque : faible, la règle retire seulement ; un film sans compteur d'équipe est
laissé tel quel. Taille : petit. Couches : O.

**E18. Un siège de la première manche que rien ne nomme est nommé par son rang dans la table des joueurs du film ; ce qui
reste sans joueur est compté** (`c6a16bd2`, deuxième cause : `slotidentity_seats.go`, `PontParManche.WithSeats`).
Chez nous : absent sous cette forme (`RoundIdentity` n'a que `CompletedByLines`, `CompletedByElimination`,
`CompletedByRoundResidue`). Mais nous avons une lecture plus directe pour les prises et le score (E23).
Sert à : stats. Scène : son hôte appelle `WithSeats` (`internal/build/options.go:55`). Risque : règle à quatre gardes,
confirmée par lui sur 200 films ; double possible avec notre lecture par entrée. Taille : moyen. Couches : O.

**E23. Les sièges d'une manche tardive (prolongation) nommés par l'entrée `i57` du film** (`19e072fd`, `d5a7e9f0`).
Quoi : en prolongation courte les compteurs sont à égalité, tout nommage par les morts échoue et la capture gagnante sort
sans joueur. Le film écrit la réponse dans le composant `i57`.
Chez nous : en partie. Nous lisons `i57` aux images-clés par la grammaire (`internal/grammar/statborg_entries.go:43`) et
nommons par les plages de listage (`internal/facts/objectives/entry_identity.go:39`). Cette lecture ne sert qu'au score
(`replay/score_timeline_entries.go:19`) et aux prises de drapeau (`replay/flag_openings.go:24`) ; les captures et les vols
passent encore par le pont par morts. Son lecteur marche de `i0` à `i56` dans les trames ; le nôtre n'en a pas besoin.
Sert à : stats et 2D. Scène : non. Risque : chez lui un film reste faux (`c51bff59`) ; chez nous le risque est qu'une
image-clé ne tombe pas dans une prolongation de 45 s (à mesurer, M5). Taille : moyen. Couches : O (G seulement si la lecture
aux images-clés ne suffit pas). Dépend de : rien.

### D. Vies et socles

**E05. Un joueur qui ne meurt jamais ne perd plus sa vie à chaque silence de plus de 5 s** (`a5e1bc98`).
Quoi : partie personnalisée en solo, joueur immobile sous camouflage : la vie était coupée et une fausse mort listée.
Chez nous : en partie. Le repli nommé est toujours là (`replay/lives_decoupe.go:180-193`) ; nous avons une garde qu'il n'a
pas (un tir dans le trou contredit la coupure, `:181-188`) mais pas la sienne (corps créé avant le trou, aucun dans le trou).
Sert à : 2D et stats (fausses morts, vies). Scène : oui, canal existant (pistes). Risque : son constat est « INFERRED » ; la
décision doit rester un repli nommé et compté chez nous. Taille : petit. Couches : D.

**E06. Le socle d'arme n'est plus « plein » 30 s trop tôt** (`578f0538`, `9a5ff234`, `a441b934`, `3fec84ce`, `768ac9f8`,
`71b2bc29`, `b2fd254e`).
Quoi : le film crée un aperçu holographique de l'arme environ 30 s avant la vraie ; il était pris pour l'arme. Règle finale :
avance de 30,0 à 30,45 s et aucune prise prouvée ; une remise de manche n'est pas un aperçu ; une occupation fermée par la
remise n'accepte plus de prise.
Chez nous : absent (`replay/ground_weapon_pads.go:344-374` : chaque création au repos devient une occupation).
Sert à : 2D (socles) et stats (prises de socle par niveau, `sync/replayartifacts/padtiers.go`). Scène : oui, canal existant.
Risque : règle mesurée sur 84 films avec 9 exceptions sur 440 ; fenêtre chiffrée, donc à nommer et compter. Sept commits de
tâtonnement : lire le code final, pas les commits. Taille : moyen. Couches : D ; rattrapage `backfill-pad-tiers --force`.
Dépend de : les instants de remise de manche (`ResetStartsMS`, à ajouter à `objectives`, O à révision constante).

**E07. Les aperçus de socle sont publiés** (`6b8891f6`, `weaponPads[].previews[]`).
Chez nous : absent. Sert à : 2D possible (dessiner l'aperçu), rien aujourd'hui. Scène : aucun lecteur (vérifié : « no drawing
code »). Risque : champ sans lecteur de production. Taille : petit. Couches : D. Dépend de : E06.

### E. Canaux neufs que sa scène lit

**E16. Horloge de manche et horloge de prolongation** (`c1f2b689`, `40d52657`, `aea867a2`).
Chez nous : en partie. L'horloge de manche est déjà publiée (`replay/document_horloges.go:37`, lue par la marche de la
grammaire, `internal/grammar/canal_des_horloges.go:125`). L'horloge de prolongation (`i6`) est traversée mais pas collectée
(`internal/grammar/components_game_engine.go:101`). Son lecteur est un balayage par vote, « testé sur données de synthèse
seulement » : à ne pas reprendre, notre marche fait mieux.
Sert à : 2D (déjà lu, 3 fichiers) ; la prolongation servirait aux deux. Scène : OUI, 14 fichiers web (`roundsLogic.ts`,
`hud3d_logic.ts`, annonceur) et `serve_ledger_rounds.go:54`. Risque : collision de clé (constat 3). Taille : petit dans le
décodeur (collecter `i6`, publier), moyen dans le fork (adapter `normalizeRoundClock`). Couches : G, F, D.

**E20. Mode alternatif de l'arme et gâchette tenue** (`f3642424`, `4b1d3f9b`, `controlSpans[]`).
Quoi : le bit 3 des drapeaux de contrôle = mode alternatif laissé actif (Heatwave vertical, verrouillage de l'Hydra),
confirmé sur 12 films ; la gâchette tenue = charge supposée (Pistolet à plasma, Ravageur).
Chez nous : en partie. La gâchette est déjà lue et publiée en rafales (`internal/grammar/tir_continu.go:225`, `bursts[]`),
pour les armes à tir continu seulement et à la frame. Le bit 3 n'est pas gardé (`types/grammar_commandes.go:23-26` : accroupi
et saut seuls).
Sert à : 3D ; le mode alternatif peut servir à la précision par arme (Hydra). Scène : oui (`model/weaponCharge.ts:49`,
`model/aimHud.ts`), avec un repli sur la jauge quand le canal manque (`weaponCharge.ts:83`).
Risque : `trigger` est « INFERRED » et recoupe `bursts[]` (question Q2). Taille : moyen. Couches : G, F, D.

**E21. Canon du tir** (`f646ab43`, `shots[].secondBarrel`).
Quoi : un bit du message de tir, lu puis jeté, dit que le tir sort du second canon (missile guidé de l'Hydra, tir chargé du
Pistolet à plasma et du Ravageur). Confirmé sur l'Hydra, supposé pour le Heatwave.
Chez nous : absent (`internal/grammar/fire_events.go:240` : les deux bits sont lus et jetés).
Sert à : 3D ; et c'est une LECTURE là où notre `shots[].charged` est une estimation par la jauge. Scène : oui
(`model/shotFx.ts`, `scene3d/spreadShots3d.ts`, `serve_ledger.go`). Risque : faible. Taille : petit. Couches : G, F, D.

**E34. Changements de grenade sélectionnée** (`8d918331`, `grenadeSwaps[]`).
Quoi : le film envoie la sélection seule, sans compteur ; elle était ignorée. Avec elle, le type sélectionné égale le type
lancé 68 fois sur 68 (36 sans).
Chez nous : absent. Le fait est déjà lu et rangé, la publication l'écarte (`replay/grenade_reads.go:100`).
Sert à : 2D (grenade sélectionnée) et 3D. Scène : oui (`model/inventoryReading.ts`). Risque : faible, lecture confirmée.
Taille : petit (publication seule). Couches : D.

**E27. Vitesse du corps à chaque position** (`91380dd1`, colonnes `velT`, `vx`, `vy`, `vz` de `tracks[].fullRate`).
Chez nous : absent. La vitesse est lue et rangée dans les faits (`replay/filmfacts_directions.go:68`,
`internal/grammar/offline_aim.go:201`) ; elle n'est pas publiée.
Sert à : 3D seule (mouvement sans tremblement). Scène : oui (`web/src/lib/replay/replayFullRate.ts:83`), sans elle la scène
retombe sur les positions. Risque : poids du document (quatre colonnes par piste). Taille : petit. Couches : D.

**E33. Sprint et escalade datés à la milliseconde** (`f546c835`).
Chez nous : absent ; seules les commandes d'accroupi et de saut portent `ms0` / `ms1` (`replay/document_stances.go:54-59`).
Sert à : 3D. Scène : oui (`scene3d/posturesFilm3d.ts:8-9`), repli sur la frame. Risque : faible. Taille : petit. Couches : D.

**E24. Lignes de ping nommées par la table des chaînes du jeu** (`f40bc02d`, `d518b54b`).
Quoi : `fa73402f` est « Ennemi à <lieu> » (un ennemi), `34078605` « N ennemis à <lieu> », `5752b16e` la ligne de lieu.
Chez nous : absent, et faux : `fa73402f` est nommé « lieu » et `34078605` « ennemi » (`internal/grammar/pings.go:82-83`,
« mots déduits d'une capture d'écran ») ; la ligne `5752b16e` n'est pas acceptée.
Sert à : 2D (4 fichiers lisent `pings`) et 3D. Scène : oui (`model/replayPings.ts:73`, `Ping.EnemyCount` dans
`serve_ledger_places.go:332`). Risque : faible ; la ligne de lieu est confirmée sur UN film. `enemy` change de sens
(désormais vrai sur les deux lignes d'ennemi) : changement de valeur, pas de forme. Taille : petit. Couches : G, D.

**E15. Valeur du surbouclier pendant son épisode** (`3f78c09b`, `330fedca`, `caeafe61`, `equipmentEpisodes[].q`).
Chez nous : absent (`replay/equipment_episodes.go:49-71`). Sert à : 2D possible (jauge), rien aujourd'hui.
Scène : aucun lecteur trouvé, ni web ni hôte (vérifié par recherche). Risque : champ sans lecteur. Taille : petit. Couches : D.

### F. Lunette (3D seule)

Le rejeu 2D de LevelUp ne dessine pas la lunette (déduit : aucune lecture trouvée dans `apps/web/src/lib/replay` ni
`features/match-replay`). Sa scène lit l'état de lunette sur les points de piste (canal existant) : sans ces reprises, sa
scène sur notre décodeur afficherait des lunettes trop longues, donc moins bien que chez lui.

**E30. Ce qu'un coup a retiré, et l'ordre des messages d'un paquet** (`5c36691f`, `damages[].amt`, `zoomReads[]`).
Quoi : le message de dégât porte deux montants (santé, bouclier) et un signe, lus puis jetés. Confirmé dans l'exécutable et
sur 12 films (le second montant égale la chute du bouclier sur 5 033 coups).
Chez nous : absent (`internal/grammar/vue_a_charges.go:143-144` : sautés).
Sert à : 3D pour la lunette ; pour LevelUp c'est une piste sérieuse pour les dégâts par coup, aujourd'hui calculés
(question Q5). Scène : `amt` et `zoomReads` n'ont aucun lecteur (vérifié) ; la règle de lunette, elle, en dépend.
Risque : faible pour la lecture. Taille : moyen. Couches : G, F, D.

**E29. Un coup sort le joueur de la lunette** (`7f5bbbe9`), **E31. La lunette finit à la sortie écrite** (`6beca806`),
**E32. La lunette survit à la dernière position et finit au changement d'arme** (`84fc0a6c`, `f5a17d7a`).
Quoi : le film n'écrit pas ces sorties ; elles sont déduites de la règle du jeu lue dans l'exécutable. E29 lit aussi les
messages de lunette en milieu de trame.
Chez nous : absent (`replay/film_inputs.go:332`, `replay/zoom_state.go:60` ; têtes de paquet seulement,
`internal/grammar/zoom_events.go:40`).
Sert à : 3D seule. Scène : oui, par un canal existant. Risque : sorties DÉDUITES (règle du jeu, table de 26 armes relevée
dans les fichiers du jeu, `zoom_descope.go:74`) : chez nous c'est une règle nommée, avec sa table et sa provenance.
Taille : lourd (555 lignes chez lui, quatre fichiers). Couches : G, F, D. Dépend de : E30.

**E26. Lien projectile vers tir sous tirs croisés** (`14505caa`).
Quoi : quand deux tirs peuvent avoir lancé un projectile, la vitesse et la direction de départ écartent les rivaux.
Chez nous : absent (`replay/projectiles_tirs.go:54` : deux candidats = ambigu, aucun lien).
Sert à : 3D ; 2D seulement si LevelUp fournit les vitesses de lancement. Scène : oui, canal existant (`projectiles[].shot`) ;
son hôte fournit `LabelCatalog.LaunchSpeeds` (`internal/refdata/labels.go:261`).
Risque : ESTIMATION à seuils (rapport de 1/3 à 3, cône de 45 degrés) : repli nommé et compté obligatoire.
Taille : moyen. Couches : D. Dépend de : E21.

### Compte par statut

| Statut | Nombre | Éléments |
|---|---|---|
| Déjà fait | 6 | E02, E03, E08, E09, E19, E22 |
| En partie | 6 | E05, E10, E16, E17, E20, E23 |
| Absent | 19 | E04, E06, E07, E11, E12, E13, E15, E18, E21, E24, E25, E26, E27, E29, E30, E31, E32, E33, E34 |
| Sans objet | 3 | E01, E14, E28 |
| Total | 34 | les 60 commits de la plage y sont tous rattachés |

## 2. Liste fermée des reprises proposées, en lots

Version visée : `v1.13.0` (ajouts et valeurs corrigées, rien de cassé). Trois pistes peuvent tourner en parallèle : la piste
grammaire (D1 puis D2), la piste objectifs (D3) et la piste publication (D4). D5 et D6 attendent D2. D7 ferme.

| Lot | Contenu | Éléments | Parallèle avec | Couches |
|---|---|---|---|---|
| D1 | Vieux films : genre de coup, queue du tir, table des versions par genre ; puis remesure par build des genres 13, 93, 117 et 30 | E12, E13, E10, E08 (durcissement), E04 (mesure seulement) | D3, D4 | G, K, P |
| D2 | Messages : montants du dégât, canon du tir, bit de mode alternatif, téléportations et lunette en milieu de trame, pings, horloge de prolongation | E30 (lecture), E21, E20, E11, E24, E16 | D3, D4 ; APRÈS D1 (mêmes fichiers) | G, F, D |
| D3 | Objectifs du drapeau : départ, compteur d'équipe, nommage par l'entrée lue, mesure de la manche ouverte | E17, E25, E23, E19 (mesure), E18 (seulement si reste après E23) | D1, D2, D4 | O |
| D4 | Publication sans lecture neuve : vie sans mort, aperçus de socle, grenades, sprint daté, vitesse, surbouclier | E05, E06, E07, E34, E33, E27, E15 | D1, D2, D3 | D |
| D5 | Lunette | E29, E31, E32 | D6 ; APRÈS D2 | D |
| D6 | Lien projectile vers tir | E26 | D5 ; APRÈS D2 (E21) | D |
| D7 | Clôture : schéma 177, faits 39, une entrée de chronique qui cite ses numéros 158 à 176, `FORMAT.md`, goldens, révisions, résumé d'usage | tous | aucun | toutes |

Hors liste, avec la raison : E01, E14, E28 (sans objet) ; E02, E03, E09, E22 (déjà faits) ; son balayage de l'horloge par
vote (`signaux/roundclock.go`) et sa marche `i0` à `i56` (`signaux/statborg_entree.go`) : nous avons une lecture par la
grammaire ; la PUBLICATION du genre 30 (E04) tant que M2 n'a pas montré de messages lus.

Dans LevelUp, après la montée : régénération unique du parc, puis `backfill-usage-summary` si un compte change (E11),
`backfill-pad-tiers --force` (E06), `backfill-killsource --force` (E12, E13), comme la séquence du 09/12.

## 3. Canaux exigés par sa scène

Pour que son hôte COMPILE contre notre décodeur (vérifié par recherche des usages, pas par compilation) :

| Symbole employé par son hôte | Où | Réponse |
|---|---|---|
| `replay.RoundClock`, `doc.RoundClock.Points` | `serve_ledger_rounds.go:54`, `:97` | adapter à notre `[]ClockSample` (D-15) |
| `doc.EquipmentActivations` | `serve_ledger_more.go:450` | retirer la section dans le fork, ou publier (Q3) |
| `Shot.SecondBarrel` | `serve_ledger.go`, `serve_ledger_cache.go` | E21 |
| `Ping.EnemyCount()` | `serve_ledger_places.go:332` | E24 |
| `PontParManche.WithSeats` | `internal/build/options.go:55` | E18, ou retirer l'appel dans le fork (Q10) |
| `LabelCatalog.LaunchSpeeds` | `internal/refdata/labels.go:261` | E26 |
| `Damage.Region` | `serve_ledger.go:573` | adapter à `zone` (D-15) |

Pour que sa scène web RENDE comme chez lui :

| Canal | Lecteurs web | Sans lui |
|---|---|---|
| horloge de manche et de prolongation | 14 fichiers | plus d'horloge au HUD, manches et annonces dégradées : INDISPENSABLE |
| `shots[].secondBarrel` | 4 | effets de tir du second canon absents |
| `controlSpans[]` | 2 | repli sur la jauge pour la charge ; mode alternatif perdu |
| `grenadeSwaps[]` | 1 (plus la normalisation) | grenade sélectionnée en retard au HUD |
| `tracks[].fullRate` vitesse | 1 | corps qui tremblent en course |
| `stances[].ms0/ms1` sur sprint et escalade | 1 | datation à la frame |
| lunette sur les points de piste (valeurs) | canal existant | lunettes trop longues |
| lignes de ping (`text`) | 1 | ligne de lieu absente |

Sans lecteur chez lui (vérifié) : `weaponPads[].previews`, `equipmentEpisodes[].q`, `zoomReads`, `damages[].amt`.

## 4. Questions ouvertes, avec ma recommandation

- **Q1. `roundClock` : deux formes pour une clé.** Recommandation : garder notre liste (la changer casserait la promesse v1
  et le 2D), ajouter la prolongation dans un champ neuf (`overtimeClock[]`, même forme), adapter `normalizeRoundClock` dans le
  fork. À vérifier : nous ne publions que les états 1, 6 et 19 ; sa scène teste `rate !== 1`, ce qui tient (déduit).
- **Q2. `controlSpans.trigger` recoupe `bursts[]`.** Même bit du film. Recommandation : publier `controlSpans` avec `altMode`
  d'abord ; n'ajouter `trigger` que si M9 montre que `bursts[]` ne couvre pas les charges (armes hors tir continu), et l'écrire
  alors comme le fait brut dont `bursts[]` est la lecture dérivée.
- **Q3. Genre 30.** Recommandation : ne rien publier maintenant. Refaire la mesure D-17 après D1 ; ouvrir par build seulement
  si la règle des cinq occurrences fermées tient ; adapter le journal de son hôte en attendant.
- **Q4. Porte « genre de coup » : seuil de version ou profil par build.** Recommandation : profil par build (D-17), ouvert
  pour 1.8, 1.9 et 1.10. Notre parc a des films 1.11 et 1.12 : nous pouvons mesurer la frontière qu'il a dû supposer.
- **Q5. `amt` : seulement publié, ou source de nos dégâts par coup.** Recommandation : le publier sur `damage[]` (ajout),
  mesurer contre nos points calculés (M8), ne changer aucune statistique dans cette version.
- **Q6. Sorties de lunette déduites et table de 26 armes.** Recommandation : reprendre, comme règle nommée avec table datée
  et provenance (modèle : `damageeffects`), et un test `gamefiles` qui tient la table. Dernier lot : c'est de la 3D seule.
- **Q7. Lien projectile par vitesse de lancement.** Recommandation : reprendre avec un compteur de couverture propre
  (liens résolus par le lancement) ; LevelUp ne fournit pas les vitesses au 2D, donc aucun effet sur le 2D.
- **Q8. Aperçus de socle.** Recommandation : reprendre la correction (elle change les prises de socle par niveau, donc un
  rattrapage) et publier `previews[]` ; décider plus tard si le 2D dessine l'aperçu.
- **Q9. Vie sans mort.** Recommandation : reprendre sa garde EN PLUS de la nôtre, la compter comme une décision nommée
  dans la couverture, garder le repli compté pour les vies sans identité.
- **Q10. Nommage des sièges : son rang dans la table, ou notre entrée lue.** Recommandation : faire de notre lecture par
  entrée une étape du pont pour TOUS les événements nommés (E23), mesurer ce qui reste sans joueur, et ne porter le rang dans
  la table (E18) que s'il en reste. `WithSeats` se retire alors dans le fork.
- **Q11. Colonnes de vitesse et poids du document.** Recommandation : mesurer le poids (M13) ; si le surcoût dépasse
  quelques pour cent, les publier sur demande de l'appelant (option), que seul l'hôte de la scène pose.
- **Q12. `secondBarrel` contre notre `charged` estimé.** Recommandation : garder `charged` tel quel dans cette version,
  publier `secondBarrel`, mesurer l'accord (M9), remplacer l'estimation par la lecture dans une version suivante.
- **Q13. Manche ouverte (E19) : aligner notre règle sur la sienne.** Recommandation : ne rien changer sans un film de notre
  parc où notre règle refuse une prolongation que la sienne admet.

## 5. À mesurer sur nos films pour trancher

- **M1 (E12, E13, Q4).** Films du parc par build (1.8 à 1.13) et par version majeure ; trames fermées, tirs, touches, dégâts
  et morts lus, avant et après les deux portes, contre l'API ; les films 1.11 et 1.12 écrivent-ils le genre de coup.
- **M2 (E04, Q3).** Après D1 : messages de genre 30 listés et lus par build.
- **M3 (E06).** Occupations de socle retirées comme aperçus ; distribution de l'avance (attendu 30,0 à 30,45 s) ; prises de
  socle par niveau avant et après.
- **M4 (E05).** Vies recollées ; joueurs sans aucune mort écrite ; morts publiées contre morts de l'API.
- **M5 (E17, E19, E23, E18).** Films CTF du parc : captures, vols et prises par joueur contre l'API, avant et après chaque
  règle ; films à prolongation ; une image-clé tombe-t-elle dans chaque prolongation ; événements sans joueur restants.
- **M6 (E25).** Événements de drapeau d'un joueur sans compteur d'équipe au même instant.
- **M7 (E16).** Films qui portent une lecture de l'horloge de prolongation, et sa cohérence avec les manches.
- **M8 (E30, Q5).** `amt` contre `damage[].shield` et `body` calculés, par arme.
- **M9 (E20, E21, Q2, Q12).** Accord `secondBarrel` / `charged` (Pistolet à plasma, Ravageur) ; accord mode alternatif /
  second canon (Hydra, Heatwave) ; part des gâchettes tenues hors de `bursts[]`.
- **M10 (E11, E29).** Téléportations et messages de lunette en milieu de trame, par film.
- **M11 (E34).** Sélections envoyées seules ; accord avec le type de la grenade lancée ensuite.
- **M12 (E24).** Lignes de ping par identifiant de texte, dont `5752b16e`.
- **M13 (E27, Q11).** Poids d'un document avec et sans les colonnes de vitesse.

M1, M5 et M3 décident du contenu de la version ; les autres règlent des détails de forme.

## 6. Vérifié et déduit

Vérifié (relu dans les deux codes ou commande rejouée) : les 34 statuts et leurs lignes ; la collision de `roundClock` ; le
libellé inversé des pings ; la lecture sans condition du genre de coup et de la queue du tir ; le refus d'une vue A pour une
seule entrée de version différente ; l'absence de lecteur web pour `previews`, `q`, `zoomReads`, `amt` ; les usages de son
hôte listés au paragraphe 3 ; les révisions et schémas des deux côtés (nous : schéma 157, faits 38, `grammar-2026-12-12`,
`killsource-2026-12-09`, `objectives-2026-11-29`, `us9` ; lui : schéma 176, faits 33, `grammar-2026-12-27.2`,
`killsource-2026-12-18`, `objectives-2026-12-24.2`, `us7`).

Déduit (à confirmer) :

- E12 explique nos deux mesures sans cause sur 1.9 et 1.10 : se confirme par M1.
- Notre lecture de `i57` aux images-clés suffit en prolongation courte : se confirme par M5.
- Le rejeu 2D ne dessine pas la lunette : se confirme en demandant à la session du rejeu, ou par une recherche plus large.
- `trigger` et `bursts[]` disent la même chose pour les armes à tir continu : se confirme par M9.
- Les effets chiffrés de chaque fiche : ce sont ses mesures ; nos mesures M1 à M13 les remplacent.
- La compilation de son hôte ne demande rien d'autre que le tableau du paragraphe 3 : se confirme par l'essai de
  compilation de l'agent de fusion (une erreur sur un type absent peut en cacher d'autres).
