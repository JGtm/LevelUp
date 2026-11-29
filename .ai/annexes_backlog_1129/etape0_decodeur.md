# Étape 0, partie décodeur : instruction sur pièces (2026-11-29)

Plan : `.ai/PLAN_BACKLOG_2026-11-29.md`, item 0.2. Lecture seule : rien n'est écrit dans LevelUp ni dans la brique.

## Suppositions et méthode

- « Tête de la brique » = `origin/main` du dépôt du décodeur, commit `ff2be8b` (v1.6.1). Le code est relu dans le cache
  de modules Go, `halo-infinite-film-decoder@v1.6.1`. Vérifié : aucune PR ouverte sur le dépôt, dernière release v1.6.1.
- Les chemins sans préfixe sont ceux de la brique. Les chemins de LevelUp commencent par `apps/` ou `config/`.
- « vérifié » = fichier relu, commande rejouée ou rejeu publié du poste relu. « déduit » = raisonné, avec ce qui le
  vérifierait.
- Mesures faites ici : lecture de quatre rejeux publiés du poste (schéma 127), un à la fois. Aucun film décodé, aucune
  base ouverte, aucun appel à l'API Halo. Une lecture de la tête publique de libfilmshell (un fichier).
- Joueurs désignés par un rang (J0, J1...). Films par leurs 8 premiers caractères.
- Effort : S (moins d'une demi-journée d'agent), M (une journée), L (plusieurs jours, issue incertaine).

## Ce qui contredit une hypothèse du plan (à lire d'abord)

1. **F1.6 est déjà fait.** L'enregistreur à part de la passe du verdict de mode existe depuis la v1.6.0
   (`replay/build_objectives_live.go:156-167`). Vérifié.
2. **F5.1 est déjà fait.** `medalLabels` est déclaré dans le document du décodeur depuis la v1.5.0
   (`replay/document.go:300`). La liste « servis seuls » de LevelUp ne contient plus que `ShieldCycles`, calculé par
   LevelUp à la requête : G.2 ne peut pas la vider. Vérifié.
3. **G.1 est déjà fait.** L'étape `scoreTimeline` de `replay-equiv` hache les joueurs du tableau et leurs stats depuis
   la montée v1.6.1 (`apps/go-api/internal/replaybuild/etapes_observees.go:17`, `filmfacts_cuisson.go:406`). Vérifié.
4. **F4.5 est fait pour moitié, et l'autre moitié n'est pas dans le décodeur.** Le lâcher à l'image de la reprise est
   corrigé et testé depuis la v1.5.0 (`replay/usage_summary_owners.go:119`). L'écart restant sur les poses vient de la
   lecture stricte du site. Vérifié.
5. **F5.5 ne se fait pas dans la brique.** Les lots `film-grammar-lourd` et `film-replay-reste` sont dans la CI de
   LevelUp (`.github/ci/go-shards.txt:120` et `:126`). La CI de la brique n'a pas ces lots. Vérifié.
6. **F7.2 casse la promesse de compatibilité.** Les deux constantes sont exportées par `decfilm` et marquées « retirée à
   la prochaine version majeure ». Les retirer en v1.7.0 est un changement cassant (ADR 0043). Vérifié.
7. **F1.3 et F1.4 : un renommage de champ est cassant lui aussi.** Les champs sont des champs Go exportés. Le
   précédent de la v1.6.0 est « champ conservé et déprécié » (commit `0cc5366`). Vérifié.
8. **F5.2 : la source des noms d'options existe, hors de l'exécutable.** libfilmshell porte 98 noms d'options, chacun
   vérifiable par son hachage (`src/game/options_data.rs` du clone local). Vérifié pour un nom, déduit pour les autres.
9. **F2.3 : libfilmshell n'a pas le groupe cherché.** Sa tête publique du 2026-11-29 porte les mêmes 11 groupes que
   la table de la brique, sans `btbflagevents.lua` ni groupe d'Assaut. Vérifié.
10. **F7.1 : la part de joueurs à lecture suffisante a déjà été recomptée** après la régénération du 24 novembre :
    46,12 % puis 57,63 % (14 018 joueurs). Le backlog dit le contraire. Vérifié dans l'annexe
    `l7_mesures_apres_regeneration.md`, piste D.
11. **G.4 pèse plus que « S ».** `backfill-killsource` saute un film sur `killsource.Rev`, qui n'a pas bougé depuis le
    2026-11-10. Si F4.1 change des vies sans que cette révision monte, G.7 ne recalcule rien. Vérifié pour la règle de
    saut, déduit pour la conséquence.
12. **G.1b ne tient pas dans le gate seul.** Le document ne porte ni famille de socle ni état par occupation. Vérifié
    sur un rejeu.
13. **G.5 parle de six témoins ; le manifeste en compte 19**, avec 29 décisions inscrites. Vérifié.

---

## 1. Items

### F1 — objectifs : drapeau et zones

#### F1.1 — 45 Grandes batailles sans calque de portages — À FAIRE (M)

- État (vérifié) : la règle est `Bursts > 0 && Captures > 0 && Captures <= Bursts && Steals > 0`,
  `internal/facts/objectives/flagfilm.go:78-80`. Appelants : `replay/build_objectives_live.go:160` et `:202`,
  `replay/gardes_de_cuisson.go:67`, `replay/porteurs_entrees.go:102`, `replay/flag_carries.go:252`.
- Déjà fait : la cause est prouvée sur un film (`be758198`), règle levée en essai non commité (7 porteurs sur 7).
  Pièce : `l7_drapeau_calque_perdu.md`. Aucune branche ne porte de correctif.
- Reste : une condition qui ne lit pas les rafales comme des captures. Deux populations : 3 films avec rafales
  (`be758198`, `9ae1d4ae`, `a991ea77`) et 42 films sans aucune rafale. La seconde n'est pas étudiée.
- Pistes de règle, toutes lues dans le film (déduit) : accord des captures lues avec les points de la courbe
  d'équipes (4 sur 5 à 0,2 s sur `be758198`) ; scripts de mode déclarés par le film (`ScanScriptsDuFilm`,
  `internal/grammar/film_scripts.go:37` : `btbflagevents.lua` ou `arenaflagevents.lua` désigne le mode). La seconde
  est un fait du film, pas une corrélation : à essayer d'abord. À vérifier : que les 45 films déclarent bien un script
  de drapeau et qu'aucun film hors drapeau ne le déclare.
- Mesure : les 45 films un à un (calque présent, temps de porteur à 2 s de l'API) ; les 189 CTF déjà reconnus
  (aucun ne perd son calque, aucun joueur juste ne devient faux) ; tous les films hors drapeau du parc : zéro reconnu.
  Compteur : `coverage.flagCarries.flagFilm`, `bursts`, `captures`, `steals`.
- Conflits : F1.2 (mêmes fichiers `porteurs_entrees.go`, `flag_carries.go`). Monte `objectives.Rev`.

#### F1.2 — porteurs faux au-delà de 8 sièges — À FAIRE (M)

- État (vérifié) : la bande de 8 sièges est ouverte depuis la v1.6.0 (`replay/porteurs_entrees.go:94`). Trois restes,
  pièce `b1_causes_des_portages_faux.md` :
  - bot arrivé en cours de match : portage écarté faute de piste (`replay/flag_carries.go:396-418`, compteur
    `noTrack`). Film `3b289bd8`. Correction déduite, non simulée : clé de piste par l'identifiant de bot.
  - premier occupant d'un siège non nommé par le pont : film `cfb85a58`. Correction déduite : nommer par l'entrée
    d'entité.
  - carte à 6 socles : 2 drapeaux publiés au lieu de 6 sur `5f90df2e` (`replay/flag_film_bases.go:105`,
    `readFlagFilmBases`). Non instruit.
- Mesure : les 13 films de la pièce B.1 (218 joueurs, 203 justes à 2 s aujourd'hui) : aucun juste ne devient faux ;
  puis les 189 CTF du parc sur le temps de porteur. Compteurs : `noTrack`, `unresolved`, `filmBases`.
- Conflits : F1.1, F1.3 (même fichier `flag_carries.go`).
- Risque : le troisième point n'a qu'un film témoin connu à 6 socles (`390b1de5` en est un second, à 3 socles par
  camp). Sans second film fautif, clore `[!]` avec le compte des cartes à 6 socles du parc.

#### F1.3 — `carrierTeamUnknown` renommé — À FAIRE (S), forme à décider

- État (vérifié) : champ `CarrierTeamUnknown`, balise `carrierTeamUnknown`, `replay/document_objectives_live.go:358`.
  Écrit à `replay/flag_carries.go:287`. Cité dans le critère de retrait d'un repli,
  `internal/facts/fallback/registre_replay_objectifs.go:48`.
- Reste : nouveau nom (proposition : `flagNotNamedByTeam`), commentaire juste, `FORMAT.md`.
- Forme recommandée : ajouter le champ neuf, garder l'ancien déprécié et non écrit (`omitempty`), comme
  `seatsBeyondBand` en v1.6.0. Un renommage sec casse l'API Go de la brique.
- Côté LevelUp à la montée : `internal/domain/replaydoc/coverage_objectives.go`,
  `internal/service/replayview/convert_coverage_objectives.go`, `internal/replaydiff/polarite_table.go`,
  `api/openapi.yaml`, `apps/web/src/lib/api/generated.ts`, et la décision de `config/replay_corpus.toml:478` qui nomme
  la mesure.
- Mesure : `390b1de5` (32 sur 32) et `084a804d` (41 sur 41) donnent la même valeur sous le nouveau nom.

#### F1.4 — `gaugeReads` et rejets sur la même base — À FAIRE (S)

- État (vérifié) : `GaugeReads` ne compte que la passe (`replay/flag_return_gauge.go:120`) ; les rejets additionnent
  passe et marche (`:201`, `:316`, `:319`). `FORMAT.md:733` le dit déjà en clair.
- Reste, au choix : compter `gaugeReads` sur passe plus marche (la valeur change sur tout film à drapeau), ou ajouter
  un champ pour la marche. Recommandation : champ neuf `gaugeWalkReads`, `gaugeReads` inchangé. L'égalité lues =
  publiées + écartées devient lisible sans changer une valeur existante.
- Mesure : sur 3 films à drapeau, lues (passe + marche) = non publiées + hors lâcher + ambiguës + posées.
- Conflits : F1.3 (même fichier de structure).

#### F1.5 — marqueurs d'objectifs et lettre des zones — À FAIRE (M à L)

- État (vérifié) : `origin/piste/bl-zones` (`e96205f`) ne porte que deux fichiers absents de la tête :
  `replay/zone_lettres_controle.go` (226 lignes) et son test. Le calcul est pur, sans appelant. Les types qu'il lit
  (`ZoneState.LetterRank`, `replay/document_zones.go:153`) existent à la tête. La branche part de la v1.5.0 : la
  reprendre par copie des deux fichiers, pas par fusion.
- Déjà fait : calcul mesuré, 231 lettres sur 231 (77 films de Bases), témoin négatif à 0.
- Reste :
  1. un balayage qui publie, pour les marqueurs, l'état et l'équipe. Le lecteur traverse déjà ces valeurs sans les
     rendre : `consumeNavpointVisualStateGroup`, `internal/grammar/components_navpoint_suite.go:53`.
  2. le versement aux faits persistés (schéma des faits 31 vers 32) et une étape observée de plus
     (`replay/observe.go`, liste fermée par un test).
  3. les compteurs dans `ZonesCoverage` (`replay/document_zones.go:305`) : lus, accordés, sans rattachement.
  4. compteurs de zones des anciens builds : un lecteur Go des définitions d'emplacements du tableau (chunk 0),
     présent seulement sur 1.12 et 1.13. Aucun n'existe dans la brique. Rust de Den en témoin, avec crédit.
- Incertain : le composant qui arrête 11 530 records de marqueur d'image-clé. Sa largeur n'est pas prouvée. Il n'est
  pas nécessaire au contrôle (les changements se lisent en delta). À clore `[!]` si la fermeture ne se prouve pas.
- Mesure : 77 films de Bases, accord 231 sur 231 lu dans le document ; `zoneStates` inchangé à l'octet ; films hors
  zones : compteur à 0.
- Conflits : aucun avec le drapeau. Touche les faits persistés et la liste des étapes, donc les références
  d'équivalence des 20 films.

#### F1.6 — compteur des émissions jetées hors Drapeau — DÉJÀ FAIT

- Preuve (vérifié) : `flagFilmSignalsOf` lit la table du Drapeau sur un enregistreur d'essai et ne verse rien au
  compte d'un film non reconnu (`replay/build_objectives_live.go:156-167`). `NamedEventsFromAutreFamille`,
  `internal/facts/objectives/named.go:292`. Test : `internal/facts/objectives/named_autre_famille_test.go`.
- La chronique de la révision cite le film du backlog : 1 952 puis 0 sur `60ae07c4`
  (`internal/facts/objectives/rev.go:365-369`).
- Reste : retirer la ligne du backlog. Témoin à garder : `60ae07c4` à 0 après v1.7.0.

### F2 — actions de score

#### F2.1 — Assaut : explosion et bonus sans nom — RECHERCHE À ISSUE INCERTAINE (M)

- État (vérifié) : la table `reponsesdejeu/data/reponses.tsv` a 11 groupes, aucun d'Assaut. Le film d'Assaut déclare
  les scripts du Slayer et des scripts de graphe Forge (pièce `a_score_verdicts_a3_a4_a5_a6.md`).
- Rien de fait dans le code. L'explosion se reconnaît par le compteur `bomb_detonations` (22 sur 22).
- Reste : trouver l'arbre des actions du mode dans les fichiers du jeu. Le mode est un graphe Forge, pas un script
  Lua : la source est à établir.
- Clôture négative prouvée si : les tags du mode d'Assaut de l'installation sont listés, et leurs réponses n'ont que
  des identifiants sans nom. Alors rien n'est publié, item `[!]`.
- Mesure si un nom est prouvé : les 8 films d'Assaut de la pièce, somme des actions = score de l'API par joueur ;
  zéro action neuve sur les films hors Assaut.
- À reprendre en même temps : sur `9f57c612`, un évènement de détonation porte un autre joueur que celui dont le score
  monte (pièce, « hors périmètre »).
- Conflits : F2.2, F2.3 (`reponsesdejeu/`, `replay/document_score_actions*.go`).

#### F2.2 — arbre des actions sur la version précédant `HI_1_11_0` — RECHERCHE À ISSUE INCERTAINE (L, Opus)

- État (vérifié) : les décalages déclarés ne valent que pour `HI_1_11_0` (`reponsesdejeu/decalages.go:27-47`). Les
  charges de vue A ne sont pas ouvertes sur `HI_1_10_0` : `EcritureDuBuildPour`, `internal/profile/ecriture.go:53-68`,
  n'a pas de cas pour ce build. La preuve de la ligne 1.11 dit pourquoi (`ecriture.go:90-93`).
- Reste : la table des genres de la vue A de 1.10. Tant que 2 990 trames restent arrêtées sur une soixantaine de
  genres, l'égalité avec l'API n'est pas testable.
- Clôture négative prouvée si : sur les films 1.10, aucune table de largeurs ne ferme les trames au bit (mesure de
  fermeture par genre), avec le compte des trames arrêtées avant et après chaque essai.
- Mesure : les 9 Grandes batailles Slayer 1.10 de la pièce (33 joueurs sur 232 exacts aujourd'hui) ; trames arrêtées
  par film ; aucun changement de sortie sur 1.11, 1.12, 1.13.
- Conflits : F3.1 (même table `ecriture.go`, mêmes lecteurs `internal/grammar/vue_a_charges*.go`), F3.4 (tables du
  profil). **F3.1 pour 1.10 et F2.2 sont le même travail.**

#### F2.3 — 34 Grandes batailles à drapeau — RECHERCHE À ISSUE INCERTAINE (L, Opus)

- État (vérifié) : aucun groupe `btbflagevents.lua` dans la table de la brique, ni à la tête publique de libfilmshell
  le 2026-11-29 (mêmes 11 groupes, fichier `src/game/events_data.rs`). La table de la brique « se régénère depuis
  libfilmshell » : cette voie est fermée.
- Reste : dériver l'arbre depuis les scripts du jeu. Le générateur de Den n'est pas dans son dépôt (déduit : son
  fichier dit « généré depuis les fichiers du jeu », aucun outil de génération dans le clone local).
- Première étape, courte : chercher le script dans l'installation avec la brique `halo-infinite-files-reader`. La
  recherche du 23 novembre a vu 293 tags de Lua compilé et 151 tags de script sans y chercher ce fichier.
- Clôture négative prouvée si : le tag est absent des archives lisibles, ou présent en code compilé dont l'ordre des
  évènements ne se dérive pas. Pièces attendues : la liste des tags cherchés et ce qui manque.
- Mesure si trouvé : accord des couples (rang, mot de texte) au-dessus de 99 % sur les 34 films (13,5 % aujourd'hui) ;
  somme des actions = API.
- Conflits : F2.1, F2.2.

#### F2.4 — temps forts « mode » en Extraction — RECHERCHE À ISSUE INCERTAINE (S)

- État : non mesuré. Je n'ai pas ouvert la base, donc je ne sais pas si le parc a un film d'Extraction. La table
  des réponses a un groupe `eevents.lua`.
- Reste : une requête sur le registre (variante d'Extraction avec film archivé), puis la mesure sur un film.
- Clôture `[!]` prouvée par le résultat vide de la requête.
- Aucun code attendu dans la brique.

### F3 — builds anciens et grammaire

#### F3.1 — genres 13, 27, 93, 117 — RECHERCHE À ISSUE INCERTAINE (M)

- État (vérifié) : table `internal/profile/ecriture.go:97-131`. Abstentions écrites : genre 27 en 1.12 (2 messages,
  ligne 108), genre 117 en 1.11 (36 fermées sur 37, ligne 128).
- Reste : mesurer d'autres films 1.12 et 1.11. Le parc a 145 rejeux 1.12 et 57 rejeux 1.11.
- Clôture négative prouvée si : sur tout le parc du build, le genre a toujours moins de cinq messages (27 en 1.12),
  ou une trame reste non fermée (117 en 1.11). L'abstention reste alors, avec le compte.
- La partie 1.10 est F2.2.
- Mesure : par build et par genre, messages lus et trames fermées au bit ; zéro trame fermée devenue non fermée.
- Conflits : F2.2, F3.4. Monte `profile.Rev` et `grammar.Rev`.

#### F3.2 — nom court des répliques avant `HI_1_12_0` — RECHERCHE À ISSUE INCERTAINE (M)

- État (vérifié) : `chattername/table.go:47`, `layoutsConnus` ne contient que 1.12 et 1.13. L'en-tête du fichier
  dit le décalage de 205 entrées sur 1.10 et 1.11.
- Reste : la preuve du décalage. L'accord par la priorité est de 781 sur 808, 400 sur 426, 489 sur 496 : pas 100 %.
- Clôture négative prouvée si : sur un échantillon large de films 1.10 et 1.11, les désaccords ne se réduisent pas à
  une entrée connue (comme `knockback` en 1.12). Les films restent sans nom, comptés.
- Mesure : `coverage.chatter.named` et `unnamed` par build (0 sur 52 734 aujourd'hui) ; 1.12 et 1.13 inchangés.
- Conflits : aucun (paquet isolé).

#### F3.3 — limites des calques et gestes — RECHERCHE À ISSUE INCERTAINE (M)

- État (vérifié) :
  - gestes (mêlée, lancer amorcé) : publiés seulement à pleine cadence des commandes,
    `replay/document_gestes.go:146`. Ce sont pourtant des messages de la vue A, pas des échantillons.
  - accroupi et saut : porte de cadence, `replay/document_stances_commandes.go:112-121`.
  - verdict de cadence : `types/grammar_commandes.go:94`.
- Reste, point par point :
  1. gestes sur 1.9 à 1.11 (29 160 lectures retenues) : prouver que le message est écrit à chaque geste quelle que
     soit la cadence. Mesure : part des éliminations au corps à corps de l'API précédées d'un geste de mêlée du même
     joueur, sur 1.11 contre 1.13. Si les parts sont égales, la porte s'ouvre pour les gestes.
  2. accroupis et glissades au-delà de 7 films : non instruit.
  3. saut à 30 Hz : limite physique de l'enregistrement, clôture `[!]` attendue.
  4. sens des quatre booléens d'un rechargement : inconnu, clôture `[!]` attendue sans vérité.
- Conflits : aucun avec les autres pistes. Un renommage des booléens du rechargement toucherait un champ que la
  scène 3D peut lire (section 5).

#### F3.4 — profil `HI_1_5_1` — À FAIRE (S)

- État (vérifié) : sept builds connus, `internal/profile/build_profile.go:61-69`. `HI_1_5_1` n'y est pas. Le film
  `58e6f72a` est dans l'archive du poste (33 morceaux), sans rejeu publié.
- Reste : lire le format de son premier morceau et le comparer aux cinq formats connus. S'il égale celui d'un build
  connu, ajouter les lignes du profil avec la preuve sur ce film.
- Limite : un seul film. La règle « ouvert là où c'est prouvé » peut conduire à garder l'écart nommé et compté, ce
  qui est déjà l'état actuel (`ErrUnknownBuild`).
- Mesure : part de paquets fermés sur ce film ; aucun autre film ne change.
- Conflits : F2.2 et F3.1 (tables du profil).

#### F3.5 — coup d'envoi 0,9 s plus tôt sur trois anciens builds — RECHERCHE À ISSUE INCERTAINE (S)

- État (vérifié) : le coup d'envoi vient de la première lecture de l'horloge qui court,
  `replay/t0_horloge.go:83-101`. Le départ est `instant - temps écoulé lu`.
- Constat sur trois rejeux publiés (vérifié) : l'horloge est quantifiée par pas de 0,55 s environ. Sur `fb1a1a72`
  (1.13) et `084a804d` (1.10), la première lecture qui court vaut la limite : le départ est lu (`startRead` vrai).
  Sur `a521164d` (1.4.1), `startRead` est faux : la première lecture a déjà perdu deux pas, et le départ est déduit
  d'une valeur arrondie.
- Hypothèse (déduit) : sans départ lu, le temps écoulé lu est surestimé d'au plus un pas, donc le coup d'envoi tombe
  jusqu'à 0,55 s trop tôt. L'écart avec les builds récents (0,9 contre 0,36 s) est du même ordre.
- Ce qui le vérifie : croiser, par build, `coverage.t0Film.startRead` et l'écart au coup d'envoi d'avant. Si les
  trois builds sont ceux où `startRead` est faux, la cause est établie.
- Règle générale possible : sans départ lu, prendre le plus tardif des départs déduits des premières lectures. Aucun
  seuil.
- Clôture négative prouvée si : les trois builds ont `startRead` vrai. La cause est alors dans l'ancien détecteur de
  mouvement, que plus rien ne lit.
- Conflits : aucun. Change `t0FilmMs`, donc le coup d'envoi de LevelUp (ADR 0050) sur ces films.

### F4 — vies, identités, véhicules, équipement

#### F4.1 — vie sans tracé — À FAIRE (S à M)

- État (vérifié sur le rejeu publié `fb1a1a72`, schéma 127) : J3 a 18 morts et 17 tracés. Morts aux images 12 571 et
  12 999 : aucune vie publiée entre les deux. La couverture le montre déjà : `coverage.tracks.slotsArmes` vaut 145,
  `published` 144, `gaps` 3. La somme des morts plus les quatre vies ouvertes à la fin donne 145.
- Reste : la liste du parc, puis la cause. Le compteur `slotsArmes` vient de `replay/positions_porte.go:107`.
- Mesure du parc (à faire par la piste, sur les rejeux publiés, sans décodage) : rejeux où `slotsArmes` dépasse
  `published` sans refus compté ; par joueur, morts du tableau contre tracés.
- Gate : la vie retrouvée sur `fb1a1a72` (145 publiées, la réplique de l'image 12 993 nommée) ; aucun tracé perdu
  ailleurs ; ce film est dans le corpus d'équivalence et dans le gate du corpus.
- Conséquence : les vies changent. Voir G.4 pour la reprise du journal des morts.
- Conflits : F4.2 (pont et nommage des vies).

#### F4.2 — « vies publiées sans identité » — À FAIRE (S)

- État (vérifié) : alerte en `slog.Error`, `replay/unnamed_lives.go:238`.
- Déjà instruit pour le parc (annexe `l7`, section 5, et `f7_rejeux_sans_build.md`) : 1 466 vies sans nom, toutes dans
  les 5 rejeux sans section d'identification (format 20, refus `sans_section`). C'est un état connu, pas un défaut de
  lecture.
- Reste : confirmer que les 4 films du banc sont de ce cas (déduit : deux films sans section sont dans le corpus,
  `50247b26` et `a349fea8`), puis baisser l'alerte en avertissement nommé quand le film n'a pas de section.
- Mesure : compte des vies sans nom par film et par type d'occupant sur les 13 films du banc ; zéro alerte sur un
  film avec section.
- Conflits : F4.1.

#### F4.3 — cinq pièces montées sans porteur — À FAIRE (S)

- État (vérifié) : compteur `turretParentUnknown`, `replay/vehicle_turrets.go:151`, posé quand le parent lu ne désigne
  aucun châssis connu.
- Piste (déduit) : sur `084a804d`, la couverture des véhicules donne 184 vies lues, 108 publiées, 74 fusionnées, 2 sans
  position, et un châssis inconnu compté 7 fois. Un parent qui désigne une vie fusionnée ou non publiée n'a plus de
  slot publié. Vérification : pour les 5 pièces, dire si le slot parent est celui d'une vie fusionnée.
- Mesure : les 3 films, 5 pièces ; 2 619 pièces du parc, aucun porteur changé.
- Conflits : F4.4 (même cause probable, mêmes fichiers).

#### F4.4 — 33 collages sur un véhicule sans cible — À FAIRE (S à M)

- État (vérifié) : cible résolue par `cibleDuParent`, `replay/projectiles_colles.go:102` ; compteur
  `coverage.projectiles.attach.unresolved`. Ce compteur additionne toutes les causes (333 sur `084a804d`) : les 33 en
  sont un sous-ensemble.
- Reste : relier le slot parent aux vies de véhicule fusionnées (même piste que F4.3), ou nommer le repli.
- Mesure : les 33 cas, cible à moins de 2 m de la position du collage ; les 7 cas déjà résolus inchangés ;
  `unresolved` ne monte nulle part.
- Demande de schéma : un compteur à part pour « parent de l'archétype des véhicules, non publié », aujourd'hui noyé.
- Conflits : F4.3.

#### F4.5 — équipement, une seule règle — DÉJÀ FAIT côté décodeur ; reste côté site

- Lâcher à l'image de la reprise : corrigé en v1.5.0. `atLacher`, `replay/usage_summary_owners.go:119` ; appel
  `replay/usage_summary.go:293-296` ; test `TestUsageSummary_PlaceReprisePileALImageDuLacher`,
  `replay/usage_summary_bords_test.go:20`. Vérifié.
- Poses déployées : le décodeur lit « ou juste avant » exprès (`atOrJustBefore`, ligne 94 ; test
  `TestUsageSummary_MurDeployeApresLaMortDuPoseur`, ligne 45). Le site lit strictement :
  `apps/web/src/features/match-replay/model/equipmentGestures.ts:111-115`. Vérifié.
- Reste : aligner le site sur le décodeur. C'est du web, dans `features/match-replay`, donc la piste C de LevelUp.
  Aucun changement de brique.

#### F4.6 — part de C.6 qui relève du décodeur — SANS OBJET tant que C.6 ne verse rien

- État (vérifié) : le décodeur publie la fin de vie `deleted` comme un fait, avec un compteur de suppressions non
  prouvées (`replay/tracks_fin_par_commande.go:75`). La ligne « mort » non prouvée est écrite par le fil du site.
- À croiser par C.6 : pour les 128 corps, la valeur de `coverage.tracks.lifeEnds.deletionsUnproven`. À zéro, rien ne
  relève du décodeur.

### F5 — outillage, tests, documentation

#### F5.1 — `medalLabels` déclaré — DÉJÀ FAIT

- Preuve (vérifié) : `replay/document.go:298-300`, `replay/document_medal_labels.go`, `FORMAT.md:879`. Côté LevelUp,
  `apps/go-api/internal/testutil/replay_servis_seuls.go:28-33` le note « champ jumeau depuis la v1.5.0 ».
- Conséquence pour G.2 : la liste garde `ReplayDocument.ShieldCycles`, calculé à la requête par LevelUp. La vider
  demanderait de déclarer ce champ dans la brique : décision, pas un dû.

#### F5.2 — nom des options de variante — À FAIRE (M), décision préalable

- État (vérifié) : le document ne publie aucune option ; seul `flagReturnS` est tiré d'un hachage
  (`replay/document_regles.go`). Pièce : `e3_noms_des_options.md`.
- Source trouvée (vérifié) : le clone local de libfilmshell porte `OPTION_NAMES`, 98 lignes hachage et nom,
  « généré depuis les fichiers du jeu », licence MIT. Le seul nom déjà connu y figure avec son hachage `0x2b16b76f`.
- Chaque nom se prouve par son hachage (murmur3 du nom en minuscules). C'est la même preuve que pour les noms de
  réplique.
- Décision à prendre : le plan v1.6.0 excluait la table du tiers pour les options ; la règle du projet dit que les
  tables de Den se reprennent avec crédit. Reprendre les 98 noms, vérifiés un à un par hachage, lève la recherche dans
  l'exécutable.
- Reste (trois petits items de la pièce) : paquet de hachage et table ; `rules.options` publié ; compteur lus, nommés,
  sans nom.
- Mesure : part des 30 hachages testés que la table nomme ; chaque ligne rejouée par son hachage ; une option sans nom
  reste publiée avec son seul hachage.
- Conflits : aucun (paquet neuf, `replay/document_regles.go`).

#### F5.3 — jeux d'entrées figés et canaux neufs — À FAIRE (M)

- État (vérifié) : les 8 films ont déjà un fichier par canal à côté du blob de base (`commande_`, `degats_`,
  `entites_`, `equipement_`, `horloges_`, `jeu_`, `medailles_`, `presences_` dans `replay/testdata/`), chacun avec son
  test `replay/golden_<canal>_test.go`. Répliques, gestes, vitalités, collages et apparence n'en ont pas.
- Reste : cinq fichiers par canal sur ce modèle. Le blob `inputs_` ne change pas, contrairement à ce que dit le
  backlog.
- Budget : `contractFixturesBudget = 11 << 20`, `replay/contract_fixtures_budget_test.go:52`. Les vitalités sont le
  canal le plus lourd (2 150 lignes par film en moyenne) : mesurer avant de figer.
- Mesure : un test par canal rouge quand la lecture est coupée (mutation), taille totale sous le plafond.
- Conflits : toute piste qui change un canal figé doit refiger après. À passer en dernier dans son worktree.

#### F5.4 — borne de fils tenue — À FAIRE (M)

- État (vérifié) : `MaxFils = 8`, `replay/options_vitesse.go:18`. La borne réelle est `Fils + 3`,
  `replay/film_scan_fils_borne_test.go:40-45`.
- Reste : un seul jeu de fils partagé entre la chaîne, les deux voies et les ouvriers. Le coût mesuré en v1.6.0 était
  de 4 à 17 % à 4 fils : c'est le risque de l'item.
- Mesure : `cmd/film-bench` sur les 13 films à 1, 2, 4 et 8 fils, relevé rangé dans `bench/releves/v1.7.0.tsv` ;
  sortie identique à l'octet (tests `TestFils*` et `TestVoie*`) ; job de détection de courses de la CI.
- Critère d'abandon à écrire avant : si le temps à 4 fils monte de plus de 5 %, clore `[!]` avec le relevé.
- Conflits : `replay/film_scan_*` (aucune autre piste).

#### F5.5 — lots de CI sous 6 minutes — À FAIRE (S, Haiku), dans LevelUp

- État (vérifié) : les lots sont dans `.github/ci/go-shards.txt` de LevelUp. Durées notées : lot lourd 377 s, lot
  « replay reste » 221 s de tests sur un runner lent.
- Les noms de tests des listes doivent exister dans la version épinglée de la brique (garde d'archlint). Les tests
  ajoutés par la v1.7.0 tombent dans les lots « reste ».
- Ordre : après G.2 (montée), sur le relevé de la CI de la montée. Avant, le recoupement serait à refaire.

### F7 — tirs

#### F7.1 — part des joueurs à lecture suffisante — À FAIRE (M, mesure seule)

- Déjà mesuré le 2026-11-24 sur le parc régénéré en v1.6.1 (vérifié, annexe `l7`, piste D) : 8 078 joueurs sur 14 018,
  soit 57,63 % (46,12 % avant). Le « 12 % » venait de 8 fixtures.
- Reste : la même mesure après G.6, et les causes des écarts. Hypothèse de la pièce, non vérifiée : le bilan par
  joueur estime par la couverture des messages, trop haut en 1.10, trop bas en 1.11 et en Super Fiesta.
- Mesure : sur les dix pires films de la pièce, `shotStats.coverage` contre la part de messages non lus.
- Aucun code. Dépend de G.6.

#### F7.2 — deux replis de précision retirés de la déclaration — À ÉCARTER en v1.7.0 (motif)

- État (vérifié) : `decfilm/replis_obsoletes.go:15` et `:21`, deux constantes exportées, dépréciées, « retirée à la
  prochaine version majeure ». LevelUp ne les cite plus (seul un commentaire d'archlint les nomme).
- Motif : retirer un symbole exporté en v1.7.0 rompt la promesse de la v1 (ADR 0043). À garder jusqu'à une `/v2`, ou
  à faire trancher par le user.

### G — LevelUp autour du décodeur

#### G.1 — `replay-equiv` : joueurs du tableau et stats — DÉJÀ FAIT

- Preuve (vérifié) : `buildBytesStepsAfter` contient `scoreTimeline` et `eliminations`
  (`apps/go-api/internal/replaybuild/etapes_observees.go:17`) ; l'étape hache `doc.ScoreTimeline.Players`
  (`filmfacts_cuisson.go:406-421`). La référence figée de la brique la porte : `replay/testdata/equivalence/fb1a1a72.tsv`,
  ligne `scoreTimeline`, 8 joueurs.
- Reste : contrôler qu'une mutation d'une stat d'un joueur change l'empreinte (un test), puis retirer la ligne du
  backlog.

#### G.1b — gate du corpus : socles par famille — À FAIRE (S à M), dépend de la brique

- État (vérifié) : trois décisions du manifeste pour une seule cause, `config/replay_corpus.toml:435-454`. Polarité
  des compteurs : `apps/go-api/internal/replaydiff/polarite_table.go:132` et `:151`.
- Constat (vérifié sur `084a804d`) : un socle publié n'a pas de famille (clés `x y z weapon spawns presence`), et la
  couverture ne ventile que les power-ups (`powerupOccupations`). Le gate ne peut pas ventiler seul `uncovered`,
  `ambiguous` et `unknown`.
- Reste : la brique publie ces compteurs par famille (armes, power-ups, équipements), champs neufs ; le gate compare
  par famille et la table de polarité reçoit les feuilles neuves.
- Conséquence d'ordre : G.1b n'est plus « avant F6 » seul. La partie brique entre dans une sous-piste F ; la partie
  LevelUp suit.
- Mesure : sur les 15 témoins de la décision, les compteurs des socles d'arme sont identiques entre v1.5.0 et v1.7.0.

#### G.4 — `backfill-killsource` : décision de saut — À FAIRE (S à M)

- État (vérifié) : `matchsAJour`, `apps/go-api/cmd/levelup/cmd_backfill_killsource_selection.go:137-159`. Clés :
  `decfilm.Rev` (`killsource-2026-11-10`), `IsolationDecoderRev`, `PlacementRev`. Les révisions de la grammaire
  (`grammar-2026-11-24`) et du profil n'y entrent pas.
- Déjà fait : journal des morts comparé sur 30 films, identique ligne à ligne.
- Reste : comparer vies, placement et tirs sur les 30 films copiés ; décider d'ajouter la grammaire et le profil.
- Point dur (déduit) : F4.1 ajoute des vies. Si `killsource.Rev` ne monte pas avec la v1.7.0, G.7 saute 1 454 films
  sur 1 460 comme le 24 novembre, et les vies du registre restent celles d'avant. Deux sorties : la grammaire entre
  dans la décision de saut, ou G.7 passe avec `--force`. À écrire dans le plan avant G.7.
- La façade n'expose que `decfilm.Rev`. Lire la révision de la grammaire depuis LevelUp demande un symbole de façade
  de plus (plafond de surface tenu par `archlint/film_facade_surface_test.go`).

#### G.5 — écarts du gate du corpus depuis la v1.3.9 — À FAIRE (M)

- État (vérifié) : 19 témoins et 29 décisions au manifeste. Les décisions v1.5.0 et v1.6.0 couvrent des écarts
  acceptés, pas des causes trouvées.
- Reste : remesurer sur v1.7.0, puis pour chaque repli actif et chaque compteur nommé faux, la cause dans le film.
  Les « quatre compteurs nommés faux pour 78 joueurs » n'ont pas de pièce à jour.
- Deux replis restent par construction sur les films sans section d'identification (`50247b26`, `a349fea8`) : « zéro
  repli actif » n'est pas atteignable sur ces deux témoins. À dire dans le critère.
- Dépend de F6 (binaire v1.7.0). F4.1 et F1.1 changent des témoins (`fb1a1a72`, les CTF) : décisions à réinscrire.

---

## 2. Champs publiés ajoutés ou renommés (schéma 127 vers 128)

Rien n'est retiré dans cette liste : un champ remplacé reste, déprécié et non écrit.

| Item | Champ | Nature |
|---|---|---|
| F1.3 | `coverage.flagCarries.carrierTeamUnknown` | remplacé par un nom juste ; l'ancien reste déprécié |
| F1.4 | `coverage.flagCarries.gaugeWalkReads` (nom à fixer) | ajout ; `gaugeReads` garde sa valeur |
| F1.5 | `coverage.zones` : lettres lues, accordées, sans rattachement ; état et équipe des marqueurs | ajouts ; calque neuf si les marqueurs se publient |
| F1.1 | calque `flagCarries` présent sur jusqu'à 45 films de plus | valeurs |
| F1.2 | portages et drapeaux publiés sur les cartes à 6 socles, portages de bot | valeurs |
| F2.1 à F2.3 | `scoreActions[]` et `coverage.scoreActions.complete` sur Assaut, 1.10, BTB drapeau | valeurs, seulement si prouvé |
| F3.1 | messages lus après les genres 27 et 117 sur 1.12 et 1.11 | valeurs de plusieurs calques |
| F3.2 | `chatter[].name` sur 1.10 et 1.11 | valeurs |
| F3.3 | `gestures[]` sur 1.9 à 1.11 ; `stances[]` accroupi et glissade sur plus de films | valeurs |
| F3.4 | un rejeu de plus (`58e6f72a`) | valeurs |
| F3.5 | `t0FilmMs` sur les films sans départ d'horloge lu | valeurs ; change le coup d'envoi de LevelUp |
| F4.1 | `tracks[]` : vies en plus | valeurs |
| F4.3, F4.4 | `vehicles[].carrier`, `attachments[].target` ; compteur des parents de véhicule non publiés | valeurs, un ajout |
| F5.2 | `rules.options[] {hash, kind, value, name?}`, `coverage.rules.options` | ajouts |
| G.1b | `coverage.padDating` et `coverage.groundWeapons` par famille de socle | ajouts |
| F4.2 | aucun champ ; niveau d'un message du journal | journal |

Fichier de faits persistés : schéma 31 vers 32 si F1.5 verse les marqueurs. Révisions qui montent : `grammar.Rev`,
`objectives.Rev`, `profile.Rev` ; `killsource.Rev` à décider avec G.4.

À la montée dans LevelUp (G.2), chaque feuille de couverture neuve ou renommée se reporte dans :
`internal/domain/replaydoc/coverage_*.go`, `internal/service/replayview/convert_coverage_*.go`,
`internal/replaydiff/polarite_table.go`, `internal/testutil/replay_non_servis_v160.go` (champs sans lecteur),
`api/openapi.yaml`, `apps/web/src/lib/api/generated.ts`, et les décisions de `config/replay_corpus.toml` qui nomment
une mesure renommée.

---

## 3. Découpage proposé (3 worktrees à la fois)

Règle commune, reprise de la v1.6.0 : une sous-piste ne touche ni les constantes de révision, ni la chronique
(`replay/document_chronicle.go`), ni les références figées (`replay/testdata/`, `revision/`, `types/testdata/`), ni
`replay/layers.go`. Elle rend un fragment ; le pilote monte les révisions et refige une fois, en F6.1. Sans cela,
toutes les pistes se heurtent sur ces fichiers.

Vague 1 :

- **wt-bl29-drapeau** (Sonnet) : F1.3, F1.4, puis F1.1, puis F1.2. Un seul agent : les quatre touchent
  `replay/flag_carries.go` et `replay/document_objectives_live.go`.
- **wt-bl29-score** (Opus) : F3.4, F3.1 (abstentions), F2.2 avec la partie 1.10 de F3.1, puis F2.3, puis F2.1. Un seul
  agent : tables du profil, lecteurs de vue A et table des réponses.
- **wt-bl29-vies** (Sonnet) : F4.2, F4.1, puis F4.3 et F4.4 ensemble, plus le compteur par famille de socle de G.1b.

Vague 2 :

- **wt-bl29-zones** (Sonnet) : F1.5, par copie des deux fichiers de `piste/bl-zones`.
- **wt-bl29-gestes** (Sonnet) : F3.5, F3.3, F3.2.
- **wt-bl29-outils** (Sonnet) : F5.2 (après la décision), F5.4, puis F5.3 en dernier.

Hors worktree de brique : F2.4 (une requête sur une copie de la base, puis un film), F4.5 (web, piste C), F4.6
(attend C.6), F5.5 (LevelUp, après G.2), F7.1 (après G.6), G.4 et G.5 (LevelUp).

Ce qui bloque F6 :

1. les six worktrees rendus, chaque recherche close par un correctif ou par un `[!]` prouvé ;
2. les décisions du user : F5.2 (table de Den), F7.2 (écartée ou non), forme de F1.3 et F1.4, sort de G.4 ;
3. la partie brique de G.1b, puis sa partie gate ;
4. une revue des références refigées : 20 films d'équivalence, 8 jeux d'entrées, formes des types ;
5. le relevé de vitesse `bench/releves/v1.7.0.tsv` et le README à `@v1.7.0` (ligne 98 aujourd'hui à `@v1.6.0`) ;
6. les mises à jour de dépendances, à prendre juste avant le tag (aucune PR ouverte le 2026-11-29).

---

## 4. Branches distantes de la brique (vérifié le 2026-11-29, après `git fetch`)

| Branche | Tête | Travail non fusionné | Utile au plan |
|---|---|---|---|
| `origin/main` | `ff2be8b`, v1.6.1 | base de `feat/v1.7.0` | oui |
| `origin/piste/bl-zones` | `e96205f`, 2026-11-23 | deux fichiers : `replay/zone_lettres_controle.go` et son test | oui, F1.5, par copie |
| `origin/piste/g7` | `797f5e5`, 2026-11-23 | un gain de vitesse sur la récupération d'équipement, retiré sur mesure | non |

- Les deux branches partent de la v1.5.0 (`dc967c2`). La v1.6.0 est une fusion écrasée : un `git merge` de ces
  branches remonterait des centaines de fichiers déjà intégrés. Ne jamais les fusionner.
- `piste/g7` : -4 à -5 % sur le plus gros film, +2 % sur un film ancien. Décision du 2026-11-23, gardée pour mémoire.
- Le fetch a supprimé cinq références distantes périmées. Aucune branche `feat/v1.7.0` n'existe encore.
- Le worktree de lecture est en tête détachée sur v1.2.4, avec deux fichiers de recherche non suivis. Non touché.

---

## 5. Rejeu 3D du contributeur

Ce qu'il lit (vérifié dans `portage_complet_contributeur.md`, relevé de ses sources) : `tracks[].fullRate`,
`shots[].o`, `stances[]` (escalade, sprint, glissade), `drawnWeapons[]`, `damage[]`, `ammoReads`, `projectiles[]`
(hauteur, pleine cadence, collage, détonation), `grenades[].deto`, l'équipement. Sa scène reçoit le document de la
page hôte (décision D-15 de `.ai/PLAN_REJEU_3D_2026-11-15.md`).

Risque de la v1.7.0, item par item :

- Aucun item du plan ne retire ni ne renomme un de ces champs. Vérifié sur la liste de la section 2.
- F3.3 est le seul point sensible : `stances[]` gagne des lignes (accroupi, glissade) sur plus de films, et les
  booléens du rechargement pourraient être renommés. Consigne : pas de renommage, ajout seulement.
- F4.1, F4.3, F4.4 ajoutent des vies, des porteurs et des cibles : plus de données dans des champs qu'il lit déjà.
- F1.3 et F1.4 touchent la couverture, que sa scène ne lit pas (déduit : aucun lecteur de `coverage` dans son relevé).
- Le numéro de schéma passe à 128. Sa copie portée du décodeur emploie ses propres numéros (126, 127, puis 130) :
  collision déjà connue, à régler à son rebase, pas par la v1.7.0.
- Son module Go (cartes, armes, armures) ne dépend pas du décodeur.

Conclusion : la v1.7.0 ne casse rien qu'il consomme si les changements restent des ajouts. Ce qui le vérifierait à
coup sûr : son paquet web chargé sur un rejeu régénéré en v1.7.0, ce qui attend son accord sur le découpage.

---

## Classement

| Classement | Items |
|---|---|
| À faire (18) | F1.1, F1.2, F1.3, F1.4, F1.5, F3.4, F4.1, F4.2, F4.3, F4.4, F5.2, F5.3, F5.4, F5.5, F7.1, G.1b, G.4, G.5 |
| Déjà fait (4) | F1.6, F5.1, G.1, F4.5 (côté décodeur) |
| Recherche à issue incertaine (8) | F2.1, F2.2, F2.3, F2.4, F3.1, F3.2, F3.3, F3.5 |
| À écarter ou sans objet (2) | F7.2 (cassant), F4.6 (attend C.6) |
