package migration

// steps_shared_role_timeline.go — table `match_role_timeline` : LES RÔLES MVP ET LVP DANS LE TEMPS,
// par tranche de 30 s de la partie jouée, calculés par `analysis/roletimeline` (le calcul du badge
// de fin de match appliqué aux cumuls depuis le coup d'envoi) sur l'artefact de rejeu et le tableau
// final du match.
//
// # CE QUE LA TABLE PORTE
//
// Trois natures de ligne (`row_kind`) dans UNE passe :
//
//	match    UNE ligne par passe, écrite même quand la mesure est refusée : elle fait retenir la
//	         passe entière par la vue `_latest` et porte la raison du refus ;
//	player   une ligne par joueur classé : xuid, mvp_ms, lvp_ms (temps passé dans chaque rôle),
//	         ranked_ms (temps passé dans le classement), joined_ms (entrée au classement) ;
//	slice    une ligne par tranche : slice_index, start_ms, end_ms (axe du match, depuis le coup
//	         d'envoi), mvp_xuid et lvp_xuid (NULL = aucun titulaire).
//
// Les colonnes du MATCH sont recopiées sur chaque ligne de la passe : measured / unmeasured_reason /
// doc_schema (mesuré ou non, et pourquoi), calc_rev (révision du calcul, `roletimeline.Rev` : clé du
// rattrapage), slice_ms (largeur d'une tranche), measured_ms (durée de la partie jouée), estimated
// (dégâts et précision estimés avant la dernière tranche). Les colonnes propres à une nature sont
// NULL sur les deux autres.
//
// Invariant d'une passe mesurée, tenu par `persist.ValidateRoleTimelineBatch` : pour chaque joueur,
// mvp_ms + lvp_ms <= ranked_ms <= measured_ms, et mvp_ms, lvp_ms égalent la somme des tranches où il
// tient le rôle. Les parts se lisent en FRACTION 0..1 (ADR 0006), calculées par le lecteur sur le
// temps classé : mvp_ms / ranked_ms (jamais measured_ms).
//
// # ANTI-ART (ADR 0019/0026/0030)
//
// INSERT purs (`persist.RoleTimelinePersister`), LECTURE VIA `match_role_timeline_latest`
// UNIQUEMENT. La table entre dans les garde-rails : tables protégées de
// `sync/no_art_patterns_test.go`, `sync/append_only_state_guard_test.go`, la regexp de
// `duckdb/no_raw_rating_reads_test.go` et le registre de compaction. L'unité d'écriture est la
// PASSE : la vue rend la dernière passe ENTIÈRE par match, jamais la dernière ligne par clé.
//
// # MULTI-TITRE
//
// La table existe pour tous les titres ; elle reste VIDE sur un titre qui ne déclare pas
// `film.role_timeline`. Le branchement se fait sur capability, jamais sur le slug.

import (
	"database/sql"
	"fmt"
)

func init() {
	Register(Migration{
		Name:     "shared_match_role_timeline_v1",
		TargetDB: TargetShared,
		Description: "Table append-only match_role_timeline (roles MVP et LVP par tranche de 30 s, temps par " +
			"role et par joueur, plus une ligne match de couverture) + decode_pass + index match_id + vue " +
			"match_role_timeline_latest (derniere passe ENTIERE par match)",
		ApplySchema: applyMatchRoleTimeline,
	})
}

// applyMatchRoleTimeline crée la séquence, la table, son index et sa vue. Idempotente.
//
// TOUT ÉLARGISSEMENT FUTUR passe par un step au NOM NEUF qui RECRÉE la vue dans la même
// transaction de schéma : DuckDB FIGE la liste de colonnes d'un `SELECT *` à la création.
func applyMatchRoleTimeline(db *sql.DB) error {
	return execScript(db, fmt.Sprintf(ddlMatchRoleTimeline, "match_role_timeline", "match_role_timeline")+
		fmt.Sprintf(ddlMatchRoleTimelineLatest, "match_role_timeline"))
}

// AUCUN commentaire SQL dans le script : le splitter d'`ExecScript` coupe naïvement sur `;`
// (piège ADR 0026). Le vocabulaire des colonnes est décrit ci-dessus et sur
// `persist.RoleTimelineBatch`.
const ddlMatchRoleTimeline = `
	CREATE SEQUENCE IF NOT EXISTS match_role_timeline_id_seq START 1;
	CREATE TABLE IF NOT EXISTS %s (
		id                BIGINT    PRIMARY KEY DEFAULT nextval('match_role_timeline_id_seq'),
		match_id          VARCHAR   NOT NULL,
		decode_pass       VARCHAR   NOT NULL,
		written_at        TIMESTAMP NOT NULL DEFAULT CAST(now() AT TIME ZONE 'UTC' AS TIMESTAMP),
		row_kind          VARCHAR   NOT NULL,
		measured          BOOLEAN   NOT NULL,
		unmeasured_reason VARCHAR   NOT NULL,
		doc_schema        INTEGER   NOT NULL,
		calc_rev          INTEGER   NOT NULL,
		slice_ms          INTEGER   NOT NULL,
		measured_ms       BIGINT    NOT NULL,
		estimated         BOOLEAN   NOT NULL,
		xuid              VARCHAR,
		mvp_ms            BIGINT,
		lvp_ms            BIGINT,
		ranked_ms         BIGINT,
		joined_ms         BIGINT,
		slice_index       INTEGER,
		start_ms          BIGINT,
		end_ms            BIGINT,
		mvp_xuid          VARCHAR,
		lvp_xuid          VARCHAR
	);
	CREATE INDEX IF NOT EXISTS idx_match_role_timeline_match
		ON %s(match_id);
`

// ddlMatchRoleTimelineLatest : LE SEUL CHEMIN DE LECTURE AUTORISÉ (ADR 0026). Patron EXACT de
// `match_lead_share_latest` : la DERNIÈRE PASSE ENTIÈRE par match.
const ddlMatchRoleTimelineLatest = `
	CREATE OR REPLACE VIEW match_role_timeline_latest AS
	SELECT * FROM %s AS t
	QUALIFY t.decode_pass = FIRST_VALUE(t.decode_pass) OVER (
		PARTITION BY t.match_id ORDER BY t.written_at DESC, t.id DESC
	);
`
