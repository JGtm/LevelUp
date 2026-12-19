package migration

// steps_shared_weapon_accuracy.go — table `match_weapon_accuracy` : LA PRECISION PAR ARME LUE DU
// FILM, par match, joueur et arme.
//
// ─── CE QU ELLE RANGE, ET D OU ÇA VIENT ───────────────────────────────────────────────────
//
// Le bilan `shotStats[].weapons[]` du document de rejeu (decodeur, schema 130) : par joueur et par
// arme, les tirs, les touches (fractionnaires : certaines regles pesent une touche d un coefficient)
// et la part de chacun qui vient d une regle ajustee ou d un repli (`shotsApprox`, `hitsApprox`).
// La precision d une arme est `hits / shots` ; la part approximative dit ce que cette valeur doit
// a une approximation (decisions D-9, D-11 et D-15 du plan de precision de la Fiesta).
//
// ─── POURQUOI PAS `match_weapon_shots`, NI `weapon_accuracy` ──────────────────────────────
//
//	match_weapon_shots   range les tirs decodes par la passe du film (fire-events bruts, porte de
//	                     ±10 % contre l API, aucune touche). Autre producteur, autre unite de
//	                     generation (le film entier), autre mesure : les melanger ferait lire
//	                     deux comptes de tirs differents dans la meme colonne.
//	weapon_accuracy      table native de Halo 5 (tirs et touches ENTIERS, sans passe ni vue) :
//	                     INSERT sans ancre de generation, donc incapable de retracter une passe
//	                     quand le document est regenere.
//
// ─── UN JOUEUR INSUFFISANT EST ECRIT, ET PORTE `sufficient = FALSE` ───────────────────────
//
// Le decodeur dit, par joueur, si ses donnees suffisent (`shotStats[].sufficient`). Une ligne
// insuffisante est ecrite avec son verdict plutot que tue : l absence de ligne dit « pas lu », la
// ligne a `sufficient = FALSE` dit « lu, et a ne pas afficher ». LE LECTEUR FILTRE SUR
// `sufficient` ; la vue ne le fait pas, pour que le refus reste visible (meme doctrine que
// `publishable` dans `match_weapon_shots`).
//
// ─── CE QUI N EST PAS RANGE ───────────────────────────────────────────────────────────────
//
// Les bots (pas de xuid : la table est cle par xuid) et les touches dont aucune source ne nomme
// l arme (entree sans `w` : elles ne se rattachent a aucune arme et n entrent donc dans aucune
// precision par arme).
//
// ─── APPEND-ONLY (ADR 0026), CREEE DIRECTEMENT ────────────────────────────────────────────
//
// INSERT pur (`persist.WeaponAccuracyPersister`) ; la vue `_latest` retient la DERNIERE PASSE
// ENTIERE par match (`decode_pass`), jamais la derniere ligne par cle : un joueur ou une arme que
// la nouvelle passe ne nomme plus disparait au lieu de survivre. LECTURE VIA LA VUE UNIQUEMENT.
// Enrolee dans les deux listes anti-ART (`sync/append_only_state_guard_test.go`,
// `duckdb/no_raw_rating_reads_test.go`) et dans le registre de compaction.
//
// Table creee dans le shared de TOUS les titres, comme ses soeurs issues du film : sur un titre sans
// rejeu elle reste vide ; le branchement produit se fait sur capability (`film.weapon_accuracy`).

import (
	"database/sql"
	"fmt"
)

func init() {
	Register(Migration{
		Name:     "shared_match_weapon_accuracy_v1",
		TargetDB: TargetShared,
		Description: "Table append-only match_weapon_accuracy (precision par arme lue du film : tirs, " +
			"touches, part approximative, par match/joueur/arme) + decode_pass + index match_id + vue " +
			"match_weapon_accuracy_latest (derniere passe ENTIERE par match)",
		ApplySchema: applyMatchWeaponAccuracy,
	})
}

// applyMatchWeaponAccuracy cree la sequence, la table, son index et sa vue. Idempotente.
func applyMatchWeaponAccuracy(db *sql.DB) error {
	return execScript(db, MatchWeaponAccuracyTableSQL("match_weapon_accuracy")+
		MatchWeaponAccuracyLatestViewSQL("match_weapon_accuracy"))
}

// MatchWeaponAccuracyTableSQL rend le DDL de la table et de son index pour une REFERENCE DE TABLE
// donnee. EXPORTE pour que les fixtures de test ne le recopient pas.
func MatchWeaponAccuracyTableSQL(tableRef string) string {
	return fmt.Sprintf(ddlMatchWeaponAccuracy, tableRef, tableRef)
}

// MatchWeaponAccuracyLatestViewSQL rend le DDL de la vue `_latest` pour une REFERENCE DE TABLE donnee.
func MatchWeaponAccuracyLatestViewSQL(tableRef string) string {
	return fmt.Sprintf(ddlMatchWeaponAccuracyLatest, tableRef)
}

// ddlMatchWeaponAccuracy : la table et son unique index (le seul acces ponctuel reel est « la
// precision de CE match »). AUCUN commentaire SQL : le splitter d `ExecScript` coupe sur `;`.
const ddlMatchWeaponAccuracy = `
	CREATE SEQUENCE IF NOT EXISTS match_weapon_accuracy_id_seq START 1;
	CREATE TABLE IF NOT EXISTS %s (
		id            BIGINT    PRIMARY KEY DEFAULT nextval('match_weapon_accuracy_id_seq'),
		match_id      VARCHAR   NOT NULL,
		decode_pass   VARCHAR   NOT NULL,
		xuid          VARCHAR   NOT NULL,
		weapon_id     UBIGINT   NOT NULL,
		shots         INTEGER   NOT NULL,
		hits          DOUBLE    NOT NULL,
		shots_approx  INTEGER   NOT NULL,
		hits_approx   DOUBLE    NOT NULL,
		sufficient    BOOLEAN   NOT NULL,
		doc_schema    INTEGER   NOT NULL,
		written_at    TIMESTAMP NOT NULL DEFAULT CAST(now() AT TIME ZONE 'UTC' AS TIMESTAMP)
	);
	CREATE INDEX IF NOT EXISTS idx_match_weapon_accuracy_match
		ON %s(match_id);
`

// ddlMatchWeaponAccuracyLatest : LE SEUL CHEMIN DE LECTURE AUTORISE (ADR 0026) — la derniere passe
// entiere par match. La vue ne filtre PAS sur `sufficient` : c est au lecteur de le faire.
const ddlMatchWeaponAccuracyLatest = `
	CREATE OR REPLACE VIEW match_weapon_accuracy_latest AS
	SELECT * FROM %s AS a
	QUALIFY a.decode_pass = FIRST_VALUE(a.decode_pass) OVER (
		PARTITION BY a.match_id ORDER BY a.written_at DESC, a.id DESC
	);
`
