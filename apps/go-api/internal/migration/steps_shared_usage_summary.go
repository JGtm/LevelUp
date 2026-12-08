package migration

// steps_shared_usage_summary.go — tables `match_usage_players` et `match_usage_films` : LE
// RÉSUMÉ D'USAGE D'UN MATCH, dérivé de l'artefact de rejeu déjà cuit (chantier
// session-usage, HANDOFF_SESSION_USAGE_BDD_2026-09-04).
//
// ─── POURQUOI DEUX TABLES, ET POURQUOI EN BASE ─────────────────────────────────────────────
//
// La page Sessions agrège par session ce que chaque joueur a fait de son équipement et des
// socles. Ces grandeurs n'existent que dans les artefacts de rejeu (1,8 Mo pièce, ~16 Mo de
// JSON pour une session de neuf matchs) : le résumé est persisté PAR MATCH au sync, quelques
// centaines d'octets par joueur, et la page lit la base.
//
//	match_usage_players  1 ligne par (match, joueur) : tractions de grappin, épisodes de
//	                     camouflage/surbouclier (compte, durée, frags), déploiements par
//	                     famille (JSON — ensemble ouvert), objets lâchés HORS grenades,
//	                     lancers de grenade (produit, jamais affiché sur Sessions),
//	                     prises de socle d'ARME (total + ventilation JSON par famille),
//	                     et — depuis la révision de projection `us4` (2026-09-09) — LES
//	                     TROIS ISSUES d'un objet pris, ventilées par famille :
//	                     taken/spent/kept/dropped_json (cf. applyMatchUsageOutcomes).
//	match_usage_films    1 ligne par match : l'échelle de temps du film (frame_interval_ms,
//	                     frame_count, duration_ms), les comptes de prises (nommées,
//	                     anonymes, occupations totales), les socles d'arme présents avec
//	                     leurs occupations (JSON) et les occupations de socle de BONUS par
//	                     famille (JSON).
//
// L'EFFECTIF DES CAMPS N'Y EST PAS, À DESSEIN : il vit dans `match_participants` (les parts
// d'équipe et les parités s'y joignent à la lecture) — le dupliquer ferait deux vérités.
//
// ─── LA FRONTIÈRE SOCLE D'ARME / SOCLE DE BONUS ────────────────────────────────────────────
//
// `weaponPads[].weapon` mélange familles d'arme (huit hexa) et noms canoniques de bonus
// (`powerup_camo`, ...). La frontière est `replay.PadWeaponFamilyKey` et elle seule : les
// bonus vont dans `powerup_pickups_json` (anonymes par construction), JAMAIS dans
// `pad_pickups`. Cf. internal/games/halo_infinite/film/replay/usage_summary.go.
//
// ─── APPEND-ONLY, MÊME UNITÉ DE GÉNÉRATION QUE match_weapon_shots ───────────────────────
//
// PK technique `id`, `written_at`, INSERT purs (ADR 0026/0030 : aucun UPDATE/DELETE/ON
// CONFLICT). L'unité de production est L'ARTEFACT ENTIER : les vues `_latest` retiennent LA
// DERNIÈRE PASSE PAR MATCH (`summary_pass`), jamais la dernière ligne par clé — un `_latest`
// ligne par ligne laisserait survivre les joueurs d'une passe précédente qu'une
// re-projection ne produit plus. Le persister (INSERT-only) vit dans
// internal/persist/usage_summary_persister.go.

import "database/sql"

func init() {
	Register(Migration{
		Name:        "shared_match_usage_summary_v1",
		TargetDB:    TargetShared,
		Description: "Tables append-only match_usage_players + match_usage_films (résumé d'usage équipement/socles dérivé de l'artefact de rejeu) + vues _latest par passe",
		ApplySchema: applyMatchUsageSummary,
	})
	Register(Migration{
		Name:        "shared_match_usage_players_outcomes_v1",
		TargetDB:    TargetShared,
		Description: "Colonnes taken_json/spent_json/kept_json/dropped_json sur match_usage_players (les trois issues d'un objet pris, étape E3) + recréation de la vue _latest, qui fige son SELECT * à sa création",
		ApplySchema: applyMatchUsageOutcomes,
	})
	Register(Migration{
		Name:        "shared_match_usage_players_shieldless_v1",
		TargetDB:    TargetShared,
		Description: "Colonne shieldless_kills sur match_usage_players (frags bouclier a 0 suivis de la survie du tueur, citation Presque ca ne compte pas) + recreation de la vue _latest",
		ApplySchema: applyMatchUsageShieldless,
	})
	Register(Migration{
		Name:        "shared_match_usage_levelup_v1",
		TargetDB:    TargetShared,
		Description: "Colonnes shield_breaks, shield_recharges, revenge_kills sur match_usage_players et levelup_rev sur match_usage_films (mesures calculees par LevelUp sur le film : bris, recharges de bouclier, vengeances) + recreation des vues _latest",
		ApplySchema: applyMatchUsageLevelUp,
	})
}

// applyMatchUsageOutcomes ajoute les quatre ventilations d'issue au grain (match,
// joueur), puis RECRÉE la vue joueurs.
//
// ─── POURQUOI UN SECOND STEP, ET PAS UN DDL ÉLARGI ─────────────────────────────────────────
//
// `shared_match_usage_summary_v1` est déjà au ledger de toutes les bases de dev : une
// migration enregistrée ne rejoue jamais, donc élargir son DDL n'ajouterait ces colonnes
// nulle part. Ce step-ci, lui, passe sur les bases existantes comme sur les neuves —
// `addColumnIfMissing` est un no-op quand la colonne est là. Même patron que
// `add_team_rounds_to_match_registry`.
//
// ─── LE PIÈGE DE L'ÉTOILE FIGÉE ────────────────────────────────────────────────────────────
//
// `match_usage_players_latest` est un `SELECT p.*` : DuckDB fige la liste des colonnes à la
// CRÉATION de la vue. Sans la recréation ci-dessous, les quatre colonnes existeraient en
// table et resteraient INVISIBLES au seul chemin de lecture autorisé (ADR 0026) — le
// lecteur échouerait sur un « Binder Error » en les demandant. Le step est donc
// indissociable de l'ALTER, et il est ici plutôt que dans un troisième step parce qu'il
// n'a jamais été appliqué : les deux actions arrivent ensemble partout.
//
// ─── AUCUN BACKFILL SQL, ET C'EST VOULU ────────────────────────────────────────────────────
//
// Les lignes déjà écrites gardent `{}` : leur passe a été projetée par une révision qui ne
// lisait pas `equipmentChanges`. Leur rattrapage est une RE-PROJECTION, pas un UPDATE —
// `replay.UsageSummaryRev` passe à `us4` dans le même lot, ce qui suffit à ce que le
// backfill (`levelup backfill-usage-summary`) reprenne chaque match et écrive une passe
// neuve, en INSERT purs (ADR 0019/0026/0030 : aucun UPDATE ne touche jamais ces tables).
func applyMatchUsageOutcomes(db *sql.DB) error {
	// DEFAULT '{}' ET PAS NOT NULL, et ce n'est pas un relâchement : DuckDB REFUSE
	// toute contrainte sur un ALTER ... ADD COLUMN (« Adding columns with constraints
	// not yet supported »). Le défaut suffit à la propriété qui compte — les lignes
	// des passes antérieures portent `{}`, jamais NULL, et le persister écrit
	// toujours une valeur (usageCountMapJSON rend `{}` pour une map vide). Le lecteur
	// traite de toute façon `{}` comme « aucune » sans allocation (countMapFromJSON).
	for _, col := range []string{"taken_json", "spent_json", "kept_json", "dropped_json"} {
		if err := addColumnIfMissing(db, "match_usage_players", col,
			"VARCHAR DEFAULT '{}'"); err != nil {
			return err
		}
	}
	return execScript(db, ddlMatchUsagePlayersLatest)
}

// applyMatchUsageSummary crée les deux tables, leurs index et leurs vues. Idempotente. Les
// tables étant NET-NEUVES, le piège « CREATE TABLE IF NOT EXISTS n'ajoute jamais une PK à
// une table existante » ne s'applique pas.
func applyMatchUsageSummary(db *sql.DB) error {
	for _, script := range []string{
		ddlMatchUsagePlayers, ddlMatchUsageFilms,
		// films_latest AVANT players_latest : la seconde se définit sur la première.
		ddlMatchUsageFilmsLatest, ddlMatchUsagePlayersLatest,
	} {
		if err := execScript(db, script); err != nil {
			return err
		}
	}
	return nil
}

// ddlMatchUsagePlayers : le grain (match, joueur). UN SEUL INDEX, même argument que
// match_weapon_shots : DuckDB est colonnaire, le seul accès ponctuel réel est « les lignes
// de CE match » ; chaque index en plus coûte à l'INSERT et élargit la surface ART.
const ddlMatchUsagePlayers = `
	CREATE SEQUENCE IF NOT EXISTS match_usage_players_id_seq START 1;
	CREATE TABLE IF NOT EXISTS match_usage_players (
		-- identité technique (append-only : PK non naturelle, ADR 0026)
		id              BIGINT    PRIMARY KEY DEFAULT nextval('match_usage_players_id_seq'),
		match_id        VARCHAR   NOT NULL,
		-- summary_pass : identifiant d'UNE projection d'UN artefact. Unité de génération.
		summary_pass    VARCHAR   NOT NULL,
		-- summary_rev : révision de la projection (replay.UsageSummaryRev). Dit QUELS matchs
		-- re-résumer après un changement de règle, au lieu de tout re-projeter.
		summary_rev     VARCHAR   NOT NULL,
		written_at      TIMESTAMP NOT NULL DEFAULT CAST(now() AT TIME ZONE 'UTC' AS TIMESTAMP),

		xuid            VARCHAR   NOT NULL,

		-- ── ÉQUIPEMENT ─────────────────────────────────────────────────────────────────
		grapple_pulls        INTEGER NOT NULL,
		camo_episodes        INTEGER NOT NULL,
		camo_ms              BIGINT  NOT NULL,
		camo_kills           INTEGER NOT NULL,
		overshield_episodes  INTEGER NOT NULL,
		overshield_ms        BIGINT  NOT NULL,
		overshield_kills     INTEGER NOT NULL,
		-- deployed_json : déploiements par famille du document ({"wall":2,...}). JSON parce
		-- que l'ensemble des familles est ouvert (manifeste du titre) — une colonne par
		-- famille figerait le schéma sur l'état d'un corpus.
		deployed_json        VARCHAR NOT NULL,
		-- dropped_objects : objets lâchés à la mort, HORS familles de grenade (décision
		-- utilisateur 2026-09-04).
		dropped_objects      INTEGER NOT NULL,
		-- grenades_thrown : produit mais JAMAIS affiché sur la page Sessions (même décision).
		grenades_thrown      INTEGER NOT NULL,

		-- ── SOCLES D'ARME ──────────────────────────────────────────────────────────────
		-- pad_pickups : prises NOMMÉES à ce joueur, socles d'ARME SEULEMENT (les bonus
		-- vivent au grain match, powerup_pickups_json — frontière PadWeaponFamilyKey).
		pad_pickups          INTEGER NOT NULL,
		-- pad_pickups_json : la même grandeur ventilée par clé de famille NORMALISÉE
		-- ({"<clé>":n,...}, replay.PadWeaponFamilyKey : huit hexa minuscules sans 0x —
		-- jamais la forme verbatim du document : deux artefacts peuvent écrire la même
		-- famille sous deux conventions, et des clés verbatim la couperaient en deux).
		pad_pickups_json     VARCHAR NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_match_usage_players_match
		ON match_usage_players(match_id, written_at);
`

// ddlMatchUsageFilms : le grain match — l'échelle de temps du film et les comptes de socle.
const ddlMatchUsageFilms = `
	CREATE SEQUENCE IF NOT EXISTS match_usage_films_id_seq START 1;
	CREATE TABLE IF NOT EXISTS match_usage_films (
		id              BIGINT    PRIMARY KEY DEFAULT nextval('match_usage_films_id_seq'),
		match_id        VARCHAR   NOT NULL,
		summary_pass    VARCHAR   NOT NULL,
		summary_rev     VARCHAR   NOT NULL,
		-- artifact_schema : replay.SchemaVersion de l'artefact projeté. Avec summary_rev,
		-- c'est ce qui décide d'un re-résumé après une re-cuisson.
		artifact_schema INTEGER   NOT NULL,
		written_at      TIMESTAMP NOT NULL DEFAULT CAST(now() AT TIME ZONE 'UTC' AS TIMESTAMP),

		-- ── L'ÉCHELLE DE TEMPS DU FILM ─────────────────────────────────────────────────
		-- frame_interval_ms = 0 : artefact sans échelle (ancien schéma) — les durées (camo_ms,
		-- overshield_ms) valent alors 0 et le lecteur DOIT le voir ici plutôt que les croire.
		frame_interval_ms INTEGER NOT NULL,
		frame_count       INTEGER NOT NULL,
		duration_ms       INTEGER NOT NULL,

		-- ── LES SOCLES ─────────────────────────────────────────────────────────────────
		-- pad_occupancies : TOUTES les occupations achevées (arme + bonus + socle
		-- introuvable). pad_named/pad_unnamed : prises de socle d'ARME nommées/anonymes.
		pad_occupancies   INTEGER NOT NULL,
		pad_named         INTEGER NOT NULL,
		pad_unnamed       INTEGER NOT NULL,
		-- weapon_pads_json : socles d'ARME présents, UN élément par socle du document, dans
		-- son ordre ([{"weapon":"<clé normalisée>","occupations":4,"named":3},...] — même clé
		-- que pad_pickups_json) — deux socles de la même arme restent deux entrées,
		-- l'agrégation appartient au lecteur.
		weapon_pads_json  VARCHAR NOT NULL,
		-- powerup_pickups_json : occupations de socle de BONUS par nom canonique
		-- ({"powerup_camo":10,...}). ANONYMES PAR CONSTRUCTION : un bonus s'identifie par un
		-- nom, pas par une famille d'arme — rien n'en descend jamais sur une ligne de joueur.
		powerup_pickups_json VARCHAR NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_match_usage_films_match
		ON match_usage_films(match_id, written_at);
`

// ddlMatchUsagePlayersLatest / ddlMatchUsageFilmsLatest : LE SEUL CHEMIN DE LECTURE AUTORISÉ
// (ADR 0026 — une lecture brute sert les lignes d'une passe précédente). Dernière PASSE par
// match, jamais dernière ligne par clé : l'unité de production est l'artefact entier.
//
// LA PASSE COURANTE SE DÉCIDE SUR match_usage_films, PAS SUR LA TABLE JOUEURS ELLE-MÊME
// (revue adversariale 2026-09-04, deux relecteurs indépendants) : le persister écrit UNE
// ligne film par passe, TOUJOURS — y compris pour une passe sans ligne joueur (artefact
// re-cuit appauvri, roster perdu). Une vue joueurs qui partitionnerait sur sa propre table
// continuerait de servir les joueurs de la passe précédente dans ce cas-là, pendant que
// films_latest servirait la nouvelle passe — le mélange exact que ces vues interdisent.
const ddlMatchUsagePlayersLatest = `
	CREATE OR REPLACE VIEW match_usage_players_latest AS
	SELECT p.*
	FROM match_usage_players AS p
	JOIN match_usage_films_latest AS f
	  ON f.match_id = p.match_id AND f.summary_pass = p.summary_pass;
`

const ddlMatchUsageFilmsLatest = `
	CREATE OR REPLACE VIEW match_usage_films_latest AS
	SELECT f.*
	FROM match_usage_films AS f
	QUALIFY f.summary_pass = FIRST_VALUE(f.summary_pass) OVER (
		PARTITION BY f.match_id ORDER BY f.written_at DESC, f.id DESC
	);
`

// applyMatchUsageShieldless ajoute `shieldless_kills`. NULLABLE ET SANS DÉFAUT, à l'inverse des
// ventilations d'issue : NULL dit « non mesuré » (passes antérieures à `us7`, fil des morts non lu),
// et c'est une information distincte de zéro.
func applyMatchUsageShieldless(db *sql.DB) error {
	if err := addColumnIfMissing(db, "match_usage_players", "shieldless_kills", "INTEGER"); err != nil {
		return err
	}
	return execScript(db, ddlMatchUsagePlayersLatest)
}

// applyMatchUsageLevelUp ajoute les trois mesures que LevelUp calcule sur le film (bris de
// bouclier, recharges complètes, vengeances) et la révision de ce calcul, puis recrée les deux
// vues, qui figent leur SELECT * à la création (films_latest avant players_latest, la seconde se
// définit sur la première).
//
//   - match_usage_players.shield_breaks / shield_recharges / revenge_kills : NULLABLES et sans
//     défaut. NULL dit « non mesuré » (passe antérieure à cette migration, match sans mesure de
//     bouclier, fil des morts non lu) et reste distinct de zéro, comme shieldless_kills.
//   - match_usage_films.levelup_rev : révision du calcul de ces trois colonnes, propre à LevelUp
//     (le décodeur ne la porte pas). NULL = passe écrite avant le calcul. Le rattrapage
//     `backfill-usage-summary` re-dérive un match dont la révision diffère de la courante.
//
// Aucun backfill SQL : une passe se rattrape par une re-projection en INSERT purs, jamais par un
// UPDATE (ADR 0019/0026/0030).
func applyMatchUsageLevelUp(db *sql.DB) error {
	for _, col := range []string{"shield_breaks", "shield_recharges", "revenge_kills"} {
		if err := addColumnIfMissing(db, "match_usage_players", col, "INTEGER"); err != nil {
			return err
		}
	}
	if err := addColumnIfMissing(db, "match_usage_films", "levelup_rev", "VARCHAR"); err != nil {
		return err
	}
	return ApplyMatchUsageLatestViews(db)
}

// EnsureMatchUsageSummary pose le schéma COMPLET du résumé d'usage (tables, colonnes ajoutées par
// les migrations suivantes, vues `_latest`) : les quatre steps `shared_match_usage_*` dans leur
// ordre. Idempotent. Exportée pour les bases que la migration ne construit pas (fixtures des
// lectures de snapshot).
func EnsureMatchUsageSummary(db *sql.DB) error {
	for _, step := range []func(*sql.DB) error{
		applyMatchUsageSummary, applyMatchUsageOutcomes, applyMatchUsageShieldless, applyMatchUsageLevelUp,
		applyMatchUsagePerfect,
	} {
		if err := step(db); err != nil {
			return err
		}
	}
	return nil
}

// ApplyMatchUsageLatestViews (re)crée les deux vues `_latest` du résumé d'usage sur des tables
// déjà là (films_latest avant players_latest : la seconde se définit sur la première). Appelée par
// la dernière migration du résumé et par la reconstruction du schéma partagé d'un snapshot.
func ApplyMatchUsageLatestViews(db *sql.DB) error {
	return execScript(db, ddlMatchUsageFilmsLatest+ddlMatchUsagePlayersLatest)
}
