# Étape 0 du plan du backlog du 6 décembre : items 0.1, 0.5 et 0.6

Date : 2026-12-06. Lecture seule, branche `feat/backlog-2026-12-06`. Décodeur lu dans le cache des modules Go, à la
version exigée par `apps/go-api/go.mod:14` (`halo-infinite-film-decoder v1.7.1`). Les chemins `replay/…` sans autre
préfixe désignent ce module ; les autres chemins sont ceux du dépôt LevelUp. « Vérifié » : relu dans le fichier ou
commande rejouée. « Déduit » : raisonné, avec la pièce qui le vérifierait.

## Synthèse

| Item | Conclusion | Suite |
|---|---|---|
| 0.1 a | Confirmé : aucun chemin d'erreur pour un film sans section d'identification | Retirer l'entrée |
| 0.1 b | INFIRMÉ : l'écart existe, dans le décodeur v1.7.1 | Garder, item à porter au décodeur v1.8.0 |
| 0.1 c | Confirmé pour C-6 et C-7 | Retirer les deux lignes |
| 0.1 d | INFIRMÉ : ni `film_archive_dir` ni `GOWORK` ne sont traités | Garder l'entrée entière, la préciser |
| 0.1 e | Confirmé : recompte et causes écrits | Retirer l'entrée, cinq restes à la section « précision » |
| 0.5 | Titre = texte rangé en une langue ; la traduction à la lecture existe déjà pour les copies de modèle | Trois cas restants, un seul traduisible |
| 0.6 (1) | `StepInitialSync` n'est jamais atteint comme étape | Supprimer ou rebrancher |
| 0.6 (2) | D-4 laisse le sélecteur ouvert | Décision libre |

## 0.1 a : vies sans nom des films sans section d'identification

Conclusion : confirmé. Un film sans section d'identification ne produit plus d'erreur, ni dans le décodeur, ni dans
LevelUp. L'entrée peut être retirée.

Preuves :

- Vérifié, décodeur : `replay/unnamed_lives.go:235-267`, fonction `logUnnamedLives`. Le cas « film sans pont
  d'identité » sort en `slog.WarnContext` (ligne 255) puis `return`, AVANT le choix du message d'erreur. Le message
  « DOCUMENT INTERNE du sync » en `slog.ErrorContext` (lignes 262-266) n'est atteint que si un pont existe et laisse
  des vies sans nom, ce qui est le défaut que l'alarme doit garder.
- Vérifié, décodeur : le document interne du sync passe par cette même fonction avec `interne: true`
  (`replay/build_pistes.go:98-100`, `replay/porteurs_au_sync.go:155`). L'ordre des tests fait que `sansPont` prime
  sur `interne`.
- Vérifié, LevelUp : `internal/sync/killcollector/placement_des_vies.go` n'a qu'un seul `slog.ErrorContext`
  (ligne 132, échec d'écriture) ; le compte `porteurs_vies_sans_identite` sort en Info (lignes 315-325).
- Vérifié, LevelUp : le seul autre chemin est `internal/sync/killcollector/positions.go:305-310`. Un pont vide rend
  l'erreur « pont slot->xuid vide », que l'appelant journalise en avertissement (`positions.go:160-163`,
  « killsource: positions — passe ignoree ») avec le compteur `killsource_positions_sans_pont_identite`. La passe
  s'arrête là : le placement des vies et `PortagesAuSync` ne tournent pas pour ce film.
- Vérifié : recherche de `ViesSansIdentite`, `PontEtabli`, `aucun pont`, `UnnamedLives` dans `apps/go-api` hors
  tests : aucun autre journal en erreur.

Réserve (déduit) : `PontEtabli` compte `SlotXUID` et `sansPont` compte `IndexParSlot` ; je les tiens pour vides
ensemble sur ces 5 films. Pièce qui le vérifierait : le journal d'une synchronisation d'un de ces films. Dans les deux
lectures, le niveau reste l'avertissement.

## 0.1 b : portages du sync et nommage par l'entrée de l'entité

Conclusion : INFIRMÉ. `PortagesAuSync` est bien dans le décodeur et passe par l'assembleur de la cuisson, mais il ne
lui donne pas les entrées du tableau des scores : le nommage par l'entrée de l'entité ne s'applique donc jamais au
sync. L'entrée du backlog reste vraie ; le correctif est à faire dans le décodeur, pas dans LevelUp.

Preuves (toutes vérifiées dans le module v1.7.1) :

- Le nommage par l'entrée vient de `flagEntryNamesOf(opt, …)` (`replay/flag_openings.go:96-102`), appelé à
  `replay/build_objectives_live.go:215`. Il rend `nil` quand `entryResolverOf(opt)` rend `nil`.
- `entryResolverOf` (`replay/score_timeline_entries.go:19-25`) exige `opt.StatborgEntryStats.Scanned`,
  `opt.Presences.ListingStats.Scanned` et des `opt.StatborgEntries` qui prouvent la disposition ; il lit aussi
  `opt.FilmClockOriginUS`.
- `optionsDuRegistre` du sync (`replay/porteurs_au_sync.go:168-179`) pose la table des sièges, les équipes, les
  occupants par entité et les plages de listage, mais ni `StatborgEntries`, ni `StatborgEntryStats`, ni
  `FilmClockOriginUS`. `lireLesPorteurs` (lignes 182-224) ne les pose pas non plus.
- Les seules affectations de `StatborgEntries` hors tests sont `replay/film_inputs.go:353` et
  `replay/film_scan_pont.go:184`, deux chemins de la cuisson.
- La lecture est pourtant faite : `lireSiegesEtOccupants` rend `entrees` et `statsEntrees`
  (`replay/film_scan_pont.go:104-117`), que le sync n'emploie pas.

Effet (déduit) : sur les films où le pont laisse une prise sans joueur (13 films, 80 prises selon l'item F1.2 du plan
du 29 novembre), le document publié nomme le porteur et le sync ne le nomme pas. Le portage manque alors dans les
intervalles du sync, et le placement des vies n'écarte pas ces instants. L'écart n'est pas mesuré.

Ce qu'il faut faire : dans le décodeur, passer `so.entrees`, `so.statsEntrees` et l'origine d'horloge du film aux
options du document interne, avec un test qui compare `namedByEntry` entre les deux chemins. Côté LevelUp : rien, hors
la montée du `require`. Pièce manquante pour dire si c'est déjà fait en amont : la branche `feat/v1.8.0` du dépôt du
décodeur, absente du poste de lecture.

## 0.1 c : constats 3D C-6 et C-7

C-6, conclusion : confirmé, traité par deux commits. Vérifié :

- `6b976db72a` (2026-11-30) ajoute la commande `levelup replay3d move` (déplacement, reprise, adoption) : le « rien
  ne le déplace » est levé. Ce commit ne touche pas `replay3dText.ts`.
- Le message vient de `46dc29cfad` (2026-12-02) : texte `filesFolderMoveNote` (`apps/web/src/features/settings/
  replay3dText.ts:97-98` en français, `:155-156` en anglais), affiché à `Replay3DSection.tsx:254`, avec un test.
- Les deux commits sont des ancêtres de la tête de la branche (`git merge-base --is-ancestor`).

Nuance : le message est une aide permanente sous le champ, pas un avertissement au moment du changement. Le constat
demandait « le signaler » : c'est fait.

C-7, conclusion : confirmé. Vérifié : `3cab87e3f4` (2026-12-02), ancêtre de la tête. Dans
`apps/web/src/features/settings/Replay3DDeactivate.tsx:31-45`, un refus de suppression affiche le message du serveur
(`role="alert"`, lignes 52-56), laisse la question ouverte et ne désactive plus le rejeu 3D. Test ajouté dans
`Replay3DSection.test.tsx`.

## 0.1 d : `replay-equiv` et `replay-corpus-gate`

Conclusion : INFIRMÉ pour la partie `GOWORK`, et la partie `film_archive_dir` reste entière. Aucune des deux moitiés
de l'entrée n'est traitée ; la relecture rapide a pris pour un correctif un commit qui fait l'inverse.

`film_archive_dir`, reste à faire (vérifié) :

- Les deux outils appellent bien `FilmArchiveDir()` du résolveur (`cmd/replay-equiv/child.go:87,108` ;
  `cmd/replay-corpus-gate/basecache.go:350`, `staging.go:167-168`).
- Mais le résolveur est bâti par `title.NewPathResolver(racine)`, qui rend les racines par défaut tant que
  `InstallProcessRoots` n'a pas été appelé (`internal/domain/title/roots.go:203-208`). Seul `internal/config`
  l'appelle (`config.go:221`, `config_roots.go:162`), et c'est lui qui lit le réglage
  (`config_roots.go:59`, `filmArchiveFromSettings`). Aucun des deux outils n'importe `internal/config`.
- Donc `FilmArchiveDir()` y rend toujours `<racine>/data/cache`. À faire : résoudre les racines par
  `config.ResolveRoots()` (ou l'équivalent) au démarrage des deux outils, pour la racine du parc.

`GOWORK` (vérifié) :

- `replay-equiv` : rien à faire passer. L'outil ne compile rien ; ses enfants sont le même binaire
  (`internal/filmrun/runner.go:199`). Le décodeur jugé est celui de la compilation de l'appelant, et le dossier des
  références suit l'espace de travail actif (`cmd/replay-equiv/main.go:205-221`, `internal/briques`). Poser `GOWORK`
  avant `go run` reste nécessaire et documenté (`docs/COMMANDS.md`, section du re-figeage).
- `replay-corpus-gate` : le binaire de la tête est compilé par `compilerReplayBuild` (`main.go:302`), la même
  fonction que la base, qui RETIRE `GOWORK` de l'environnement (`base.go:153`, `environnementSansGOWORK`
  lignes 162-175). Un `GOWORK` posé à la main est donc ignoré pour la cuisson de la tête. À l'inverse, l'export des
  faits (`facts.go:179-185`, `go run ./cmd/levelup`) hérite de l'environnement, donc de `GOWORK`.
- Le commit `93213586f5` (2026-11-29) retire aussi `GOWORK` pour l'outil du registre des replis à la base : c'est un
  correctif de la compilation de la base, pas un passage de `GOWORK`.

Reste à faire, précisément : (1) lire `film_archive_dir` dans les deux outils ; (2) dans le gate du corpus, compiler
le binaire de la tête avec le `GOWORK` hérité (la base reste sans), ou écrire que le gate ne juge qu'un décodeur exigé
par `go.mod` (tag ou pseudo-version, ADR 0043) et retirer la demande ; (3) dans les deux cas, aligner l'export des
faits et la cuisson de la tête sur le même décodeur, ce qui n'est pas garanti aujourd'hui quand `GOWORK` est posé.

## 0.1 e : tirs, touches et dégâts

Conclusion : confirmé. L'item F7.1 et son annexe ferment les deux demandes de l'entrée ; l'entrée peut être retirée.

Preuves (vérifiées) :

- L'entrée demandait, dans sa mise à jour du 2026-11-30 : recompter la part de joueurs à lecture suffisante sur le
  parc v1.7.1, et écrire dans une annexe les causes des écarts de tirs (`.ai/BACKLOG.md:439`).
- `.ai/PLAN_BACKLOG_2026-11-29.md:406-412` : F7.1 coché, clos le 2026-11-30 (ligne 765 du journal).
- `.ai/annexes_backlog_1129/f7_tirs_v171.md` : recompte en section 1 (57,53 %, 8 094 joueurs sur 14 068, contre
  57,63 %) ; causes en section 2 (classement exclusif en 2.1, lecture arrêtée en 2.2, couverture en 2.4, doublons
  en 2.5, modes en 2.6, sommes par build et par mode en 2.8) ; tableau « vérifié / déduit » en section 4.

Ce qui part à la section « Chantier précision » (les points que l'annexe laisse en déduction ou sans règle) :

1. Vérité par arme absente : confronter, sur un ou deux films Super Fiesta et un film de Grande bataille, les tirs
   par arme de l'API aux tirs écrits par arme du film (annexe, 3.6).
2. Sens de `shots_fired` dans l'API (un tir par projectile ou par détente) : à vérifier sur un joueur au Needler
   seul (annexe, 3.7).
3. Sous-comptage d'un tiers des joueurs « suffisants » en Super Fiesta : cause déduite, tirs non numérotés
   (annexe, 2.7).
4. Lecture arrêtée des builds 1.8 à 1.10 : 52 films, 7,4 % des joueurs, jamais suffisants ; ne bouge par aucune
   règle de tir (annexe, 2.2).
5. Présentation de la mesure : part par mode plutôt que globale, et sensibilité des deux seuils (annexe, 3.1 à 3.3).

À corriger dans la même passe : la puce « Bilan des tirs par joueur après la régénération (2026-11-24) » de la section
« précision » (`.ai/BACKLOG.md:913`) demande encore de comparer `shotStats.coverage` aux messages non lus sur les dix
pires films. L'annexe y répond en 2.8 (signe confirmé, mécanisme corrigé : numérotation et manque d'événements écrits,
pas une couverture de messages). Cette puce est périmée.

## 0.5 : titre d'un défi resté en français

Conclusion : le titre d'un défi est le champ `Challenge.Label`, un texte rangé en UNE langue à la création. Il est
soit recopié d'un modèle du catalogue, soit saisi par le joueur. La traduction à la lecture existe déjà pour les
copies de modèle ; ce qui reste en français tombe dans trois cas, dont un seul se traduit.

D'où vient le titre (vérifié) :

| Chemin de création | Texte rangé | Origine enregistrée |
|---|---|---|
| Formulaires « hybride » et « auto » du web (`CreateChallengeForm.tsx:249-264`, `:340-353`) | libellé du modèle dans la langue de la requête | `template_id` |
| Mode pilote (`prestige/service_pilot_pool.go:132`), adoption d'un arc prédéfini (`service_arcs_squads.go:241`), proposition du coach (`coach_advisor/service_generate.go:469-485`) | `Template.StoredLabel()` : langue par défaut, le français | `template_id` |
| Formulaire libre du web (`CreateChallengeForm.tsx:110-137`) | texte saisi par le joueur, ou vide | aucune |

Le catalogue porte un libellé par langue : `config/titles/{titre}/challenges/templates.toml`, clé
`label = { en = "…", fr = "…" }`. Le défi est rangé dans la base du joueur avec sa colonne `template_id`
(`platform/duckdb/prestige/prestige_player_repo.go:37`).

Ce qui existe déjà (vérifié) : `prestige/service_localize.go:27-48` remplace à la lecture le libellé rangé par celui
du modèle dans la langue de la requête, quand le libellé rangé est une copie exacte du modèle dans l'une de ses
langues (`prestige/localize.go:59-90`, `isStoredCopy`, `ServedLabel`). Toutes les lectures de défi y passent
(`service.go:438, 582, 632, 665`). Côté web, les clés de requête portent la langue (`lib/query/keys.ts:633, 640`).
Un libellé vide s'affiche par le nom traduit de l'indicateur (`HistorySection.tsx:83`).

Les cas où le titre reste en français :

1. Titre saisi par le joueur (formulaire libre, ou libellé modifié) : laissé tel quel, conforme à la décision D-13.
   Rien à faire.
2. Défi dont le modèle a quitté le catalogue, ou dont le texte a été reformulé depuis : la copie ne correspond plus à
   aucune langue, elle est servie telle quelle (`service_localize.go:87-95`, journal en Debug). Vérifié : les 28
   libellés français sont identiques avant et après le passage au format par langue (commit de la v8.1.0). Reste
   possible pour un défi créé avant une reformulation plus ancienne.
3. Titre d'un ARC proposé par le coach : composé par le serveur dans la langue par défaut
   (`coach_advisor/service_generate.go:425-427`), rangé dans l'arc, et jamais traduit à la lecture, car
   `localizeArcs` ne traite que les arcs prédéfinis (`service_localize.go:64-66`, condition `IsPreset`). L'onglet
   « Achievements » liste ces arcs dans son historique (`features/ascension/HistorySection.tsx:128`). C'est le seul
   cas « composé par le serveur » qui ne se traduit pas aujourd'hui.

Ce qu'il faudrait changer pour traduire à la lecture :

- Cas 3 : les textes par langue existent déjà dans la proposition (`ReasonParams`, clés par langue posées à
  `service_generate.go:254`). Il manque le lien arc -> proposition à la lecture. Deux voies : relire la proposition
  acceptée par sa référence (`resolved_ref` = identifiant de l'arc) et servir son titre dans la langue de la requête
  quand le titre rangé en est une copie exacte ; ou ranger à l'acceptation les titres par langue. La première ne
  change ni schéma ni lignes.
- Cas 2 : un défi à `template_id` vide dont le libellé égale exactement un libellé du catalogue peut être rattaché
  par recherche du texte. À ne faire que si des lignes existent.

Les lignes déjà enregistrées peuvent-elles être traduites ? Oui pour les copies de modèle (déjà fait, sans
migration) ; oui pour les arcs du coach tant que la proposition acceptée est encore en base (déduit : je n'ai pas lu
de purge des propositions acceptées) ; non pour un texte saisi.

Pièce manquante pour dire lequel des trois cas le joueur a vu le 2026-12-03 : la ligne du défi ou de l'arc concerné
dans la base du joueur (libellé, `template_id`, source, date de création). Je ne l'ai pas lue : la base peut être
tenue en écriture par le serveur.

## 0.6 : premier lancement

### (1) `StepInitialSync` est-il atteint ?

Conclusion : jamais atteint comme étape. Il ne peut être monté que le temps d'un rendu, juste avant une redirection,
pour un visiteur qui ouvre `/setup` à la main sur une instance qui a un profil et aucun match.

Preuve (vérifiée) :

- `SetupPage.tsx:94-96` ne monte l'écran que si l'étape vaut `initial_sync` et qu'un joueur courant existe.
- `resolveSetupStep` (`setupRouting.ts:118-140`) ne rend `initial_sync` que si : pas d'écran « Personnalisation » en
  attente, pas de profil manquant pour le compte (`needsOwn` faux), et `setup_state === 'profile_ready_no_sync'`.
- Le serveur ne rend `profile_ready_no_sync` que si la liste des profils n'est pas vide
  (`service/bootstrap_setup_state.go:20-43`), et calcule `setup_required` sur la même liste :
  `!DemoMode && len(players) == 0` (`service/bootstrap_service.go:195, 202`). Donc `profile_ready_no_sync`
  implique `setup_required = false`.
- Dans ce cas `shouldLeaveSetup` (`setupRouting.ts:148-156`) rend vrai (`!setupRequired`), et l'effet de
  `SetupPage.tsx:62-66` renvoie à l'accueil.
- Le parcours réel passe par `player`, `history_depth` puis `personalisation` ; la synchronisation est lancée par la
  création du profil, pas par cet écran.

Les tests ne contredisent pas : `setupRouting.test.ts:98-111, 173-180` ne couvrent aucun cas où `initial_sync`
resterait affiché ; `StepInitialSync.test.tsx` et `StepInitialSync.historyLimit.test.tsx` montent le composant
directement, hors de `SetupPage`.

Réserve (déduit) : pendant ce rendu unique, l'écran ne lance rien tout seul (son seul effet réagit à un travail
réussi, `StepInitialSync.tsx:138-150`). Pièce qui le vérifierait : un test de `SetupPage` dans cet état.

Suite : supprimer `StepInitialSync.tsx`, ses deux fichiers de test, la branche `initial_sync` de `SetupPage` et de
`resolveSetupStep`, ou rebrancher. Avant de supprimer, relever ce que l'écran porte seul (choix de profondeur par
titre, import depuis le site, enchaînement de plusieurs titres) et vérifier que le parcours actuel le couvre.

### (2) Décision D-4 et sélecteur de langue sur la page de connexion

Conclusion : D-4 n'écarte pas le sélecteur, elle le sort du périmètre de ce plan-là et renvoie au backlog. La
question reste ouverte.

Texte (`.ai/V8.3/PLAN_PREMIER_LANCEMENT_2026-12-01.md:79-80`, vérifié) :

> D-4. La page de connexion du site (avant tout compte) n'a pas de sélecteur dans ce plan : rien ne peut
> y être rangé sur un compte. Le lien `/en/…` reste le moyen d'y changer de langue. Ligne au backlog.

Lecture : « dans ce plan » borne la décision ; « Ligne au backlog » la reporte. La seule contrainte posée est
technique : avant la connexion, aucun compte où ranger le choix. Un sélecteur sur `LoginPage.tsx` reste donc possible
s'il change la langue à l'écran et par l'adresse (`/en/…`) sans rien ranger, comme le mode `'none'` de
`localeStorage` (`setupRouting.ts:66-74`). Vérifié : `features/auth/LoginPage.tsx` ne monte aucun sélecteur
aujourd'hui (seule lecture de la langue : lignes 34-35).
