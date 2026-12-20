# Gestes de production, LevelUp 8.3.0

Liste des gestes à faire en production au déploiement de la 8.3.0. Chaque chantier de la 8.3.0 y ajoute sa section ;
une section ne touche pas aux autres. Rien de ce qui est écrit ici n'est exécuté tant que l'utilisateur n'a pas donné
son accord pour le déploiement. Modèles de forme : `.ai/V8.3/annexes_v8_1_2/gestes_prod_8_2_0.md` et `gestes_prod_8_2_1.md`.

**Exécuté le 2026-12-19, publié sous le numéro 8.3.1** : contrôles avant et sauvegarde (D1), bascule des 1 463 rejeux au schéma 157 (D2),
passes dérivées `backfill-usage-summary`, `backfill-pad-tiers --force`, `backfill-vehicle-takes --force`,
`backfill-flag-grabs-net --force`, `tactical-rasters --backfill`, `backfill-weapon-accuracy --force` et
`backfill-role-timeline` (0 échec, 2 h serveur arrêté), contrôles après (D7). Le rattrapage du coup d'envoi et le recalcul des
notes partent seuls au démarrage.

**Exécuté le 2026-12-20, après le déploiement de la 8.3.2** : C1 étapes 1 à 3, en 12 minutes serveur arrêté, 0 échec. Citations : 19 615 matchs pour
7 joueurs suivis, aucune violation V1 à V4. Durées écrêtées : 20 matchs sur 20 corrigés depuis l'API, Mainmise rejouée sur ces 20 (14 mesurés, 6 sans
événements de mode). Scores d'engagement : 6 027 matchs.

**Reste, sur accord de l'utilisateur** : validité des mesures de l'Ascension sur une copie ; retrait de la purge horaire des films (A3) une fois
l'archive constatée stable.

Règles de la 8.2.x, toujours valables (reprises de `gestes_prod_8_2_0.md`) :

- Jamais de copie d'une base locale vers la production. Seuls les rejeux se copient. Les données dérivées se
  réécrivent sur le serveur par les passes `backfill-*`.
- Push sur `main` = déploiement automatique (`CLAUDE.md`) : l'utilisateur est prévenu avant, et le geste est le sien.
- `LU` = `docker compose run --rm --no-deps levelup levelup`, depuis `/opt/levelup`. Une passe qui écrit la base
  partagée exige le serveur arrêté (`docker compose stop levelup`), `--dry-run` compris pour celles qui jouent des
  migrations (ADR 0013).
- Aucune régénération en lot sans accord explicite de l'utilisateur.

## Décodeur de film v1.6.1 (schéma des rejeux 127)

Pièces : plan `.ai/V8.3/PLAN_DECODEUR_V160_2026-11-23.md` (item L.8), procédure et journal de la régénération locale du
2026-11-24 (`.ai/V8.3/annexes_decodeur_v160/l6_regeneration_procedure.md`, `l6_regeneration_reelle_resume.md`), notes de
version (`docs/RELEASE_NOTES.md`, ligne « Update, for the operator »), `docs/RUNBOOK_DEPLOY_CHECKLIST.md`, entrées
du backlog sur l'archive des films du site hébergé.

Ce que la montée change pour le serveur : tous les rejeux passent du schéma 125 au schéma 127 et pèsent environ 40 %
de plus (local, mesuré : 2 149 245 711 puis 3 003 833 741 octets, soit 2,15 Go puis 3,0 Go pour 1 455 rejeux).
Un rejeu à l'ancien schéma est jugé périmé par la 8.3.0 et refait depuis son film (`replaybuild`, `Verdict` : schéma
différent du courant et faits du film absents = « à redécoder »). Le site hébergé n'a plus ses films : sans geste
préalable, ces rejeux restent périmés.

### D1. Contrôles avant (l'utilisateur, ou une session prévenue)

- Espace disque du serveur : prévoir au moins 5 Go libres. Rejeux : environ +0,85 Go (local, mesuré). Dossier
  d'attente : 3,0 Go de plus tant qu'il existe. Dossier de repli de D6 : 2,15 Go de plus. Faits de film : +0,3 Go
  en local (7,2 puis 7,5 Go) ; le serveur n'en garde que s'il a gardé des films : à vérifier avant le déploiement.
  Commande : `df -h /opt/levelup/data` et `du -sh /opt/levelup/data/cache/replays`.
- Sauvegarde restic fraîche (modèle : P4 de `gestes_prod_8_2_0.md`, procédure `scripts/RESTIC_BACKUP.md`).
- Aucune passe `backfill` en cours : `pgrep -f '[b]ackfill'` vide.
- Archive des films : vidée le 2026-11-23 (backlog, entrée « [films/prod] Le calcul des frags archive chaque film... »).
  Contrôle : liste du dossier d'archive vide ou presque.
- Rejeux de la démonstration : une montée de schéma rend tous les rejeux figés de la démonstration périmés ; il faut
  les cuire en local et les envoyer AVANT le push sur `main` (étape permanente « Replay schema bump » de
  `docs/RUNBOOK_DEPLOY_CHECKLIST.md` : `levelup backfill-replay --demo --dry-run` puis `--demo`, `rsync` des seuls
  `.json.gz` de la démonstration). Contrôle : au déploiement, le journal de `seed-demo` (section `rejeux figés`) ne
  liste aucun rejeu `perime`, `recuit` ou `absent`. Si échec : la démonstration garde son rejeu précédent ou ne le
  sert pas, sans plantage (runbook) ; refaire l'envoi et relancer le déploiement de la démonstration.

### D2. Mettre les rejeux au schéma 127 AVANT le premier démarrage de la 8.3.0

Deux voies ; seule la première couvre les matchs dont le film n'existe plus sur le serveur.

**Voie (a), à retenir : copier les rejeux régénérés en local** (régénération du 2026-11-24 : 1 455 rejeux au schéma
127, 1 h 11 ; `l6_regeneration_reelle_resume.md`).

Condition : la régénération locale est refaite si le décodeur ou le schéma change avant la release (la v1.6.1 est celle
qu'exige aujourd'hui `apps/go-api/go.mod`). Aucune base ne se copie : le dossier des rejeux seul (`.json.gz` et
`.meta`, ni `rasters/`, ni `.derived.json`, comme en 8.2.1).

1. Qui : l'utilisateur, ou une session après l'avoir prévenu. Quand : avant le déploiement ; le serveur peut rester
   actif, on ne touche pas au dossier servi à cette étape.
2. Poser les fichiers dans un dossier d'attente SOUS `data/`, à l'abri du `git clean` du déploiement (leçon de la
   8.2.0) : `/opt/levelup/data/replays-staging-v8.3.0/halo_infinite/`. Transfert : 3,0 Go (1 455 rejeux), contre
   2,15 Go avant. Modèle de commande : le `rsync` de `docs/RUNBOOK_DEPLOY_CHECKLIST.md`. Contrôle : 1 455 `.json.gz`
   et 1 455 `.meta`, taille totale identique au local, et `grep -l '"schemaVersion":127' .../*.meta | wc -l` égal
   à 1 455. Si échec : relancer le transfert (rsync reprend) ; ne rien poser dans le dossier servi.
3. Bascule : `bash data/replays-staging-v8.3.0/BASCULE.sh` (simulation), puis `... --apply` (copie par temporaire et
   renommage, contrôle de taille, comme à la 8.2.1 : 1 455 rejeux copiés attendus, 0 erreur). Les rejeux servis sans
   équivalent régénéré ne sont pas touchés. Si échec : le script s'arrête à la première erreur ; relancer après
   correction (il est idempotent).
   **À vérifier avant le déploiement** : `BASCULE.sh` n'est pas versionné (il vit sur le serveur) ; le recréer depuis
   celui de la 8.2.1 en changeant le dossier d'attente et le schéma attendu (127).

Point d'ordre à trancher : les notes de version et le plan demandent les rejeux au schéma 127 AVANT le premier
démarrage de la 8.3.0, alors que la bascule de la 8.2.x se faisait APRÈS le démarrage. Option retenue par la
consigne : serveur arrêté, bascule `--apply`, puis démarrage de la 8.3.0 (le dossier servi est au 127 dès le premier
démarrage ; un ancien binaire arrêté ne le lit pas). Ce que fait le premier démarrage devant des rejeux à l'ancien schéma sans
film est ÉTABLI (vérifié le 2026-11-24 par lecture du code, non rejoué sur une copie) : rien. La 8.3.0 les sert tels quels (`apps/go-api/internal/service/replay_service.go`, `GetReplay` : aucune comparaison de schéma à la lecture, désérialisation tolérante, calques récents absents) ; la régénération à la demande est réservée au bureau et au développement (`apps/go-api/internal/config/deployment.go`, capacité `GenerateReplays`), donc sur le site hébergé rien n'est remis en file ni retéléchargé ; seul un administrateur voit le badge « à régénérer » (`apps/web/src/features/match-replay/ui/ReplaySchemaBadge.tsx`) ; `docs/RELEASE_NOTES.md` annonce que les anciens rejeux restent lisibles. Non bloquant ; ces rejeux n'auront jamais les calques neufs (entrée du backlog « Rejeux du site hébergé à l'ancien schéma, sans film »).

**Voie (b), régénérer sur le serveur : impossible pour les matchs sans film.** L'archive des films du site hébergé a
été vidée le 2026-11-23, et une tâche planifiée en retire chaque heure les films de plus de 24 h (backlog). Le serveur
a rempli son disque au rythme d'environ 20 Go de films par semaine, avec 5 425 films de frags en retard au relevé :
ces films servent au calcul des frags, rien ne garantit qu'un film soit présent pour un match de rejeu donné. À la
8.2.1, environ 2 080 rejeux servis n'avaient déjà pas d'équivalent régénéré faute de film (`gestes_prod_8_2_1.md`).
Cette voie ne couvre au mieux que les matchs dont le film est encore là : ne pas compter dessus pour le parc.

### D3. Passes dérivées à rejouer SUR le serveur, après la bascule (serveur arrêté, une fenêtre)

Elles écrivent dans la base partagée du serveur : elles ne se copient pas. Ordre de la procédure locale
(`l6_regeneration_procedure.md`), durées mesurées en local le 2026-11-24 ; le serveur a moins de cœurs, compter plus
(non mesuré : à vérifier avant le déploiement) :

```bash
cd /opt/levelup && docker compose stop levelup
LU() { docker compose run --rm --no-deps levelup levelup "$@"; }
LU backfill-usage-summary            # 3 min 50 en local ; sans --force
LU backfill-pad-tiers --force        # 3 min 47
LU backfill-killsource --workers 1   # 2 min 33 en local (1 454 films sautés) ; voir la note ci-dessous
LU backfill-vehicle-takes --force    # 3 min 43
LU backfill-flag-grabs-net --force   # 3 min 34
LU tactical-rasters --backfill       # 4 min 34 ; seconde passe : 0 écrit
LU backfill-kickoff --dry-run        # d'abord, lecture seule
LU backfill-kickoff                  # 7,8 s en local ; range la révision du coup d'envoi
```

- `backfill-killsource` décode des films : sur le serveur, sans film, il est sans objet (décision de la 8.2.1 :
  « sans objet en prod, fait en local »). À vérifier avant le déploiement : si on l'omet, quel état les journaux
  de morts du serveur gardent-ils après la montée.
- Contrôle de chaque passe : le bilan imprimé (0 échec), puis la passe relancée dit tout « à jour ». Durée cumulée
  en local : environ 20 min ; prévoir une fenêtre de 40 min sur le serveur.
- Si une passe échoue : la relancer (elles reprennent où elles se sont arrêtées) ; ne pas enchaîner la suivante.
- Rattrapage du coup d'envoi : par la commande ci-dessus, sinon au démarrage quand la révision `kickoff_revision`
  du `sync_meta` diffère de celle du binaire (ADR 0050). Lancée avant, elle évite l'attente au démarrage. Contrôle :
  une seconde simulation donne 0 changement.
- Recalcul des notes : automatique au premier démarrage, joueur par joueur (ADR 0047) ; rien à lancer. Contrôle :
  journal `MatchRecomputer: terminé` pour chaque joueur, et un second redémarrage qui ne relance rien. Ne pas
  redémarrer en boucle pendant le recalcul.
- Redémarrage : `docker compose up -d levelup`, puis `/health` répond 200.

### D4. Nombre de fils du décodeur sur le serveur : 1, aucun réglage

Le nombre est dérivé du profil de déploiement (ADR 0044) : `decoderThreadsOf` rend 4 pour `desktop` et `dev`, 1 pour
`hosted` et `demo` (`apps/go-api/internal/config/deployment.go`, relu). Rien à poser. Au-delà de 1 fil seulement, le
décodeur peut employer brièvement quelques goroutines de plus que demandé (commentaire de `decoderThreadsLocal`).

Contrôle : aucun journal n'imprime ce nombre (procédure locale). Le contrôle indirect est que le serveur tourne bien
au profil hébergé. **À vérifier avant le déploiement** : l'endroit exact où se lit le profil (journal de démarrage ou
réponse de `/bootstrap`).

### D5. Purge horaire des films du serveur : elle reste en place

L'unité `levelup-purge-films.timer` (script `/usr/local/bin/levelup-purge-films.sh`) retire chaque heure les films
archivés depuis plus de 24 h (backlog). Elle reste tant que le correctif n'est pas livré : « le calcul des frags
respecte le réglage d'archivage », avec un site hébergé qui n'archive plus par défaut (capacité du profil de
déploiement, ADR 0044) et une application Windows qui continue d'archiver. Condition de retrait : correctif livré ET
déployé, puis contrôle que le disque ne regrossit plus. Geste de retrait (l'utilisateur, non exécuté ici) :
`systemctl disable --now levelup-purge-films.timer`. Si le disque regrossit après : `systemctl enable --now
levelup-purge-films.timer`. L'état du correctif à la clôture de la 8.3.0 est à vérifier avant le déploiement.

### D6. Retour arrière

- Avant la bascule, copier (pas déplacer) le dossier des rejeux servi, schéma 125, vers un dossier de repli sous
  `data/` ; le garder jusqu'au contrôle de D7. Retours arrière certains : ce dossier de repli et la sauvegarde restic.
- Une 8.2.x ne lit pas des rejeux au schéma 127 : non prouvé. La 8.2.1 écrit seulement qu'une 8.2.0 ne connaît pas
  le schéma 124 (`gestes_prod_8_2_1.md`). À vérifier avant le déploiement : essai d'une 8.2.x sur une copie de rejeu
  au schéma 127, ou lecture de `replaybuild`. En attendant, un retour arrière du binaire impose aussi de remettre
  le dossier de repli.
- Les passes dérivées sont append-only : un retour arrière ne les efface pas ; l'ancien binaire lit ses vues
  `_latest` (ADR 0026). Les révisions de notes et de coup d'envoi rangées en base peuvent faire rejouer ces recalculs
  au prochain démarrage d'un autre binaire (comparaison sur « différent », ADR 0047) : le dire avant de revenir en
  arrière (même remarque que G1 de `gestes_prod_8_2_0.md`).

### D7. Contrôles après, puis nettoyage

1. Trois rejeux ouverts sur le site : une arène, une Grande bataille, un Drapeau. Chacun s'ouvre et se lit sans
   message d'erreur.
2. Page d'administration des rejeux (panneau de régénération, `apps/web/src/components/replay-regen/`) : aucun rejeu
   signalé « à régénérer » pour les matchs copiés. Libellé exact à vérifier avant le déploiement.
3. Journaux du serveur sans erreur de schéma : `grep -riE 'FATAL|panic|schema' /opt/levelup/data/logs/*.log`, en
   lisant chaque ligne trouvée (le mot « schema » peut figurer dans des lignes normales).
4. `grep -l '"schemaVersion":127' /opt/levelup/data/cache/replays/halo_infinite/*.meta | wc -l` au moins égal à 1 455.
5. Seulement ensuite : supprimer le dossier d'attente (`rm -rf /opt/levelup/data/replays-staging-v8.3.0`), puis, sur
   un second accord de l'utilisateur, le dossier de repli de D6.

Plafond de mémoire des cuissons (`-plafond-gio`, réglage de l'hôte, pas du décodeur) : à 1 Gio le pic du plus gros film
tombe à 1 161 Mio pour +1,3 % de temps (mesuré sur ce seul film, `.ai/V8.3/annexes_decodeur_v160/profil2.md`, section 6.2) ;
la régénération réelle du 2026-11-24 a donné un pic d'un enfant de 1,64 Gio pour un plafond de 3 Gio, sans aucun arrêt.
À dimensionner d'après la mémoire du serveur.

Points « à vérifier avant le déploiement » de cette section : faits de film du serveur (D1), recréation de
`BASCULE.sh` (D2, le comportement du premier démarrage devant des rejeux périmés est établi, voir plus haut), durée des passes et rôle de
`backfill-killsource` sur le serveur (D3), lecture du profil hébergé (D4), état du correctif d'archivage (D5),
comportement d'une 8.2.x devant le schéma 127 (D6), libellé du panneau d'administration (D7).

## Archivage des films et démarrage du serveur (backlog du 24 novembre, piste serveur)

Écrit le 2026-11-24 à l'intégration de la piste. Rien n'est exécuté. Complète D5 : la purge horaire des films
ne se retire qu'après le contrôle A3.

### A1. Avant de déployer : lire deux clés du fichier de réglages du serveur

Dans `app_settings.json` du serveur, lire `archive_films` (présente ou absente, sa valeur) et
`replay_retention_months`.

| `archive_films` | `replay_retention_months` | Effet de la 8.3.0 |
|---|---|---|
| absente | 0 | rien ne change ; le site n'archive plus les films (défaut du profil hébergé) |
| absente | plus de 0 | la durée de conservation est ramenée à 0 (illimitée) avec un seul avertissement au journal, puis écrite ainsi dans le fichier à la première modification d'un réglage |
| `true` écrite | toute valeur | le nouveau défaut ne s'applique pas : le site continue d'archiver tant que la clé n'est pas passée à `false` |
| `false` | 0 | état visé du site hébergé |

Décision à prendre dans le cas « absente, plus de 0 » : accepter la conservation illimitée des rejeux, ou
écrire `archive_films: true` en connaissance de cause (le site archive alors de nouveau les films).

### A2. Si la clé vaut `true` : la passer à `false`

Par `PATCH /settings`, après avoir vérifié que `replay_retention_months` vaut 0 (sinon la demande est refusée).

### A3. Après le déploiement : contrôler, puis retirer la purge horaire

- Le dossier d'archive des films ne grossit plus ; le compteur `killsource_films_non_archives` monte.
- Alors seulement : retirer la tâche planifiée de purge horaire des films (minuterie systemd du serveur ; son
  nom se lit par `systemctl list-timers`).

### A4. Démarrage : deux lignes à lire au journal

`pool: créé vide…` puis, à la fin de la résolution des comptes, le bilan avec `resolve_ms`. Un bilan « aucun
compte résolu » demande d'authentifier un joueur. Aucun geste. Le gain de temps au démarrage n'a été mesuré que
sur un banc simulé : relever le temps réel jusqu'à « serveur prêt » au premier déploiement.

## Données, coup d'envoi et Emprise (backlog du 24 novembre, pistes données et mètres)

Écrit le 2026-11-25 à l'intégration. Rien n'est exécuté.

### B1. Ce que fait le premier démarrage, sans geste

1. Deux étapes de schéma : `shared_highlight_events_dedupe_v1` (Halo Infinite seul ; reconstruit la table
   des temps forts sans les lignes écrites deux fois ; sur la base du poste 415 921 lignes puis 377 348 ;
   10,7 s mesurées sur 6,3 millions de lignes) et `shared_medals_earned_view_v2`.
2. Rattrapage du coup d'envoi (révision `kickoff-2026-11-24b`), puis recalcul des notes joueur par joueur
   (`perf-2026-11-24b`, `lusr-2026-11-24b`).
3. Au premier cycle de films de chaque titre : la marque « film absent » est retirée des matchs dont le film
   est complet à l'archive (ligne de journal « marques retirées »).

Avant de déployer, compter en lecture seule sur la base de production les matchs à éliminations en double
(requête 2.1 de `.ai/annexes_backlog_1124/temoins_avant.md`) : la migration n'a été vérifiée que sur la base
du poste.

### B2. Commandes à lancer après la bascule (serveur arrêté, une fenêtre, avec les passes de D3)

- `levelup backfill-usage-summary` : une fois (révision `lu2`). Avant elle, une médaille Vengeur héritée peut
  disparaître d'un match dont le fil des morts n'avait pas été lu : compter d'abord en production les passes
  `lu1` sans `revenge_kills` sur un match qui porte la médaille 9000000001.
- `levelup backfill --gamertag <joueur> --citations-recompute-all` : la citation des captures de zone change
  de valeur sur les matchs de Bases qui étaient doublés.
- `levelup backfill-lead-share --force --match <identifiants>` : Mainmise des matchs dont la durée au registre
  est fausse (sur le poste : 2 matchs « fenêtre incohérente », 10 mesurés sur une fenêtre tronquée).
- `levelup backfill-killsource` : recalcule la part « hors radar » des vies de l'Emprise (révision
  `placement-2026-11-24`). Exige les films à l'archive : sans film, un match garde son ancienne valeur,
  sous-estimée. Sur le serveur, où l'archive a été vidée le 2026-11-23, rien ne se recalcule. Sur le poste :
  décodage de plus de 1 400 films, à lancer seulement avec l'accord du user.

### B3. Non réparé par cette version

Le temps de jeu écrêté des matchs à durée fausse (35 matchs, environ 550 joueurs sur le poste) : entrée du
backlog « Temps de jeu écrêté sur les matchs dont la durée au registre est fausse ».

## Plan du backlog du 29 novembre (données, notes, décodeur v1.7.1)

Écrit le 2026-11-30 à la clôture du plan `.ai/PLAN_BACKLOG_2026-11-29.md` (item Z.4). Rien n'est exécuté par ce texte.
Ce plan change ce que fait la 8.3.0 sur trois points : le décodeur passe à la v1.7.1 (schéma des rejeux 128, 1 457 rejeux
au parc du poste), trois colonnes mortes du registre des matchs et une table vide sont retirées, et trois recalculs
sont à lancer à la main. Les sections « Décodeur de film v1.6.1 » (D1 à D7) restent valables, avec deux changements :
le schéma attendu est 128 et non 127, et le parc compte 1 457 rejeux et non 1 455.

Déjà fait sur le poste par la session du plan, avec l'accord du user (D-24, 2026-11-30) : régénération des 1 457 rejeux au
schéma 128 (1 h 16, 0 échec), passes dérivées (sans les trois recalculs ci-dessous), `levelup backfill-killsource --force`
(1 h 15, 1 462 films écrits, 0 erreur), sauvegarde des rejeux d'avant. Les migrations de la release ont joué à la
première écriture sur le poste (registre des matchs de 49 à 46 colonnes, 2 050 lignes ; table vide retirée).

### C1. Sur le POSTE, par l'utilisateur, serveur arrêté, dans cet ordre

Fait le 2026-11-30 : citations recalculées pour les 4 joueurs suivis (3 208 matchs, 0 échec) ; 20 durées écrêtées reprises de l'API (0 refusée), Mainmise rejouée sur ces 20 matchs (14 mesurés, 6 non mesurés faute d'événements de mode) ; 2 578 scores d'engagement recalculés ; sauvegarde d'avant gardée hors du dépôt.

Chaque commande écrit dans la base du poste : un seul processus écrivain (ADR 0013), donc serveur et outils arrêtés.

1. Recalcul des citations (la citation « Annexion forcée » ne compte plus que les captures et les morts du joueur) :
   `levelup backfill --all --citations-recompute-all`
   Contrôle : le bilan imprimé, avec les vérifications V1 à V4 des citations, sans échec.
2. Reprise des durées écrêtées (20 matchs mesurés sur le poste), en quatre temps :
   1. `levelup backfill-durations --liste` : la liste mesurée, aucun appel à l'API, base en lecture seule.
   2. `levelup backfill-durations --gamertag <joueur> --dry-run` : relit l'API, n'écrit rien. `<joueur>` est un joueur suivi
      dont les jetons servent à relire l'API (magasin de jetons, jamais de re-capture).
   3. `levelup backfill-durations --gamertag <joueur>` : relit l'API et écrit ; un match dont la durée relue reste plus
      courte que le jeu n'est pas écrit.
   4. La ligne de suite que la commande imprime en fin de bilan : la Mainmise des matchs corrigés
      (`levelup backfill-lead-share --force --match <identifiants>`), puis le recalcul des scores d'engagement (voir 3).
   Contrôle : le bilan de l'étape 3 ne compte aucun match refusé sans explication ; relancer l'étape 1 ne liste plus
   les matchs réparés (déduit, non rejoué). La reprise pose la marque « notes à rejouer » des joueurs concernés : leurs notes se rejouent
   une fois à la synchronisation suivante (ADR 0050 D-9), rien à lancer.
3. Recalcul des scores d'engagement (la fenêtre d'engagement se borne sur le début plus la durée, non plus sur l'heure
   de fin de l'API) : `levelup backfill --all --engagement-scores --force`. À lancer une fois, après la reprise des
   durées. Contrôle : le bilan imprimé, sans échec.

### C2. En PRODUCTION, au déploiement de la 8.3.0 (l'utilisateur prévenu avant, serveur arrêté pour les écritures)

Règles inchangées : jamais de copie d'une base locale vers la production ; seuls les rejeux se copient (D2). Rien n'est
lancé sans l'accord de l'utilisateur.

1. Avant de déployer, en lecture seule : vérifier que la table `match_weapon_hit_distance` de la base partagée de
   Halo Infinite est vide (`SELECT COUNT(*) FROM match_weapon_hit_distance`, résultat attendu 0). La migration
   `shared_drop_match_weapon_hit_distance_v1` ne la supprime que vide : sinon elle reste, avec un avertissement au
   journal, et la décision de la vider ou de la garder revient à l'utilisateur. Compter aussi, pour comparer après : les
   lignes et les clés distinctes du registre des matchs (`match_registry`).
2. Au premier démarrage de la 8.3.0, sans geste : les migrations retirent trois colonnes du registre des matchs
   (`t0_quality`, `film_match_start_ms`, `playable_duration_seconds`) par reconstruction de la table, et retirent la table
   vide de l'étape 1. Contrôle : le journal de démarrage ; le registre garde le même nombre de lignes et de clés
   distinctes qu'avant (sur le poste : 2 050 et 2 050).
3. Les mêmes recalculs que sur le poste, dans le même ordre (C1, étapes 1 à 3), serveur arrêté, avec le préfixe `LU` de
   la section « Règles de la 8.2.x ». La liste mesurée de production peut différer de celle du poste : la relire à
   l'étape C1.2.1 avant d'écrire.
4. Requête de contrôle des temps de jeu manquants (décision D-21 : rien ne change sur le poste, la requête se rejoue ici) :
   requête du compte rendu de A.4 (`.ai/annexes_backlog_1129/etape0_levelup.md`, section 2, item A.4), soit les lignes de
   `match_participants` dont `time_played_seconds` est NULL ou 0, réparties entre bots et humains.
   ```sql
   SELECT COUNT(*) FROM match_participants WHERE time_played_seconds IS NULL OR time_played_seconds = 0;
   ```
   Sur le poste : 44 lignes sur 29 149, toutes des bots. Contrôle : aucun joueur humain. Si elle en trouve : rouvrir
   l'entrée (la durée du match remplace les 600 s supposées de la note de performance, D-21).
5. Régénération des rejeux de production : selon la procédure du poste, par la voie (a) de D2 de la section « Décodeur de
   film v1.6.1 » : copier les rejeux régénérés du poste (jamais une base), dossier d'attente sous `data/`, simulation
   puis `--apply` de la bascule, en remplaçant le schéma attendu 127 par 128 et le décompte 1 455 par 1 457. La montée
   de schéma de 127 à 128 rend de nouveau périmés les rejeux de la démonstration : même étape que D1 (déduit de D1 ;
   vérifier au déploiement par le journal de `seed-demo`). Les passes dérivées de D3 se rejouent après la bascule ;
   `backfill-killsource` reste sans objet en production (pas de films).
6. Le push sur `main` déclenche le déploiement : l'utilisateur est prévenu, et ce geste est le sien.

## Plan du backlog du 6 décembre (décodeur v1.8.0, brique des cartes v1.6.0, MVP et LVP, rejeux partagés)

Écrit le 2026-12-07 à la clôture du plan `.ai/PLAN_BACKLOG_2026-12-06.md` (item R.7). Rien n'est exécuté par ce texte. Ce plan
monte le décodeur à la v1.8.0 (schéma des rejeux 129, aucune révision de couche), la brique des cartes à la v1.6.0 et la brique de
l'API Halo à la v1.3.0 (`apps/go-api/go.mod`). Les sections « Décodeur de film v1.6.1 » et « Plan du backlog du 29 novembre »
restent valables, avec un schéma attendu de 129 et le nombre de rejeux du parc relu avant la copie. Les gestes E2 à E5 sont ceux
du user (D-15 du plan) : un film ou une carte à la fois, jamais en lot.

### E1. Scène 3D : étiquette numérotée du fork (item R.7), avant `main`

Fait le 2026-12-07 : étiquette `v0.1.2-levelup.1` du fork, même commit ; `require` et `replace` la portent, le commit reste
écrit en commentaire du `replace` (lu par le garde de fraîcheur web). Les calques d objets des cartes 3D se reconstruisent
une fois à la première ouverture (la version du module entre dans leur clé de cache).

La scène 3D est exigée par une pseudo-version et un `replace` vers le fork public (`apps/go-api/go.mod`, ADR 0051 D-1). Avant
`main` : poser une étiquette numérotée sur le fork et remplacer la pseudo-version par elle (le geste était écrit dans le plan du
rejeu 3D seulement ; le relevé de l'audit du 2026-12-06 le classe « avant `main` »). Contrôle : plus de pseudo-version pour la
scène dans `go.mod`, et le serveur de bureau se compile avec `-tags=scene3d`.

### E2. Fonds de carte : ordre des gestes (items K.1 à K.6, G.5)

Fait le 2026-12-07, sans recuire aucune carte (étapes 2 et 3) : points d apparition ajoutés à 93 cartes Forge, plan par mode
ajouté aux sidecars (trois cartes ont un plan qui diffère selon le mode : Boulevard, Ardent Prayer, Banished Narrows ; une
famille refusée par le garde-fou de 25 % sur Security Zone ; Thunderhead et Thunderhead Heavies sans maillage) ; images de
fond, calage, relief et plan des murs identiques à avant. Les cartes natives n ont ni points d apparition ni plan par mode
tant que leurs variantes ne sont pas rapatriées (`mapnav-fetch -fichier map.mvar`). L étape 1 n est PAS faite : retirer le
levier des cinq cartes ne joue qu à leur cuisson complète et demande de retirer le levier du code dans le même geste (un
test refuse un levier sans carte). Recuisson complète faite le 2026-12-08 sur le poste, avec les avis, et publiée dans les
fonds du dépôt selon les choix du user carte par carte (40 cartes au nouveau fond, 2 au fond du 7/12, 5 gardées) ; le levier
est retiré du code et des réglages dans le même geste. Rien à faire en production : les fonds partent avec la version.

Décision du user du 2026-12-06 : les fonds « Rendu » des cartes Forge ne sont pas recuits pour l'échelle des objets (le Plan
reste la référence ; la correction reste dans la brique). Ce que G.5 recuit se décide carte par carte avec le user.

1. Retirer `rogneAuxVolumesDeMort` du réglage des cinq cartes concernées (The Pit, Ronin, Warehouse, Goliath, Rat's Nest ;
   `data/titles/halo_infinite/reference/map_fond_reglages.json`, relevé du journal de K.1 : la sonde de lumière et la coupe de
   maillage ne sont plus des volumes de mort, le cadrage ne doit plus en dépendre).
2. `mapfond-build --apparitions-seul`, puis `mapfond-build --plan-seul`, **carte par carte** (`--maps`), avec le tableau avant et
   après (`--rapport-tsv`, `--avant-dir`). Le premier ajoute les points d'apparition et leur axe au sidecar (goutte d'apparition
   du rejeu), le second refait le plan, par mode (K.5). Détail des options : `docs/COMMANDS.md`, section `mapfond-build`.
3. `go run ./cmd/mapfond-webp -convertir` ensuite, comme après toute cuisson.
4. Contrôle à l'écran du user pour chaque carte avant de passer à la suivante ; relire d'abord les avis par carte (entrée du
   backlog « 44 cartes au calage dérivé »). Une carte refusée par un garde-fou (25 % de surface) reste au fond publié.

### E3. Republication des rejeux du parc depuis les faits (item G.3)

Fait sur le POSTE le 2026-12-07, avec l accord du user : sauvegarde des rejeux et des bases hors du dépôt, 1 463 rejeux au
schéma 129 (20 min, 2 films vides non lus, 3 cartes hors catalogue), passes dérivées de D3 sans échec, rôles MVP et LVP
(1 462 matchs écrits), `backfill-killsource` (36 min, 0 erreur). Les temps forts se rattrapent au premier démarrage du
serveur. Reste l étape 4 (production), au déploiement.

La montée de la v1.8.0 change la cause de fin de vie des joueurs, la lecture de la victime d'une partie des éliminations et celle
des portages du drapeau : les rejeux et les données dérivées se refont une fois.

1. Sauvegarde d'abord (rejeux et bases du poste), puis republier les rejeux **un film à la fois** (`levelup backfill-replay`,
   option `--limit`), jamais en lot, avec l'accord du user (règle de la régénération du parc : une par version, CLAUDE.md règle 19).
2. Passes dérivées, dans cet ordre : les temps forts (un fichier par match, rattrapé par la tâche de démarrage quand la révision
   ou le rejeu change, ADR 0052 D-5), puis `levelup backfill-role-timeline --dry-run`, puis sans `--dry-run` (MVP et LVP dans le
   temps ; serveur arrêté pour l'écriture).
3. Puis `levelup backfill-killsource` : **toutes les lignes repassent une fois**, parce que la clé de saut compte désormais les
   révisions de la grammaire et du profil (item G.1) en plus de la révision du décodeur ; durée de l'ordre de celle de la reprise
   du 29 novembre (plus d'une heure sur le poste).
4. En production : mêmes passes après la copie des rejeux du poste (voie (a) de D2 : jamais une base), sans `backfill-killsource`
   (le serveur n'a pas de films). Déduit, à vérifier avant le déploiement.

### E4. Rejeux 2D partagés entre le bureau et le développement (item S.8)

Fait côté développement le 2026-12-07 : `replay_artifacts_dir` réglé sur le dossier commun validé par le user, les rejeux
régénérés y sont rangés. Reste : poser le même réglage sur l application de bureau quand la 8.3.0 y est installée, puis
l étape 2 (nettoyage).

1. Régler `replay_artifacts_dir` (chemin absolu, même dossier) sur les **deux** serveurs : changer le réglage ne déplace rien,
   chaque serveur construit ce qui manque dans le nouveau dossier, rangé par `<titre>/couches-<empreinte>/`. Les faits de film
   restent sous le cache local de chaque serveur ; le réglage n'a pas d'écran (fichier de réglages).
2. Nettoyage : `levelup replay prune` en **simulation** depuis le serveur le plus récent (il liste les anciennes empreintes et
   l'espace rendu), puis `levelup replay prune --apply` seulement quand tous les serveurs sont passés à la nouvelle version, sinon
   ils reconstruisent ce qui a été retiré. Rien ne se lance seul.

### E5. Suivi de présence en production (item S.2, ADR 0038)

Lu le 2026-12-07 (lecture seule) : accord « granted » pour le compte du suivi. À relire juste avant le déploiement.

Avant le déploiement sur l'instance hébergée : vérifier que le compte qui sert de tracker au suivi de présence a un accord de
mise en commun enregistré (`docker compose exec -T -u appuser levelup levelup pool-sharing list`, depuis `/opt/levelup`,
lecture seule : état « granted » attendu pour ce compte). Sans accord, le suivi s'arrête au démarrage (l'accord est relu à
chaque démarrage). Si l'accord manque : le demander au propriétaire du compte, jamais le poser à sa place.

## Affichage de la précision (plan du 11 décembre, fusionné le 13 décembre)

Aucun geste à faire. Au premier démarrage de la 8.3.0, le serveur ajoute la colonne des touches à la tête
(migration au schéma 254), puis relit en tâche de fond les artefacts de rejeu du parc pour compter les têtes par arme.
Ce rattrapage se fait par rafales de 100 matchs, s'arrête pendant une partie en cours et reprend au démarrage suivant
s'il est interrompu. Sur le poste de développement : 2 050 matchs examinés au démarrage ; le remplissage initial de
1 457 matchs avait pris 3 min 18 s. Surveiller dans le journal la ligne « précision par arme : rattrapage de révision
terminé » (`illisibles` doit valoir 0). Rien ne s'affiche pour les têtes d'un match tant que le rattrapage ne l'a pas lu.

## Zones touchées (plan du 13 décembre)

Ce que fait le premier démarrage, sans geste : la migration au schéma 256 ajoute les huit colonnes des zones à la table
de précision par arme, puis le rattrapage de révision (`weaponprecision.ProjectionRev` = `2026-12-13.1`) relit les
rejeux rangés. Un rejeu d'un schéma antérieur à 156 n'a aucune zone : il est compté `schema_ancien` et n'écrit rien.
Tant que le parc n'est pas régénéré, tous les matchs affichent « zones inconnues » et « têtes — », y compris ceux qui
montraient une part des têtes avant la 8.3.0 (plus aucun repli sur l'ancienne colonne des têtes, qui sous-comptait
d'environ 8 fois).

### Z1. Sur le POSTE

1. Régénérer le parc avec le décodeur de la release (une seule fois, règle de la régénération du parc), avec l'accord
   de l'utilisateur. Chaque rejeu régénéré écrit ses zones par la chaîne de dérivation : aucun rattrapage en plus.
2. Contrôle après : `levelup backfill-weapon-accuracy --dry-run` (serveur arrêté) ; `schema_ancien` ne doit plus
   compter que les matchs sans film.

### Z2. En PRODUCTION (prévenir l'utilisateur avant)

Les rejeux copiés depuis le poste ne passent pas par la chaîne de dérivation du serveur.

- Si les rejeux régénérés sont copiés AVANT le premier démarrage de la 8.3.0 : le rattrapage du démarrage écrit les
  zones, sans geste. Journal : ligne « précision par arme : rattrapage de révision terminé », `illisibles` = 0.
- Si la copie a lieu APRÈS le premier démarrage (révision déjà rangée) : serveur arrêté, dans la même fenêtre que
  les passes de D3, `levelup backfill-weapon-accuracy --force`.

Contrôle après, en lecture seule : parmi les matchs dont une passe ANTÉRIEURE porte des touches à la tête dans l'ancienne
colonne `head_hits` (table brute, la vue `_latest` ne montre que la dernière passe), compter ceux dont la dernière passe
a des zones NULL ; attendu : 0, ou seulement des films sans touche lue.
