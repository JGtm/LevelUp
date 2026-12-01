# Plan — premier lancement : réglages regroupés (2026-12-01)

Branche : `feat/premier-lancement`, tirée de `release/v8.3.0` (6585d93fbf), worktree
`Downloads/Scripts/LevelUp-wt-premier-lancement`. Intégration : fusion locale dans `release/v8.3.0`.
`main` reste un geste de l'utilisateur.
Contrat d'exécution : skills `plan-execution` et `levelup-plan`.
Statut : étapes 0, 1 et 2 closes, étape 3 jusqu'à 3.5 le 2026-12-01 ; revue Fable : 0 P0, 1 P1 (D-16), 3 P2 et 1 écart de seuil corrigés, plus C6 (message d'échec de la langue) et C7 (avertissement de lint) ; étapes 0 et 1 closes le 2026-12-01 (piste A : 5c8669e5d5, b0f22fb159) ; plan v3, accordé par l'utilisateur le 2026-12-01 (D-12, D-13 validés ; écran de profondeur
d'historique ajouté, D-15). Aucun code modifié.

## Objectif

L'assistant de premier lancement regroupe par thème les réglages qu'un nouveau joueur doit voir, comme
dans la maquette validée le 2026-12-01 (https://claude.ai/artifact/MLQdDJwvsvRmep8yu2k83S, version 2),
adaptée au parcours réel (D-12).

Critère de succès observable :
- bureau, premier lancement : langue choisie dès l'écran de connexion ; titres, nombre de matchs et
  archive des films sur l'écran du profil ; puis écran « Personnalisation » pendant que la
  synchronisation tourne ; l'application s'ouvre avec ces choix ;
- site en ligne, compte invité neuf : écran du profil, puis « Personnalisation » avec la question du
  partage du jeton ; l'application s'ouvre avec ces choix, la langue suit le compte à la connexion suivante.

## Faits relevés (vérifiés dans le worktree)

- F-1. Assistant `features/setup/SetupPage.tsx` (route `/setup`). Étapes `device_code` → `player` →
  `initial_sync` → `done` (`setupRouting.ts`).
- F-2. L'archive des films est affichée à l'étape `device_code` (`SetupPage.tsx:86`). ADR 0045 D-12 :
  choix dans l'assistant, avant le premier film.
- F-3. **L'écran `initial_sync` n'est jamais affiché (déduit, logique relue).** `StepPlayer` crée le
  profil puis invalide le bootstrap (`StepPlayer.tsx:73`) ; le bootstrap renvoie alors
  `setup_required = false` dès qu'un profil existe (`bootstrap_service.go:165`) ; `shouldLeaveSetup`
  rend vrai dès que `!setupRequired` (`setupRouting.ts:104-106`) et `SetupPage` renvoie à l'accueil
  (`SetupPage.tsx:57-61`). Le choix de profondeur d'historique de cet écran n'est donc pas vu non plus.
  Vérification prévue en 0.1 par un test qui rejoue la séquence.
- F-4. Le « choix de synchro » vu aujourd'hui est l'écran du profil : titres et nombre de matchs par
  titre (`StepPlayer.tsx:50-68`, `initial_max_matches`).
- F-5. Palette et couleurs d'équipe : préférences locales au navigateur (`settingsDraftStore.ts`,
  `localUiPrefs`), contrôles locaux de `AccessibilityTab.tsx` (`PaletteOption`, `ColorSwatch`,
  `OutlineColorPicker`). Le thème a un setter (`setTheme`, `settingsDraftStore.ts:126`) mais aucun
  contrôle dans l'onglet Accessibilité : son contrôle est neuf.
- F-6. Partage du jeton : `components/shell/PoolSharingBanner.tsx` tant que `poolSharing ===
  'undecided'` et `can_pool_tokens` (vrai hors bureau et hors démo, `deployment.go:319`). Textes dans
  `features/settings/poolSharingText.ts`, identiques entre bandeau, carte et politique de confidentialité.
  `<Toaster>` n'est monté que dans `AppShell` (`AppShell.tsx:71`).
- F-7. Langue : `useUpdateSettings` (`features/settings/queries.ts:44-97`) fait déjà `PATCH /settings
  {lang}`, `setLocale`, l'invalidation des caches localisés et le cas démo. Le bootstrap sert le réglage
  d'instance (`bootstrap_service.go:236`) et le réécrit dans le store à chaque chargement
  (`appShellStore.ts:145-154`). `PATCH /settings` est sous `RequireAuth + RequireAdmin`
  (`server_apiv1.go:645-651`). La langue d'un compte existe (`domain.User.Locale`, vide tant que jamais
  choisie, écrite par `POST /session/context {locale}`) mais aucun code web ne l'écrit et le bootstrap ne
  la lit pas. La langue de session vaut `fr` par défaut (`platform/session/store.go:150-153`) : elle ne
  distingue pas « choisi » de « non choisi ».
- F-8. Ratchet ADR 0044 : `bootstrap_service.go` est figé à `{demoMode: 8, authMode: 2}`
  (`archlint/deployment_single_resolver_test.go:76`). `Build` fait 140 lignes, le fichier 434.
- F-9. L'import `setup=>settings` est autorisé (`tools/lint-cross-feature-imports.mjs`).

## Décisions

- D-1. Écrans :
  - connexion (`device_code`) : sélecteur de langue ; l'archive des films en part ;
  - profil (`player`) : titres et nombre de matchs (inchangés), puis l'archive des films ;
  - profondeur de l'historique (nouveau, D-15) ;
  - « Personnalisation » (nouveau, D-12) : progression de la synchronisation en haut, bloc « Affichage »,
    bloc partage du jeton (site seulement), bouton « Ouvrir l'application ».
- D-2. Sélecteur de langue dans l'en-tête de la carte de l'assistant, à toutes les étapes, y compris
  pendant le chargement et à `done`. Boutons à bascule avec les codes de `KNOWN_LOCALES` en
  majuscules, jamais une liste écrite à la main ; nom accessible par clé de manifeste.
- D-3. Où la langue est rangée (prédicat pur `localeStorage(audience)` → `'instance_setting' |
  'account' | 'none'`) :
  - instance sans comptes (bureau, dev) : `useUpdateSettings().mutate({ lang })`, tel quel ;
  - instance avec comptes, administrateur compris : mutation neuve `POST /session/context {locale}`,
    puis `setLocale` et invalidation des requêtes au succès (même invalidation que `useUpdateSettings`) ;
    la langue de l'instance n'est jamais changée depuis l'assistant ;
  - démo : `'none'`, langue changée à l'écran seulement, comme aujourd'hui.
  - Côté serveur : le bootstrap sert la langue du **compte** (`User.Locale` via `userLookup`) quand les
    comptes sont actifs et qu'elle est connue (`i18n.Lookup`), sinon le réglage d'instance ; la démo
    garde sa langue forcée. Fonction pure dans un fichier neuf `service/bootstrap_locale.go`, branchée sur
    `cfg.Capabilities.UseAccounts`, sans nouvelle lecture de `.DemoMode` ni `.AuthMode`.
- D-4. La page de connexion du site (avant tout compte) n'a pas de sélecteur dans ce plan : rien ne peut
  y être rangé sur un compte. Le lien `/en/…` reste le moyen d'y changer de langue. Ligne au backlog.
- D-5. Qui voit l'archive des films : `canSetInstanceSettings = can_edit_settings &&
  (!can_use_accounts || isAdmin)`, prédicat pur testé ; `SetupAudience` gagne `canEditSettings`. Cela
  corrige aussi un défaut actuel : un non-administrateur d'une instance à comptes voit aujourd'hui le
  panneau à `device_code` alors que `GET /settings` lui est refusé.
- D-6. Bloc « Affichage » : thème (Sombre, Clair, contrôle neuf), palette (les 4 de l'onglet
  Accessibilité), couleur alliés, couleur ennemis, aperçu. Préférences locales au navigateur, rien de neuf
  côté serveur. `PaletteOption`, `ColorSwatch`, `OutlineColorPicker` sont extraits vers
  `features/settings/appearance/` et importés par les deux écrans.
- D-7. Aperçu : mini-carte SVG comme la maquette (deux salles reliées par un couloir, quatre marqueurs
  par équipe cernés de la couleur d'équipe), puis pastilles Victoire et Défaite et quatre pastilles
  d'escouade. Jetons seulement (`--ac-team-ally`, `--ac-team-enemy`, `--ac-outcome-*`,
  `--ac-squad-player-*`, fonds sémantiques) ; aucun hex dans `features/`.
- D-8. Partage du jeton : composant `features/settings/PoolSharingChoice.tsx` (titre, corps, lien
  « En savoir plus » vers `/privacy`, deux boutons de même poids, aucun présélectionné, état en ligne
  `stateGranted` / `stateDeclined` / `stateUndecided`, pas de toast). Le bandeau l'utilise aussi (deux
  usages, une seule copie du code) ; textes inchangés. Affiché dans « Personnalisation » si
  `can_pool_tokens` et `poolSharing !== 'unavailable'`.
- D-9. Les bulles d'aide ne sont pas dans l'assistant (non retenues le 2026-12-01).
- D-10. Pendant « Personnalisation », aucune invalidation du bootstrap ne fait quitter l'assistant :
  la sortie se fait au clic sur « Ouvrir l'application » (D-12). Testé dans `SetupPage.test.tsx`.
- D-11. Textes neufs (`common.setup.*` de `common.toml`) :

  | Clé | fr | en |
  |---|---|---|
  | `personalisation_title` | Personnalisation | Personalisation |
  | `personalisation_intro` | Choix appliqués tout de suite. Tout se change plus tard dans Réglages. | Applied right away. Everything can be changed later in Settings. |
  | `display_title` | Affichage | Display |
  | `theme_dark` | Sombre | Dark |
  | `theme_light` | Clair | Light |
  | `sync_running` | Synchronisation en cours | Sync in progress |
  | `preview_map_label` | Aperçu des couleurs d'équipe sur une carte | Team colours preview on a map |

  Écran de profondeur : titre et aide de `historyLimitText` (`setupTitle`, `setupHint`) ; boutons
  « Retour » et « Continuer » par des clés neuves (aucune clé commune n'existe, 0.4) :
  `common.setup.back` (Retour / Back) et `common.setup.continue` (Continuer / Continue).
  Réutilisés : « Langue » (`langLabel` des textes de réglages), « Thème » (`common.shell.nav_theme`), « Aperçu », palettes, couleurs alliés et ennemis,
  victoire et défaite (textes de l'onglet Accessibilité). Ces textes vouvoient, ceux du jeton tutoient :
  le mélange de registres existe déjà dans Réglages et n'est pas traité ici (Découverte).
- D-15. Écran « Profondeur de l'historique » entre le profil et « Personnalisation » (demande de
  l'utilisateur, 2026-12-01). Il réutilise `HistoryLimitField` et `historyLimit.logic` de
  `features/_shared/historyLimit/` (tout l'historique par défaut, depuis une date, ou les N derniers
  matchs), un bloc par titre choisi. Le profil n'est créé qu'à la validation de cet écran : « Continuer »
  de l'écran du profil passe à l'écran de profondeur sans rien envoyer, et « Continuer » de l'écran de
  profondeur crée les profils puis range la limite de chaque titre, avant toute synchronisation.
  Retenu par l'étape 0 (0.5) : troisième branche, la limite part dans la requête de création.
  Branches examinées :
  - si la création de profil accepte déjà une limite, elle part dans la même requête ;
  - sinon, si 0.5 montre qu'aucune synchronisation ne peut démarrer entre la création et le
    `PATCH …/history-limit`, la limite part juste après chaque création ;
  - sinon, la piste A ajoute un champ facultatif `history_limit` à la création de profil (contrat d'API
    régénéré), et la limite part dans la même requête.
  « Retour » ramène à l'écran du profil avec ses saisies. Le nombre de matchs de l'écran du profil reste
  tel quel (premier lot synchronisé), distinct de la profondeur (borne du rattrapage).
- D-12. **(validé)** Écran « Personnalisation » après la création du profil : `StepPlayer` pose dans
  `setupFlowStore` un drapeau `personalisationPending` ; tant qu'il est vrai, `shouldLeaveSetup` rend
  faux et l'étape est `personalisation`. Le drapeau tombe au clic sur « Ouvrir l'application ». Vaut
  pour le bureau comme pour un invité du site.
- D-13. **(validé, précisé après l'étape 0)** « Ouvrir l'application » est actif tout de suite : la
  synchronisation continue après l'ouverture. `activeSyncJobId` n'étant jamais servi par le serveur
  (0.2), l'état vient de `usePlayerSyncStatus` (`GET /players/{slug}/sync/status`, mêmes primitives que
  `features/home/HomeFirstSync.tsx`) :
  - un travail suivi existe (`status.job`) : barre de progression et compteur de matchs ;
  - `status.syncing` sans travail suivi (bureau : cycle lancé à la création) : « Synchronisation en
    cours » sans pourcentage ;
  - rien ne tourne (invité du site en mode Xbox) et le joueur peut écrire sur son profil : l'écran lance
    une fois la synchronisation par `useStartDeltaSync`, comme le bouton de l'accueil, puis suit le
    travail ; validé par l'utilisateur le 2026-12-01 ; c'est l'objectif de l'utilisateur (« des matchs synchronisés pendant les choix ») ;
  - lancement refusé (reconnexion requise, délai d'attente) : la phrase d'état correspondante de
    l'accueil, sans bloquer l'écran.
- D-14. `StepInitialSync` et son choix de profondeur d'historique ne sont pas modifiés : leur
  accessibilité est une Découverte, hors de ce plan.

- D-16. (utilisateur, 2026-12-01, après la revue finale) Sur une instance à comptes, le choix « Langue »
  de la page Réglages range la langue du joueur sur son compte, comme l'assistant, administrateur compris ;
  la langue par défaut de l'instance ne se règle plus à l'écran (configuration du serveur). Sans comptes et
  en démo : inchangé.

Ce qui revient à l'utilisateur seul : la fusion vers `main` et le tag de la 8.3.0.

## Pistes, modèles, coût

| Étape | Contenu | Modèle | Effort |
|---|---|---|---|
| 0 | Preuves du parcours réel | Fable | rapide |
| 1 (piste A) | Go : langue du compte servie par le bootstrap | Sonnet | rapide |
| 2 (piste B) | Web : assistant regroupé | Sonnet | moyen |
| 3 | Intégration et gates (pilote), revue finale | pilote + Fable | moyen |

Quatre agents au total (Fable ×2, Sonnet ×2). Pistes A et B en parallèle après l'étape 0, chacune dans
son worktree : `LevelUp-wt-premier-lancement-go` (`feat/premier-lancement-go`) et
`LevelUp-wt-premier-lancement-web` (`feat/premier-lancement-web`), tirés de `feat/premier-lancement`.
Chemin critique : piste B. Dépendances web par `npm ci`, jamais une jonction. Cache Go dédié :
`GOCACHE=%LOCALAPPDATA%\go-build-premierlancement`. Les agents ne poussent rien.

## Étape 0 — preuves (Fable)

- [x] 0.1 Prouver F-3 en lecture (chaîne `StepPlayer` → bootstrap → `shouldLeaveSetup` → navigation,
  et cas existants de `setupRouting.test.ts`), sans écrire de code. Le test qui rejoue la séquence est
  écrit en premier par la piste B (2.11) : rouge avant D-12, vert après.
  Résultat : confirmé (`StepPlayer.tsx:63-73`, `bootstrap_service.go:165`, `setupRouting.ts:104-105`,
  `setupRouting.test.ts:101-104`).
- [x] 0.2 Dire d'où vient `activeSyncJobId` au premier lancement du bureau (auto-synchronisation) et pour
  un invité du site, avec fichier:ligne. S'il n'existe dans aucun des deux cas, D-13 garde la phrase
  seule et le plan le note.
  Résultat : jamais servi (aucun écrivain Go ; remis à `null` à chaque bootstrap,
  `appShellStore.ts:165`). Bureau : cycle automatique lancé par la création (`onboard.go:98-100` →
  `scheduler/pool_rescan.go:43-48`), sans travail suivi. Invité du site en mode Xbox : rien ne part à la
  création (prochain cycle périodique, 6 h). D-13 précisé en conséquence.
- [x] 0.3 Confirmer la chaîne de la langue du compte : `POST /session/context` → `userstore.SetLocale`
  → `User.Locale` → session à la connexion (`user_auth.go:172`, `xbox_auth_service.go:175`).
  Résultat : chaîne confirmée (`session_context.go:140-172`, `userstore/store.go:352-371`). Ratchet
  exact dans les deux sens : `bootstrap_service.go` reste à 8 lectures de `.DemoMode` et 2 de `.AuthMode` ;
  la lecture de la ligne 237 est remplacée par une seule, passée à la fonction pure.
- [x] 0.4 Confirmer qu'aucune clé de D-11 n'existe déjà (`grep` de `common.toml`).
  Résultat : toutes libres ; aucune clé commune « Retour » / « Continuer » ; « Langue » réutilisée depuis
  `langLabel` (`features/settings/i18n/fr.ts:53`).
- [x] 0.5 Pour D-15 : la création de profil (`POST /setup/players` et son service) accepte-t-elle une
  limite d'historique ? Sinon, qu'est-ce qui déclenche la première synchronisation après la création
  (bureau : auto-synchronisation ; site : planificateur), et peut-elle démarrer avant un `PATCH
  …/history-limit` envoyé juste après ? Le point tranche la branche de D-15, écrite ici.

Gate : chaque point coché avec fichier:ligne. Une contradiction qui change une décision arrête le plan.

## Étape 1 — piste A, Go (Sonnet)

- [x] 1.1 `internal/service/bootstrap_locale.go` : fonction pure `resolveBootstrapLocale(useAccounts,
  demo, accountLocale, instanceLang)` ; `Build` l'appelle avec la valeur démo déjà lue (aucune lecture de
  `.DemoMode` ou `.AuthMode` en plus) et `User.Locale` lu par `userLookup` comme `currentUserHasPassword`.
- [x] 1.2 Tests : compte sans langue → instance ; compte `en`, instance `fr` → `en` ; compte avec langue
  inconnue → instance ; session anonyme → instance ; sans comptes, compte `en` → instance ; démo
  (avec et sans comptes) → langue de démo.
- [x] 1.3 (retenu par 0.5 : troisième branche de D-15, le bureau lance la synchronisation pendant la
  création, la limite est lue au début du cycle, `auto_sync_v2.go:54`) : champ facultatif `history_limit` dans
  la requête de création de profil, validé comme `PATCH …/history-limit` (même fonction), rangé dans la
  même écriture que le profil ; tests handler et service ; `make generate-types`.

Gate :
```
cd apps/go-api
go test ./internal/service/... ./internal/archlint/...
go vet ./internal/service/...
git diff --stat -- api/openapi.yaml   # vide, sauf si 1.3 est fait (alors seul le champ history_limit)
```

## Étape 2 — piste B, web (Sonnet, items dans l'ordre)

Témoins capturés avant tout changement : sorties de `npx vitest run src/features/setup
src/features/settings/AccessibilityTab.test.tsx src/components/shell --maxWorkers=2`.

- [x] 2.1 Extraire `PaletteOption`, `ColorSwatch`, `OutlineColorPicker` vers
  `features/settings/appearance/`. Témoin : `AccessibilityTab.test.tsx` vert sans modification.
- [x] 2.2 `setupRouting.ts` : `canEditSettings` dans `SetupAudience` (et à l'appel de `__root.tsx`),
  `__root.tsx` affiche l'assistant sans le shell tant que `personalisationPending` (lignes 287-310),
  `canSetInstanceSettings` (D-5), `localeStorage` (D-3), étape `personalisation` et règle de sortie
  (D-10, D-12) ; tests dans `setupRouting.test.ts`.
- [x] 2.3 `stores/setupFlowStore.ts` : brouillon du profil (gamertag, titres, nombres) et étape locale
  `history_depth` ; drapeau `personalisationPending` (posé après création, retiré par « Ouvrir
  l'application ») ; tout inclus dans `reset`.
- [x] 2.4 `features/setup/queries.ts` : mutation `useSetAccountLocale` (`POST /session/context
  {locale}`, puis `setLocale` et invalidation au succès ; échec journalisé, l'assistant n'est pas bloqué).
- [x] 2.5 `features/setup/SetupLanguageSwitch.tsx` dans l'en-tête de `SetupPage` (D-2, D-3). Tests :
  bonne voie selon l'audience (réglage d'instance, compte, aucune).
- [x] 2.6 Archive des films : retirée de `device_code`, ajoutée à `StepPlayer` sous le choix des titres,
  gardée par `canSetInstanceSettings`. Tests : visible pour l'installateur, absente pour un invité.
- [x] 2.6b `features/setup/StepHistoryDepth.tsx` (D-15) : un `HistoryLimitField` par titre choisi,
  validation par `limitFromDraft` avant tout envoi, « Retour » et « Continuer » ; `StepPlayer` ne crée
  plus le profil lui-même et confie gamertag, titres et nombres au `setupFlowStore` ; création puis
  limite envoyée dans la requête de création (champ `history_limit` de 1.3) ; `personalisationPending` posé au succès. Tests :
  saisie refusée sans envoi, limite présente dans la requête de création, retour sans perte, échec de
  création affiché sans quitter l'écran.
- [x] 2.7 `PoolSharingChoice.tsx` (D-8) et `PoolSharingBanner` qui l'utilise. Tests : aucun bouton
  présélectionné si `undecided`, mutation existante appelée, état en ligne affiché, bandeau inchangé à
  l'écran (son test existant vert).
- [x] 2.8 `features/setup/TeamColorPreview.tsx` (D-7).
- [x] 2.9 `features/setup/StepPersonalisation.tsx` : progression (D-13), « Affichage » (D-6), partage
  (D-8), « Ouvrir l'application ». Rendu par `SetupPage` à l'étape `personalisation`.
- [x] 2.10 Textes D-11 dans `common.toml`, puis `node apps/web/scripts/build_i18n_manifests.mjs`
  (fichiers générés versionnés).
- [x] 2.11 Test témoin de 0.1 passé au vert (l'assistant reste sur « Personnalisation » après la
  création du profil) ; test de D-10 (une invalidation du bootstrap ne fait pas quitter l'assistant).

Gate (agent) :
```
cd apps/web
npx vitest run src/features/setup src/features/settings src/components/shell src/lib/i18n --maxWorkers=2
Remove-Item -Recurse -Force node_modules\.tmp ; npm run typecheck
npm run lint
cd ../.. ; node tools/lint-cross-feature-imports.mjs
git status --short   # aucun fichier généré oublié
```
Aucun processus vitest ne survit à l'agent.

## Étape 3 — intégration (pilote) et revue finale (Fable)

- [x] 3.1 Fusionner les branches A et B dans `feat/premier-lancement` après vérification de la tête de
  chaque worktree ; supprimer les branches d'agent intégrées.
- [x] 3.2 Gates du pilote : `npx vitest run --maxWorkers=4` (suite complète, une fois), purge de
  `node_modules\.tmp` puis `npm run typecheck`, `npm run lint`, `node tools/lint-cross-feature-imports.mjs`,
  `cd apps/go-api ; go test ./...`. Lire la sortie entière.
- [x] 3.3 Revue adversariale du diff cumulé (skills `adversarial-review` et `levelup-revue`), Fable, une
  ronde. P0 et P1 corrigés et rejoués comme du code neuf ; P2 au backlog.
- [x] 3.4 (fait sur serveur isolé à dossier de données vide, pas sur une copie : seul l'écran de connexion est atteignable sans vraie connexion Xbox ; langue FR / EN appliquée et rangée ; écrans suivants couverts par les tests et par les lignes `premier-lancement-*` des vérifications) Contrôle à l'écran par le pilote sur un serveur lancé sur une COPIE des données, chemins des
  réglages neutralisés avant le lancement (archive des films, médias), sans code d'appareil ni vrai
  compte : en-tête avec langue, écran du profil avec archive, « Personnalisation » ; captures.
- [x] 3.5 Entrée `.ai/thought_log.md`, ligne de D-4 et des Découvertes dans `.ai/BACKLOG.md`, statut
  de chaque item de ce plan ; commit sur `feat/premier-lancement`.
- [ ] 3.6 Fusion dans `release/v8.3.0`, poussée, lecture de la CI
  (`gh run list --branch release/v8.3.0 --workflow CI --limit 1`).
- [x] 3.7 Lignes dans l'artefact des vérifications (collection `verifs`) : premier lancement réel du
  bureau ; compte invité neuf sur le site.
- [ ] 3.8 Nettoyage : `powershell -File scripts/disk-hygiene.ps1 -Lot premierlancement -Apply`,
  worktrees d'agent retirés (aucune jonction dedans).

## Statuts, ordre, clôture

- Statuts : `[x]` fait, `[~]` couvert ailleurs (référence), `[!]` non traité (justification écrite).
  Aucune case vide à la clôture.
- Ordre : 0, puis 1 et 2 en parallèle, puis 3. Dans une étape, items dans l'ordre.
- Une étape est close quand son gate est passé et ses items statués. Le plan est clos à 3.8.

## Découvertes

Notées ici, jamais corrigées dans ce plan.

- (2026-12-01, étape 0) Deux titres choisis : le cycle lancé à la première création peut ne pas voir le
  second profil, et la seconde création ne relance rien (`auth_completion.go:176`).
- (2026-12-01, étape 0) `activeSyncJobId` du bootstrap n'a aucun écrivain côté serveur.
- (2026-12-01, relecture du plan) L'écran `initial_sync` de l'assistant et son choix de profondeur
  d'historique ne sont jamais affichés (F-3).
- (2026-12-01, relecture du plan) Réglages mélange vouvoiement (Accessibilité) et tutoiement (jeton).

## Reprise de session

Lire ce fichier (statuts), `git log --oneline -10` dans chaque worktree du plan, puis `ListAgents`.
Reprendre au premier item non statué.
