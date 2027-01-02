package migration

import "testing"

// order_dependency_test.go — garde-fou de DIRECTION de dépendance (Phase 1.5 / MT-23).
//
// Issu de la revue adversariale ultracode 2026-06-15 : les tests de complétude
// (TestCanonicalOrderCompleteness, order_audit_test.go) prouvent que chaque step
// est PRÉSENT dans canonicalOrder, mais sont AVEUGLES à la DIRECTION — un step
// dépendant (ApplySchema nil, qui lit/écrit une table créée par un AUTRE step)
// peut être placé AVANT son créateur. Sur une DB fraîche, le dépendant tape alors
// une table absente ; l'erreur backfill étant non-fatale (registry.go), ça
// converge sur 2 boots — latent, jamais un crash, mais incorrect.
//
// Ce test attrape toute FUTURE inversion de ce type lors des relocations Phase 1.5.

// stepDependencies déclare les couples (dépendant → créateur requis) où le
// dépendant ne crée PAS sa table. canonicalOrder DOIT placer le créateur AVANT.
// Étendre dès qu'une nouvelle step ApplySchema-nil est relocalisée.
var stepDependencies = map[string]string{
	// shared_seed_tier_boundaries_v2 (ApplySchema nil) INSERT dans lusr_hyperparams_v2,
	// table créée par shared_create_skill_v2_tables → créateur DOIT précéder. Corrigé en
	// b27 (reorder sous sign-off). La partie (1) du test vérifie que l'ordre reste correct.
	"shared_seed_tier_boundaries_v2": "shared_create_skill_v2_tables",
	// purge_weapons_name_fr_column (V721-05.1) rebuild la table `weapons` créée par
	// add_weapon_registry — le créateur DOIT précéder. Sur DB fraîche l'inversion
	// serait inoffensive (tableExists no-op, puis add_weapon_registry crée `weapons`
	// déjà sans name_fr) ; le garde-fou documente néanmoins l'intention et protège
	// une future DB legacy où l'inversion romprait la garde tableExists attendue.
	"purge_weapons_name_fr_column": "add_weapon_registry",
	// purge_weapon_families_labels_columns (plan libellés en dur, lot M5 L4) rebuild la
	// table `weapon_families` créée par add_weapon_registry — le créateur DOIT précéder,
	// même raisonnement que purge_weapons_name_fr_column ci-dessus.
	"purge_weapon_families_labels_columns": "add_weapon_registry",
	// metadata_weapon_names_to_translations_v1 (plan i18n 8.4) reconstruit weapon_labels sans la
	// créer : son créateur DOIT précéder, sinon une base neuve garderait le step no-op puis
	// recevrait la table dans l'ancienne forme si le créateur y revenait.
	"metadata_weapon_names_to_translations_v1": "add_weapon_labels",
	// drop_arc_titles (V721-09, 2026-07-25) ne crée pas arc_titles : il la SUPPRIME.
	// Sur une base joueur VIERGE, si le dropper passait avant create_arc_titles_join,
	// le DROP IF EXISTS serait un no-op et la table survivrait au provisioning —
	// exactement ce que la décision produit 2026-07-18 interdit. Créateur AVANT dropper.
	"drop_arc_titles": "create_arc_titles_join",
	// drop_streak_legacy_v1 (2026-11-14) supprime la table streak après la recopie vers streak_history :
	// il DOIT suivre create_streak_history_append_only, qui fait cette recopie.
	"drop_streak_legacy_v1": "create_streak_history_append_only",
	// records_accuracy_to_ratio_v1 (2026-11-14) lit player_records_latest et écrit dans
	// player_records_history : leur créateur et la vue DOIVENT précéder.
	"records_accuracy_to_ratio_v1": "player_records_history_previous_cols_v1",
	// drop_media_files_liked_columns_v1 (2026-08-04) ne crée pas media_files : il en
	// RETIRE liked/liked_at. Le créateur DOIT précéder — sinon, sur DB vierge, le step
	// no-ope (garde tableExists) et les colonnes survivraient au provisioning, ce que
	// le passage du like au par-viewer interdit.
	"drop_media_files_liked_columns_v1": "create_base_shared_social_schema",
	// add_origin_to_media_files_v1 (2026-12-02) ajoute des colonnes à media_files sans la créer : le créateur DOIT
	// précéder, sinon, sur DB vierge, le step no-ope (garde tableExists) et les colonnes manqueraient au provisioning.
	"add_origin_to_media_files_v1": "create_base_shared_social_schema",
	// add_clip_window_to_media_files_v1 (2026-12-13) ajoute des colonnes à media_files sans la créer : même raisonnement.
	"add_clip_window_to_media_files_v1": "create_base_shared_social_schema",
	// add_index_columns_to_media_files_v1 (2027-01-02) ajoute des colonnes à media_files sans la créer : même raisonnement.
	"add_index_columns_to_media_files_v1": "create_base_shared_social_schema",
	// drop_psa_secondary_art_indexes_v1 (2026-09-20) ne crée pas personal_score_awards :
	// il retire ses 3 derniers index. Le créateur DOIT précéder — même raisonnement que
	// drop_arc_titles : un DROP INDEX IF EXISTS joué avant la création de la table serait
	// un no-op, et une DB provisionnée dans cet ordre garderait les index si une autorité
	// venait à les reposer.
	"drop_psa_secondary_art_indexes_v1": "create_personal_score_awards_player_v1",
	// drop_msr_secondary_art_indexes_v1 (2026-09-27, plan backlog lot B3) ne crée pas
	// match_skill_rank : il retire ses 3 index secondaires. Il DOIT suivre le dernier step
	// qui les posait, lusr_chain_rework_v1 (rebuild CTAS qui reposait les 3 index jusqu'au
	// 2026-09-27) — même raisonnement que drop_psa_secondary_art_indexes_v1.
	"drop_msr_secondary_art_indexes_v1": "lusr_chain_rework_v1",
	// drop_player_secondary_art_indexes_v1 (2026-10-09, plan des recommandations, lot C2) ne
	// crée aucune de ses tables : il retire idx_lch_*, idx_pme_match_lookup et idx_pcs_lookup.
	// Il DOIT suivre le dernier step qui en posait un, create_player_csr_snapshots_player_v1
	// (les créateurs de lusr_component_history et la conversion de player_match_enrichment le
	// précèdent aussi dans canonicalOrder).
	"drop_player_secondary_art_indexes_v1": "create_player_csr_snapshots_player_v1",
	// repair_player_append_only_ids_v1 (2026-10-09, lot C4) reconstruit les cinq tables
	// append-only joueur sans en créer aucune : il DOIT suivre leur dernier créateur.
	"repair_player_append_only_ids_v1": "create_player_csr_snapshots_player_v1",
	// shared_purge_composite_vehicle_takes_v1 (2026-10-09, lot C5) reconstruit
	// match_vehicle_takes sans la créer : son créateur DOIT précéder.
	"shared_purge_composite_vehicle_takes_v1": "shared_create_vehicle_takes",
	// purge_sync_meta_legacy_auth_keys_v1 (2026-10-09, lot C7) reconstruit sync_meta sans la
	// créer : la baseline joueur, qui la crée, DOIT précéder.
	"purge_sync_meta_legacy_auth_keys_v1": "create_baseline_player_v1",
	// shared_registry_drop_integrity_columns_v1 (2026-10-15, backlog E5.5) retire les colonnes
	// SANS poser le bit participants : sur un titre qui écrit ce bit, le step title-owned qui le
	// pose dans la MÊME reconstruction DOIT passer avant, sinon les colonnes partiraient seules et
	// le bit exigerait une seconde reconstruction.
	"shared_registry_drop_integrity_columns_v1": "shared_registry_participants_bit_v1",
	// Les deux reconstruisent match_registry sans la créer : son créateur DOIT précéder.
	"shared_registry_participants_bit_v1": "create_base_shared_schema",
	// shared_highlight_events_dedupe_v1 (2026-11-24) reconstruit highlight_events sans la créer : son créateur DOIT précéder.
	"shared_highlight_events_dedupe_v1": "add_highlight_events_autoincrement",
}

// knownPreExistingInversions : inversions DÉJÀ présentes dans canonicalOrder à la
// découverte du garde-fou (2026-06-15), tolérées car PROD-SAFE — sur les DB déjà
// migrées c'est un no-op (schema_migrations name-keyed, les 2 steps sont done) ;
// sur une DB fraîche c'est une convergence sur 2 boots via le backfill non-fatal.
// Les CORRIGER = réordonner canonicalOrder, ce qui rippe
// TestSortByCanonicalIsNoOpOnCurrentRegistry (canonicalOrder == ordre de
// registration) → décision/sign-off dédiée. NE PAS ajouter de NOUVELLE inversion
// ici : toute nouvelle dépendance va dans stepDependencies (→ échec CI).
// CORRIGÉE (Phase 1.5 b27, reorder sous sign-off) : l'unique inversion connue
// (shared_seed_tier_boundaries_v2 → shared_create_skill_v2_tables) a été résolue en
// réordonnant canonicalOrder (créateur avant seed). Sûr car les 2 sont title-owned →
// n'affecte pas l'ordre du registre global (TestSortByCanonicalIsNoOp inchangé). La
// dépendance est maintenant dans stepDependencies (sens correct, vérifié par la partie (1)).
var knownPreExistingInversions = map[string]string{}

func TestCanonicalOrder_DependencyDirection(t *testing.T) {
	last := len(canonicalOrder)

	// (1) Toute dépendance déclarée DOIT respecter créateur-avant-dépendant.
	for dependent, creator := range stepDependencies {
		cr, dr := canonicalRank(creator), canonicalRank(dependent)
		if cr >= last {
			t.Errorf("créateur %q absent de canonicalOrder", creator)
		}
		if dr >= last {
			t.Errorf("dépendant %q absent de canonicalOrder", dependent)
		}
		if cr >= dr {
			t.Errorf("INVERSION de dépendance : créateur %q (pos %d) doit précéder le dépendant %q (pos %d)",
				creator, cr, dependent, dr)
		}
	}

	// (2) Les inversions pré-existantes connues sont documentées, pas masquées :
	//     si l'une est CORRIGÉE (par le reorder sous sign-off), le test le signale
	//     pour qu'on la retire de la liste (garde le filet honnête).
	for dependent, creator := range knownPreExistingInversions {
		cr, dr := canonicalRank(creator), canonicalRank(dependent)
		if cr < dr {
			t.Errorf("l'inversion connue %q→%q est désormais CORRIGÉE (créateur pos %d < dépendant pos %d) — la retirer de knownPreExistingInversions",
				creator, dependent, cr, dr)
		} else {
			t.Logf("inversion pré-existante TOLÉRÉE (prod-safe ; fix = reorder sous sign-off) : dépendant %q (pos %d) avant son créateur %q (pos %d)",
				dependent, dr, creator, cr)
		}
	}
}
