// Package weapons porte le RÉFÉRENTIEL D'ARMES de metadata.duckdb : schéma,
// données de seed et réconciliation de boot (weapon_families / weapons /
// weapon_ids / weapon_labels / weapon_name_labels).
//
// Emplacement (2026-08-04) : ce référentiel vivait dans
// internal/games/halo_infinite/migrations/ alors qu'il sert AU-DELÀ des
// migrations Infinite — Halo 5 seede les mêmes tables
// (halo_5/migrations/metadata.go), cmd/server le réconcilie à CHAQUE boot pour
// tous les titres, weapon_name_labels n'a jamais eu de step versionné, et
// platform/duckdb/weapon_resolver.go en est le lecteur. Ce n'est donc pas une
// migration one-shot mais un référentiel cross-titre : il vit ici, et
// internal/games/*/migrations ne garde que l'enregistrement versionné du premier
// passage (steps qui délèguent à ApplyLabels / ApplyRegistry).
//
// Registre d'armes canonique = passage PRINCIPAL de la résolution d'arme. 3 tables référentielles dans metadata.duckdb :
//   - weapons          : 1 ligne par arme par titre (class/role/family/faction/damage_type + extra JSON).
//   - weapon_ids       : N ids par arme (filmshell/stock_id/module…) → un id résout vers UN weapon_key.
//   - weapon_families  : whitelist référentielle des clés de famille cross-titre (plus
//     de libellé EN/FR ici depuis le 2026-09-08 — colonnes name_en/name_fr jamais lues,
//     purgées par purge_weapon_families_labels_columns, plan libellés en dur lot M5 L4).
//
// Choix de schéma (décision 2026-06-23) : PK simple + INSERT OR IGNORE, comme
// labels.go / career_ranks / mode_name_tr. C'est un référentiel STATIQUE
// seedé au boot (zéro writer concurrent, zéro UPDATE per-match) → hors périmètre
// du bug ART #23645, donc pas d'append-only `_latest`. L'extensibilité (TTK & co
// « un jour ») passe par la colonne `extra` JSON, pas par une nouvelle génération.
//
// Seed = table §6 du plan, VÉRIFIÉE halopedia.org + wiki.halo.fr. Les filmshell
// ids Infinite proviennent de labels.go (suffixe 42c9679f = vraie arme) ;
// les stock_ids H5 du catalogue officiel weapon_labels metadata H5 (peuplé par
// cmd/h5-metadata-fetch), figés ici (Halo 5 gelé). Plusieurs ids/arme = variantes/
// skins (Halo 2 BR, SPNKr, Retro Beam, Flagnum…) qui résolvent vers l'arme canonique.
package weapons

import (
	"database/sql"
	"fmt"
	"log/slog"
	"strconv"

	"levelup/go-api/internal/migration"

	"github.com/JGtm/halo-infinite-film-decoder/filmshell"
)

// ReconcileRegistry ré-applique le seed du registre d'armes canonique
// (weapon_families/weapons/weapon_ids) de façon idempotente à CHAQUE boot, sur la
// metadata.duckdb du titre `titleSlug`. Cross-titre par conception (le seed contient
// les lignes de tous les titres, chaque metadata en reçoit une copie complète ;
// resolveWeaponMeta filtre ensuite par wi.title_slug).
//
// Motif : le runner de migrations saute tout step déjà « done » (registry.go). Les
// lignes ajoutées au seed APRÈS la 1re application de add_weapon_registry (buckets
// non-combat H5 : h5_unattributed « Spartan » 3168248199, h5_frag_grenade,
// véhicules/tourelles…) ne sont donc JAMAIS insérées sur une DB prod déjà migrée →
// resolveWeaponMeta ne matche pas → class/role vides → filtre non-combat inerte + nom
// FR frag grenade manquant. Rejouer le seed à chaque boot referme ce trou et
// auto-guérit tout ajout futur (aucun nouveau step à versionner).
//
// Sûreté : le seed est INSERT OR IGNORE + CREATE TABLE IF NOT EXISTS (référentiel
// STATIQUE, PK simple, zéro writer concurrent, hors périmètre du bug ART #23645 —
// décision 2026-06-23). Le rejouer n'insère QUE les lignes manquantes : aucune
// écriture destructive, aucun UPDATE. Retourne le nombre de lignes nouvellement
// insérées (delta pré/post seed) pour la télémétrie de boot.
func ReconcileRegistry(db *sql.DB, titleSlug string) (int, error) {
	if db == nil {
		return 0, nil
	}
	before := countWeaponRegistryRows(db) // tolérant : 0 si tables absentes (DB vierge)
	if err := ApplyRegistry(db); err != nil {
		return 0, fmt.Errorf("reconcile weapon_registry: %w", err)
	}
	reconciled := countWeaponRegistryRows(db) - before
	if reconciled < 0 {
		reconciled = 0
	}
	slog.InfoContext(migration.BootCtx(), "weapon_registry reconciled",
		"title", titleSlug, "rows_inserted", reconciled)
	return reconciled, nil
}

// countWeaponRegistryRows somme les lignes des 3 tables du registre. Tolérant : une
// table absente (DB vierge, pré-seed) compte pour 0 — le delta post-seed reste exact
// (full seed sur DB vierge, 0 sur DB déjà complète, N sur DB partielle prod).
func countWeaponRegistryRows(db *sql.DB) int {
	total := 0
	for _, tbl := range []string{"weapon_families", "weapons", "weapon_ids"} {
		var n int
		if err := db.QueryRowContext(migration.BootCtx(), "SELECT COUNT(*) FROM "+tbl).Scan(&n); err == nil {
			total += n
		}
	}
	return total
}

// weaponFamilyRow — clé de famille cross-titre. Ne porte plus de libellé EN/FR
// (retiré le 2026-09-08, plan libellés en dur lot M5 L4, migration
// purge_weapon_families_labels_columns) : ces libellés n'avaient AUCUN lecteur
// (ni Go, ni web — le sunburst « Frags par arme »
// n'affiche que les niveaux classe/rôle, cf. apps/web/src/lib/i18n/manifests/frags.toml,
// jamais le niveau famille) — 0 code mort plutôt qu'une migration vers un TOML qui
// aurait recopié du contenu mort. family_key reste la donnée référentielle utile
// (whitelist jointe depuis weapons.family_key).
type weaponFamilyRow struct{ key string }

// weaponRow — class = manipulation (poing/épaule/lourde/mêlée/grenade) ;
// role = fonction de combat (automatic/precision/sniper/shotgun/sidearm/power/
// special/melee/grenade) ; family = identité précise cross-titre.
//
// V72-06 : plus de name_fr ici. Le registre ne porte QUE les dimensions ; le nom
// d'affichage (en/fr) est la source unique keyée par weapon_key dans
// config/titles/{slug}/mappings/weapon_names.toml (→ table weapon_name_labels).
// `name` reste l'identité EN canonique de l'arme (dimension), pas un libellé affiché.
type weaponRow struct {
	key, title, name, class, role, family, faction, damage, manufacturer string
}

// weaponNumericID — id numérique d'une arme (filmshell Infinite OU stock_id H5).
// uint64 littéral (bit63 possible côté filmshell) formaté en décimal string à
// l'insertion (id_value = VARCHAR).
type weaponNumericID struct {
	key string
	id  uint64
}

const (
	titleHINF = "halo_infinite"
	titleH5   = "halo_5"
)

// Valeurs de dimension réutilisées ≥4 fois dans le registre (goconst). class =
// manipulation, role = fonction, faction = origine de conception, damage = type de
// dégât. clsSidearm/clsGrenade/clsMelee servent à la fois de class ET de role.
const (
	clsShoulder = "shoulder"
	clsHeavy    = "heavy"
	clsSidearm  = "sidearm"
	clsGrenade  = "grenade"
	clsMelee    = "melee"
	// clsEquipment / clsEnvironmental : buckets HORS ARSENAL (lot 2026-08-29). Comme
	// clsSidearm/clsGrenade/clsMelee, ils servent a la fois de class, de role ET de
	// family — ces sources n'ont pas de fonction de combat a ventiler.
	clsEquipment     = "equipment"
	clsEnvironmental = "environmental"
	// clsVehicle / clsTurret : mêmes buckets, côté engins. Les familles existent depuis
	// le classement hors-arsenal Halo 5 du 2026-07-17 ; Halo Infinite les rejoint le
	// 2026-09-01 (étape A6). Comme les précédents, ils servent de class, de role ET de
	// family — un châssis n'a pas de fonction de combat à ventiler.
	clsVehicle = "vehicle"
	clsTurret  = "turret"
	// clsUnattributed / clsOther : buckets fourre-tout (non résolus / résidus REQ H5).
	// Mêmes conventions que ci-dessus : class == role == family.
	clsUnattributed = "unattributed"
	clsOther        = "other"

	roleAuto      = "automatic"
	rolePrecision = "precision"
	roleSniper    = "sniper"
	rolePower     = "power"
	roleSpecial   = "special"
	// roleShotgun sert à la fois de role et de family (comme clsSidearm/clsGrenade/
	// clsMelee ci-dessus) : un fusil à pompe n'a pas de sous-famille plus fine.
	roleShotgun = "shotgun"

	// famRocketLauncher : family réutilisée ≥4 fois (goconst) — role reste rolePower,
	// seule la family est partagée entre les lance-roquettes Infinite et H5.
	famRocketLauncher = "rocket_launcher"

	facHuman      = "human"
	facCovenant   = "covenant"
	facBanished   = "banished"
	facForerunner = "forerunner"

	dmgBallistic = "ballistic"
	dmgExplosive = "explosive"
	dmgPlasma    = "plasma"
	dmgHardlight = "hardlight"
	dmgSpike     = "spike"
)

// Fabricants d'armes réutilisés ≥4 fois (goconst).
const (
	mfrMisriah   = "Misriah Armory"
	mfrLodam     = "Lodam Armory"
	mfrFerrarius = "Ferrarius Assembler Vats"
	mfrQikost    = "Merchants of Qikost"
)

// Clés d'armes partagées entre le registre de dimensions (weaponRegistryWeapons) et
// les tables d'ids numériques (filmshell/stock_id) — la constante évite la dérive de
// frappe entre les deux tables. nameM41SPNKr : nom canonique partagé avec labels.go.
const (
	keyHinfBandit        = "hinf_bandit"
	keyHinfGravityHammer = "hinf_gravity_hammer"
	keyHinfShockRifle    = "hinf_shock_rifle"
	keyHinfEnergySword   = "hinf_energy_sword"
	keyHinfUnarmed       = "hinf_unarmed"
	keyHinfCoilKinetic   = "hinf_coil_kinetic"
	keyH5Magnum          = "h5_magnum"
	keyH5OtherUGC        = "h5_other_ugc"
	nameM41SPNKr         = "M41 SPNKr"
)

// ApplyRegistry crée les 3 tables et seede familles + armes + ids Infinite.
// Idempotent (CREATE IF NOT EXISTS + INSERT OR IGNORE) : sert à la fois de step de
// migration (add_weapon_registry) et de CHEMIN DE RÉCONCILIATION au boot via
// ReconcileRegistry. Hors surface ART (tables PK-only, aucun index secondaire,
// aucun UPDATE/DELETE per-row).
func ApplyRegistry(db *sql.DB) error {
	if err := migration.ExecScript(db, `
		CREATE TABLE IF NOT EXISTS weapon_families (
			family_key VARCHAR PRIMARY KEY
		);
		CREATE TABLE IF NOT EXISTS weapons (
			weapon_key   VARCHAR NOT NULL,
			title_slug   VARCHAR NOT NULL,
			name         VARCHAR NOT NULL,
			class        VARCHAR,
			role         VARCHAR,
			family_key   VARCHAR,
			faction      VARCHAR,
			damage_type  VARCHAR,
			manufacturer VARCHAR,
			extra        JSON,
			PRIMARY KEY (title_slug, weapon_key)
		);
		CREATE TABLE IF NOT EXISTS weapon_ids (
			title_slug VARCHAR NOT NULL,
			id_kind    VARCHAR NOT NULL,
			id_value   VARCHAR NOT NULL,
			weapon_key VARCHAR NOT NULL,
			PRIMARY KEY (title_slug, id_kind, id_value)
		);
	`); err != nil {
		return err
	}
	// V72-06 : la colonne name_fr « inventée » du registre a été retirée du schéma
	// (CREATE ci-dessus) et de tout le code de lecture (duckdb/weapon_resolver.go ;
	// l'ex-package internal/games/weaponregistry, jamais câblé en prod, a été
	// supprimé le 2026-07-25) — le nom d'affichage vient désormais de
	// weapon_name_labels, keyé par weapon_key. Sur une metadata.duckdb prod DÉJÀ
	// migrée, la colonne subsistait (inerte, jamais lue) : on ne la DROP PAS ici
	// car DuckDB refuse ALTER DROP COLUMN tant qu'un index (ici la PK ART
	// title_slug+weapon_key) existe → risque d'abort au boot. Purge = migration
	// dédiée (rebuild CTAS-swap), V721-05.1 :
	// internal/migration/steps_metadata_purge_weapons_name_fr.go
	// (purge_weapons_name_fr_column, ordonnée après add_weapon_registry dans
	// canonicalOrder — cf. order_dependency_test.go).
	if err := seedWeaponFamilies(db); err != nil {
		return err
	}
	if err := seedWeapons(db); err != nil {
		return err
	}
	if err := seedWeaponFilmshellIDs(db); err != nil {
		return err
	}
	return seedWeaponStockIDs(db)
}

func seedWeaponFamilies(db *sql.DB) error {
	const q = `INSERT OR IGNORE INTO weapon_families (family_key) VALUES (?)`
	for _, f := range weaponRegistryFamilies {
		if _, err := db.ExecContext(migration.BootCtx(), q, f.key); err != nil {
			return err
		}
	}
	return nil
}

func seedWeapons(db *sql.DB) error {
	const q = `INSERT OR IGNORE INTO weapons
		(weapon_key, title_slug, name, class, role, family_key, faction, damage_type, manufacturer)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	for _, w := range weaponRegistryWeapons {
		if _, err := db.ExecContext(migration.BootCtx(), q,
			w.key, w.title, w.name, w.class, w.role, w.family, w.faction, w.damage, w.manufacturer); err != nil {
			return err
		}
	}
	return nil
}

// FilmshellWeaponKeysByFamily rend l'index `famille d'arme (high-32) -> weapon_key` des
// identifiants filmshell d'Halo Infinite.
//
// POURQUOI EXPORTÉ. Le rejeu 2D décode des FAMILLES d'arme (les 32 bits hauts du
// weapon-id) et doit les nommer depuis `weapon_names.toml`, qui est keyé par weapon_key.
// Ce lien n'existe qu'ici, dans le registre qui seede `weapon_ids` — le recopier
// ailleurs en ferait une seconde source d'identités d'armes, exactement ce que le
// registre a supprimé (V72-06 : trois catalogues qui se marchaient dessus).
//
// PLUSIEURS IDS PEUVENT PARTAGER UNE FAMILLE (variantes Ranked, skins) : ils résolvent
// alors vers le même weapon_key, ce qui est la définition même de la famille. Si deux
// weapon_keys se disputaient une famille, le premier du registre gagne — cas non observé,
// et le garde-rail `TestFamillesDArmeSansCollision` échoue s'il apparaît.
func FilmshellWeaponKeysByFamily() map[uint32]string {
	out := make(map[uint32]string, len(weaponRegistryInfiniteFilmshell))
	for _, f := range weaponRegistryInfiniteFilmshell {
		high := uint32(f.id >> 32)
		if _, seen := out[high]; seen {
			continue
		}
		out[high] = f.key
	}
	return out
}

// RolesByKey rend l'index `weapon_key -> role` (fonction de combat : automatic, precision,
// sniper, power, special, shotgun, sidearm, melee, grenade...) du registre canonique.
//
// POURQUOI EXPORTÉ (lot armes au sol, 2026-09-10). Le rejeu 2D publie déjà `WeaponLabel.Key`
// à la requête (`resolveWeaponLabels`, depuis `cat.Keys[family]`, lui-même construit sur
// `FilmshellWeaponKeysByFamily`) : le filtre « armes spéciales » (rôles sniper/power/special)
// a besoin du MÊME weapon_key pour
// trouver le rôle, SANS seconde jointure ni recuisson — c'est la donnée déjà en mémoire du
// registre statique, jamais une lecture de metadata.duckdb.
//
// STATIQUE ET IN-PROCESS, COMME `FilmshellWeaponKeysByFamily` : aucune ouverture de base, le
// registre est un slice Go seedé au build. Chaque weapon_key est unique CROSS-TITRE (préfixé
// `hinf_`/`h5_`), donc aucune collision possible entre deux armes de titres différents.
func RolesByKey() map[string]string {
	out := make(map[string]string, len(weaponRegistryWeapons))
	for _, w := range weaponRegistryWeapons {
		out[w.key] = w.role
	}
	return out
}

// ClassesByKey rend l'index `weapon_key -> class` (axe de MANIPULATION : shoulder,
// heavy, sidearm, melee, grenade, equipment, vehicle...) du registre canonique.
//
// POURQUOI EXPORTÉ (lot « formes retenues » de l'Escouade, 2026-09-13). Le bloc
// « contrôle des armes spéciales » range les socles en trois familles produit — armes
// lourdes, armes de précision, autres socles. Ces deux dimensions EXISTENT déjà ici
// (class et role) : les redéclarer dans un TOML de titre ferait une SECONDE source
// d'identité d'arme, exactement ce que le registre a supprimé (V72-06). Le jumeau de
// [RolesByKey], même contrat : statique, in-process, aucune ouverture de base.
func ClassesByKey() map[string]string {
	out := make(map[string]string, len(weaponRegistryWeapons))
	for _, w := range weaponRegistryWeapons {
		out[w.key] = w.class
	}
	return out
}

func seedWeaponFilmshellIDs(db *sql.DB) error {
	const q = `INSERT OR IGNORE INTO weapon_ids (title_slug, id_kind, id_value, weapon_key) VALUES (?, 'filmshell', ?, ?)`
	for _, f := range weaponRegistryInfiniteFilmshell {
		idValue := strconv.FormatUint(f.id, 10)
		if _, err := db.ExecContext(migration.BootCtx(), q, titleHINF, idValue, f.key); err != nil {
			return err
		}
	}
	return nil
}

func seedWeaponStockIDs(db *sql.DB) error {
	const q = `INSERT OR IGNORE INTO weapon_ids (title_slug, id_kind, id_value, weapon_key) VALUES (?, 'stock_id', ?, ?)`
	for _, s := range weaponRegistryH5Stock {
		idValue := strconv.FormatUint(s.id, 10)
		if _, err := db.ExecContext(migration.BootCtx(), q, titleH5, idValue, s.key); err != nil {
			return err
		}
	}
	return nil
}

// weaponRegistryFamilies — référentiel des familles cross-titre (union HINF + H5, §6.3).
var weaponRegistryFamilies = []weaponFamilyRow{
	{"battle_rifle"},
	{"dmr"},
	{"stalker_rifle"},
	{"assault_rifle"},
	{"smg"},
	{"commando"},
	{"sniper_rifle"},
	{roleShotgun},
	{"hydra"},
	{famRocketLauncher},
	{"magnum"},
	{"plasma_pistol"},
	{"needler"},
	{"sentinel_beam"},
	{"energy_sword"},
	{"gravity_hammer"},
	{"skewer"},
	{"cindershot"},
	{"heatwave"},
	{"ravager"},
	{"shock_rifle"},
	{"disruptor"},
	{"mangler"},
	{"mutilator"}, // pose le 2026-09-10 avec `hinf_mutilator`
	{"pulse_carbine"},
	{"carbine"},
	{"frag_grenade"},
	{"plasma_grenade"},
	{"dynamo_grenade"},
	{"spike_grenade"}, // pose le 2026-12-10 avec `hinf_spike_grenade`
	{"splinter_grenade"},
	{"grenade_launcher"},
	{"railgun"},
	{"saw"},
	{"spartan_laser"},
	{"plasma_rifle"},
	{"fuel_rod"},
	{"storm_rifle"},
	{"beam_rifle"},
	{"plasma_caster"},
	{"light_rifle"},
	{"binary_rifle"},
	{"boltshot"},
	{"incineration_cannon"},
	{"suppressor"},
	{"scattershot"},
	// Long-tail H5 (frags v_weapon_kills réels) : armes de mêlée d'objectif / REQ.
	{"golf_club"},
	{"oddball"},
	// mains nues : posee le 2026-09-24 avec `hinf_unarmed` (retours du rejeu, lot M6.3).
	{"unarmed"},
	// Hors-arsenal H5 (frags non-combat classés 2026-07-17) : familles neutres par
	// catégorie (véhicule/tourelle/environnement/non-attribué/autres). Réceptacle
	// pour le donut « Frags par type d'arme » ; exclues de l'insight coach côté web.
	{clsVehicle},
	{clsTurret},
	{clsEnvironmental},
	// equipment : ajoutée le 2026-08-29 avec le répulseur (lot « kills hors arme à feu »).
	// Halo Infinite, contrairement aux cinq familles ci-dessus qui sont H5-only.
	{clsEquipment},
	{clsUnattributed},
	{clsOther},
}

// weaponRegistryWeapons — 84 entrées : 29 Infinite (§6.1) + 55 Halo 5 (§6.2 :
// 35 arsenal + 5 long-tail grenades/mêlée + 20 hors-arsenal non-combat classés
// 2026-07-17), vérifiées halopedia.org + wiki.halo.fr. faction = ORIGINE de
// conception (pas le porteur ; vide pour les buckets non-combat).
var weaponRegistryWeapons = []weaponRow{
	// Colonnes : key, title, name, class, role, family, faction, damage, manufacturer.
	// (name_fr retiré V72-06 — noms d'affichage dans weapon_names.toml, keyés weapon_key.)
	// ── Halo Infinite (§6.1) ──
	{"hinf_br75", titleHINF, "BR75", clsShoulder, rolePrecision, "battle_rifle", facHuman, dmgBallistic, mfrMisriah},
	{keyHinfBandit, titleHINF, "M392 Bandit", clsShoulder, rolePrecision, "dmr", facHuman, dmgBallistic, "Sevine Arms"},
	{"hinf_ma40_ar", titleHINF, "MA40 AR", clsShoulder, roleAuto, "assault_rifle", facHuman, dmgBallistic, mfrMisriah},
	{"hinf_ma5k_avenger", titleHINF, "MA5K Avenger", clsShoulder, roleAuto, "smg", facHuman, dmgBallistic, mfrMisriah},
	{"hinf_vk78_commando", titleHINF, "VK78 Commando", clsShoulder, roleAuto, "commando", facHuman, dmgBallistic, "Vakara GesmbH"},
	{"hinf_s7_sniper", titleHINF, "S7 Sniper", clsHeavy, roleSniper, "sniper_rifle", facHuman, dmgBallistic, mfrMisriah},
	{"hinf_cqs48_bulldog", titleHINF, "CQS48 Bulldog", clsShoulder, "shotgun", "shotgun", facHuman, dmgBallistic, mfrMisriah},
	{"hinf_hydra", titleHINF, "MLRS-2 Hydra", clsHeavy, rolePower, "hydra", facHuman, dmgExplosive, "Chalybs Defense Solutions"},
	{"hinf_m41_spnkr", titleHINF, nameM41SPNKr, clsHeavy, rolePower, "rocket_launcher", facHuman, dmgExplosive, mfrMisriah},
	// manufacturer "modified" (pas "modifié") depuis le 2026-09-08 (lot M5 L4) : ce champ
	// n'a AUCUN lecteur (vérifié par grep sur le module ET le web — colonne `manufacturer`
	// jamais sélectionnée hors seed), donc pas un libellé affiché ; le mot FR isolé était
	// simplement incohérent avec le reste du champ (EN partout ailleurs).
	{"hinf_fuel_rod_spnkr", titleHINF, "Fuel Rod SPNKr", clsHeavy, rolePower, "rocket_launcher", facBanished, dmgExplosive, "Banished (SPNKr modified)"},
	{"hinf_sidekick", titleHINF, "Mk50 Sidekick", clsSidearm, clsSidearm, "magnum", facHuman, dmgBallistic, "Emerson Tactical Systems"},
	{"hinf_plasma_pistol", titleHINF, "Plasma Pistol", clsSidearm, clsSidearm, "plasma_pistol", facCovenant, dmgPlasma, "Iruiru Armory"},
	{"hinf_needler", titleHINF, "Needler", clsShoulder, roleSpecial, "needler", facCovenant, dmgSpike, mfrLodam},
	{"hinf_sentinel_beam", titleHINF, "Sentinel Beam", clsHeavy, roleSpecial, "sentinel_beam", facForerunner, dmgHardlight, mfrFerrarius},
	// ÉPÉE ET MARTEAU : ARMES LOURDES, PAS MÊLÉE — reclassés le 2026-09-01 (décision de
	// l'utilisateur, étape A6.8). Ils étaient `melee`, ce qui les faisait écarter par le
	// lecteur : sous D4, le TOTAL de la classe mêlée vient du compteur API, autoritatif.
	// Or CE COMPTEUR NE LES COMPTE PAS, et c'est mesuré : sur 200 matchs,
	// `match_participants.melee_kills` vaut 1 717 quand l'épée et le marteau pèsent 2 514
	// à eux deux. Corpus entier : marteau 6 727, épée 3 014 — 9 741 frags qui tombaient
	// dans « Non attribué » sans que personne ne les serve. Le registre conflatait l'arme
	// de corps à corps et la mécanique de corps à corps ; le jeu, lui, ne les confond pas.
	// AUCUN double comptage possible : l'écart est mesuré, pas supposé.
	{keyHinfEnergySword, titleHINF, "Energy Sword", clsHeavy, rolePower, "energy_sword", facCovenant, dmgPlasma, mfrQikost},
	{keyHinfGravityHammer, titleHINF, "Gravity Hammer", clsHeavy, rolePower, "gravity_hammer", facCovenant, "gravitic", "Sacred Promissory"},
	{"hinf_skewer", titleHINF, "Skewer", clsHeavy, rolePower, "skewer", facBanished, dmgSpike, "Flaktura Workshop"},
	{"hinf_cindershot", titleHINF, "Cindershot", clsHeavy, rolePower, "cindershot", facForerunner, dmgHardlight, mfrFerrarius},
	{"hinf_heatwave", titleHINF, "Heatwave", clsHeavy, "shotgun", "heatwave", facForerunner, dmgHardlight, mfrFerrarius},
	{"hinf_ravager", titleHINF, "Ravager", clsShoulder, roleAuto, "ravager", facBanished, dmgPlasma, "Veporokk Workshop"},
	{keyHinfShockRifle, titleHINF, "Shock Rifle", clsHeavy, roleSniper, "shock_rifle", facBanished, "shock", "Sicatt Workshop"},
	{"hinf_disruptor", titleHINF, "Disruptor", clsSidearm, clsSidearm, "disruptor", facBanished, "shock", "Sicatt Workshop"},
	{"hinf_mangler", titleHINF, "Mangler", clsSidearm, clsSidearm, "mangler", facBanished, dmgSpike, "Ukala Workshop"},
	// Mutilator — pose le 2026-09-10. Elle TUE 1262 fois au corpus (vue
	// `match_kill_events_latest`, tags 15dcdfe3 / b258262f / 01bc8b0b) et servait deja son
	// icone (`NOM Mutilator -> killfeed-81`), mais n avait AUCUNE entree ici : ses frags
	// n apparaissaient sur aucune ligne de statistiques d arme. Meme famille de defaut que
	// `hinf_warthog` ci-dessous, en plus simple — aucune ambiguite, juste une entree jamais
	// posee.
	//
	// CE QUI EST MESURE ET CE QUI EST DEDUIT, la distinction compte : le nom EN vient de
	// `labels.tsv` et de la passe humaine de l atlas (index 37 des atlas d armes, 81 du kill
	// feed), donc il est mesure. La classe `shoulder` et le role `shotgun` sont DEDUITS de sa
	// presence dans les atlas d ARMES et de son emploi au contact — a corriger si une source
	// dit mieux. Type de degat et fabricant laisses VIDES a dessein plutot que devines.
	{"hinf_mutilator", titleHINF, "Mutilator", clsShoulder, roleShotgun, "mutilator", facBanished, "", ""},
	{"hinf_pulse_carbine", titleHINF, "Pulse Carbine", clsShoulder, roleAuto, "pulse_carbine", facCovenant, dmgPlasma, mfrLodam},
	{"hinf_stalker_rifle", titleHINF, "Stalker Rifle", clsShoulder, rolePrecision, "stalker_rifle", facCovenant, dmgPlasma, mfrQikost},
	{"hinf_vestige_carbine", titleHINF, "Vestige Carbine", clsShoulder, rolePrecision, "carbine", facCovenant, dmgPlasma, "Sangheili"},
	{"hinf_frag_grenade", titleHINF, "Frag Grenade", clsGrenade, clsGrenade, "frag_grenade", facHuman, dmgExplosive, mfrMisriah},
	{"hinf_plasma_grenade", titleHINF, "Plasma Grenade", clsGrenade, clsGrenade, "plasma_grenade", facCovenant, dmgPlasma, ""},
	{"hinf_dynamo_grenade", titleHINF, "Dynamo Grenade", clsGrenade, clsGrenade, "dynamo_grenade", facBanished, "shock", ""},
	// Grenade à pointes : clé du pont killicon (GGGL entrée 3, vignette 49 nommée `spike_grenade`), sans identifiant de
	// film mesuré. Type de dégât et fabricant laissés vides à dessein plutôt que devinés.
	{"hinf_spike_grenade", titleHINF, "Spike Grenade", clsGrenade, clsGrenade, "spike_grenade", facBanished, "", ""},
	// ── Halo Infinite HORS ARSENAL (lot « kills hors arme à feu », 2026-08-29) ──
	// Ces six entrées ne sont PAS des armes de l'arsenal : ce sont les sources de dégât
	// LÉTALES que l'attribution arme-à-feu ne peut pas voir (elle repose sur les records
	// de dégât `0xd2` du tireur, qu'aucune d'elles n'émet). Leurs kills tombaient donc
	// dans « Non attribué ». Elles n'ont ni faction ni fabricant (`""`) et — c'est le
	// point qui les distingue de toutes les autres lignes — AUCUN id numérique dans
	// weapon_ids : elles ne se résolvent pas par `weapon_id` mais par le pont
	// `killicon` (source de dégât `jpt!` → weapon_key), cf. film/killicon/data/rules.tsv.
	//
	// Volumétrie mesurée le 2026-08-29 sur la base de production (1 365 matchs décodés,
	// 74 569 sources de dégât mesurées) : bobines 547 kills, chute/environnement 403,
	// répulseur 1. Le répulseur porte sa propre classe `equipment` MALGRÉ ce volume de 1
	// (décision D1 du plan, confirmée par l'utilisateur) : la classe ne coûte que cette
	// ligne, un sunburst n'affiche pas une classe vide, et le jour où le geste devient
	// courant il est compté sans code neuf.
	{"hinf_repulsor", titleHINF, "Repulsor", clsEquipment, clsEquipment, clsEquipment, "", "", ""},
	// Les quatre bobines : le film ne dit PAS quel modèle de bidon a explosé, il dit le
	// TYPE D'ÉNERGIE (la racine de banque sonore). C'est donc l'énergie qui nomme, et
	// c'est aussi ce que fait le kill feed du jeu — quatre vignettes distinctes.
	{keyHinfCoilKinetic, titleHINF, "UNSC Fusion Coil", clsEnvironmental, clsEnvironmental, clsEnvironmental, "", dmgExplosive, ""},
	{"hinf_coil_plasma", titleHINF, "Plasma Coil", clsEnvironmental, clsEnvironmental, clsEnvironmental, "", dmgPlasma, ""},
	{"hinf_coil_shock", titleHINF, "Shock Coil", clsEnvironmental, clsEnvironmental, clsEnvironmental, "", "shock", ""},
	{"hinf_coil_hardlight", titleHINF, "Blast Coil", clsEnvironmental, clsEnvironmental, clsEnvironmental, "", "hardlight", ""},
	// Chute et environnement : les 9 tags `DEGAT_GLOBAL` sont indiscernables entre eux
	// (tous « glda/matg : chute, environnement »). Une seule entrée, donc, et AUCUNE
	// vignette — l'atlas a bien `killfeed-52 Fall` et `killfeed-55 environment`, mais
	// choisir l'une des deux pour les neuf tags mettrait une icône fausse sur la moitié
	// des cas. Une icône absente est un repli, une icône fausse est un mensonge.
	{keyHinfEnvironment, titleHINF, "Environment", clsEnvironmental, clsEnvironmental, clsEnvironmental, "", "", ""},
	// MAINS NUES (retours du rejeu, lot M6.3, 2026-09-24) : l objet que le jeu remet a chaque
	// bipede au debut de chaque vie (`filmshell.UnarmedFamily`, `WeaponTags.unarmed` du Lua
	// global). Classe et role `melee` : sans arme, le joueur n a que le corps a corps. Il n est
	// JAMAIS une dotation affichee ni un ramassage (regle `filmshell.IsUnarmedFamily`) ; il est
	// nomme pour le cas « quasi impossible » d un joueur qui le TIENT en cours de partie.
	{keyHinfUnarmed, titleHINF, "Unarmed", clsMelee, clsMelee, "unarmed", "", "", ""},
	// ── Halo Infinite VÉHICULES ET TOURELLES (étape A6, 2026-09-01) ──
	//
	// MÊME RECETTE que les six entrées hors arsenal ci-dessus, et pour la même raison :
	// ces sources n'émettent aucun record de dégât `0xd2`, donc AUCUN identifiant
	// numérique (`weapon_ids`) — elles se résolvent par le pont `killicon` (source de
	// dégât `jpt!` → weapon_key). C'est cette absence d'id qui garantit STRUCTURELLEMENT
	// le non-double-comptage (garde-rail off_arsenal_guard_test.go).
	//
	// Le trou qu'elles comblent était chiffré : 1 441 morts de classe VEHICULE tombaient
	// dans « Non attribué » alors que le rejeu 2D savait déjà les nommer — le kill feed
	// affichait l'icône du Ghost et le graphe disait « Non attribué » du même kill
	// (décision D13 du plan, mesure du 2026-09-01).
	//
	// LIBELLÉS ARRÊTÉS PAR L'UTILISATEUR (D14) : les noms de véhicules gardent l'anglais,
	// à trois exceptions (Apparition, Warthog lance-roquettes, Pélican) ; les tourelles
	// sont des DESCRIPTIONS et non des noms propres, donc traduites. Les libellés
	// affichés vivent dans weapon_names.toml — ici, `name` est l'identité EN canonique.
	{"hinf_ghost", titleHINF, "Ghost", clsVehicle, clsVehicle, clsVehicle, facBanished, "", ""},
	{"hinf_banshee", titleHINF, "Banshee", clsVehicle, clsVehicle, clsVehicle, facBanished, "", ""},
	{"hinf_wraith", titleHINF, "Wraith", clsVehicle, clsVehicle, clsVehicle, facBanished, "", ""},
	{"hinf_phantom", titleHINF, "Phantom", clsVehicle, clsVehicle, clsVehicle, facBanished, "", ""},
	{"hinf_chopper", titleHINF, "Chopper", clsVehicle, clsVehicle, clsVehicle, facBanished, "", ""},
	{"hinf_wasp", titleHINF, "Wasp", clsVehicle, clsVehicle, clsVehicle, facHuman, "", ""},
	{"hinf_scorpion", titleHINF, "Scorpion", clsVehicle, clsVehicle, clsVehicle, facHuman, "", ""},
	{"hinf_rockethog", titleHINF, "Rockethog", clsVehicle, clsVehicle, clsVehicle, facHuman, "", ""},
	// Warthog a MITRAILLEUSE (LAAG). Pose le 2026-09-10 : sans cette entree, les 173 frags
	// du `vehi dd7f9102` retomberaient sur `hinf_turret_machinegun` — la tourelle FIXE de
	// carte, qui n en compte que 11. La cle nomme le PORTEUR, pas l arme : c est ce que le
	// kill feed du jeu affiche, et ce que `film/killicon` sait maintenant resoudre.
	{"hinf_warthog", titleHINF, "Warthog", clsVehicle, clsVehicle, clsVehicle, facHuman, "", ""},
	// Gungoose — le Mongoose arme de canons jumeles. Pose le 2026-09-10 avec la meme voie que
	// le Warthog. Particularite : ses 62 frags n avaient AUCUNE ligne de statistiques
	// jusqu ici (aucune banque sonore, donc aucune regle, donc aucune weapon_key) ; ils
	// tombaient dans « Non attribue ». Ici on ne repare donc pas une mesure fausse, on en
	// cree une qui n existait pas.
	{"hinf_gungoose", titleHINF, "Gungoose", clsVehicle, clsVehicle, clsVehicle, facHuman, "", ""},
	{"hinf_pelican", titleHINF, "Pelican", clsVehicle, clsVehicle, clsVehicle, facHuman, "", ""},
	{"hinf_falcon_lmg", titleHINF, "Falcon LMG turret", clsTurret, clsTurret, clsTurret, facHuman, "", ""},
	{"hinf_falcon_gl", titleHINF, "Falcon grenade launcher", clsTurret, clsTurret, clsTurret, facHuman, "", ""},
	{"hinf_turret_machinegun", titleHINF, "Machine gun turret", clsTurret, clsTurret, clsTurret, facHuman, "", ""},
	{"hinf_turret_plasma", titleHINF, "Plasma cannon", clsTurret, clsTurret, clsTurret, facBanished, "", ""},
	{"hinf_turret_shade", titleHINF, "Shade turret", clsTurret, clsTurret, clsTurret, facBanished, "", ""},
	// ── Halo 5: Guardians (§6.2) ──
	{"h5_assault_rifle", titleH5, "Assault Rifle (MA5D)", clsShoulder, roleAuto, "assault_rifle", facHuman, dmgBallistic, mfrMisriah},
	{"h5_battle_rifle", titleH5, "Battle Rifle (BR55HB)", clsShoulder, rolePrecision, "battle_rifle", facHuman, dmgBallistic, mfrMisriah},
	{"h5_dmr", titleH5, "DMR (M395B)", clsShoulder, rolePrecision, "dmr", facHuman, dmgBallistic, mfrMisriah},
	{keyH5Magnum, titleH5, "Magnum (M6H2)", clsSidearm, clsSidearm, "magnum", facHuman, dmgBallistic, mfrMisriah},
	{"h5_smg", titleH5, "SMG (M20)", clsShoulder, roleAuto, "smg", facHuman, dmgBallistic, mfrMisriah},
	{"h5_shotgun", titleH5, "Shotgun (M45D)", clsShoulder, "shotgun", "shotgun", facHuman, dmgBallistic, mfrMisriah},
	{"h5_sniper_rifle", titleH5, "Sniper Rifle (SRS99-S5)", clsHeavy, roleSniper, "sniper_rifle", facHuman, dmgBallistic, mfrMisriah},
	{"h5_rocket_launcher", titleH5, "Rocket Launcher (M41D)", clsHeavy, rolePower, "rocket_launcher", facHuman, dmgExplosive, mfrMisriah},
	{"h5_grenade_launcher", titleH5, "Grenade Launcher (M319)", clsHeavy, rolePower, "grenade_launcher", facHuman, dmgExplosive, mfrMisriah},
	{"h5_railgun", titleH5, "Railgun (ARC-920)", clsHeavy, rolePower, "railgun", facHuman, dmgExplosive, "Acheron Security"},
	{"h5_saw", titleH5, "SAW (M739)", clsShoulder, roleAuto, "saw", facHuman, dmgBallistic, mfrMisriah},
	{"h5_hydra", titleH5, "Hydra (MLRS-1)", clsHeavy, rolePower, "hydra", facHuman, dmgExplosive, "Chalybs Defense Solutions"},
	{"h5_spartan_laser", titleH5, "Spartan Laser (M6/E)", clsHeavy, rolePower, "spartan_laser", facHuman, dmgHardlight, mfrMisriah},
	{"h5_carbine", titleH5, "Carbine (Mosa)", clsShoulder, rolePrecision, "carbine", facCovenant, dmgSpike, "Iruiru Armory"},
	{"h5_energy_sword", titleH5, "Energy Sword", clsMelee, clsMelee, "energy_sword", facCovenant, dmgPlasma, mfrQikost},
	{"h5_plasma_pistol", titleH5, "Plasma Pistol", clsSidearm, clsSidearm, "plasma_pistol", facCovenant, dmgPlasma, ""},
	{"h5_plasma_rifle", titleH5, "Brute Plasma Rifle", clsShoulder, roleAuto, "plasma_rifle", facCovenant, dmgPlasma, "Sacred Promissory"},
	{"h5_fuel_rod", titleH5, "Fuel Rod Cannon", clsHeavy, rolePower, "fuel_rod", facCovenant, dmgExplosive, "Forge of Raansek"},
	{"h5_storm_rifle", titleH5, "Storm Rifle", clsShoulder, roleAuto, "storm_rifle", facCovenant, dmgPlasma, mfrLodam},
	{"h5_beam_rifle", titleH5, "Beam Rifle", clsHeavy, roleSniper, "beam_rifle", facCovenant, "particle_beam", mfrQikost},
	{"h5_plasma_caster", titleH5, "Plasma Caster", clsHeavy, rolePower, "plasma_caster", facCovenant, dmgPlasma, mfrQikost},
	{"h5_needler", titleH5, "Needler", clsShoulder, roleSpecial, "needler", facCovenant, dmgSpike, mfrLodam},
	{"h5_gravity_hammer", titleH5, "Gravity Hammer", clsMelee, clsMelee, "gravity_hammer", facCovenant, "gravitic", "Sepulo'tez Workshop"},
	{"h5_light_rifle", titleH5, "Light Rifle (Z-250)", clsShoulder, rolePrecision, "light_rifle", facForerunner, dmgHardlight, mfrFerrarius},
	{"h5_binary_rifle", titleH5, "Binary Rifle (Z-750)", clsHeavy, roleSniper, "binary_rifle", facForerunner, "particle_beam", mfrFerrarius},
	{"h5_boltshot", titleH5, "Boltshot (Z-110)", clsSidearm, clsSidearm, "boltshot", facForerunner, dmgHardlight, mfrFerrarius},
	{"h5_incineration_cannon", titleH5, "Incineration Cannon (Z-390)", clsHeavy, rolePower, "incineration_cannon", facForerunner, dmgHardlight, mfrFerrarius},
	{"h5_sentinel_beam", titleH5, "Sentinel Beam", clsHeavy, roleSpecial, "sentinel_beam", facForerunner, "particle_beam", mfrFerrarius},
	{"h5_suppressor", titleH5, "Suppressor (Z-130)", clsShoulder, roleAuto, "suppressor", facForerunner, dmgHardlight, mfrFerrarius},
	{"h5_scattershot", titleH5, "Scattershot (Z-180)", clsShoulder, "shotgun", "scattershot", facForerunner, dmgHardlight, mfrFerrarius},
	// ── Halo 5 long-tail (frags v_weapon_kills réels, mappage 2026-07-17) ──
	// Grenades : rôle `grenade` (parité HINF), class `grenade`. NON double-comptées
	// avec les sentinels match_participants (grenade_kills) car l'agrégation des
	// classes gun de la FragDistribution ignore IsGrenadeMelee (fragdist.Build) — les
	// grenades sont servies par le compteur API, jamais par le registre.
	{"h5_frag_grenade", titleH5, "Frag Grenade", clsGrenade, clsGrenade, "frag_grenade", facHuman, dmgExplosive, mfrMisriah},
	{"h5_plasma_grenade", titleH5, "Plasma Grenade", clsGrenade, clsGrenade, "plasma_grenade", facCovenant, dmgPlasma, ""},
	{"h5_splinter_grenade", titleH5, "Splinter Grenade", clsGrenade, clsGrenade, "splinter_grenade", facForerunner, dmgHardlight, mfrFerrarius},
	// Mêlée d'objectif / REQ : rôle `melee`, class `melee`.
	{"h5_golf_club", titleH5, "Golf Club", clsMelee, clsMelee, "golf_club", facHuman, "kinetic", ""},
	{"h5_oddball", titleH5, "Oddball", clsMelee, clsMelee, "oddball", facHuman, "kinetic", ""},
	// ── Halo 5 hors-arsenal (décision produit 2026-07-17) ──
	// Rôles dédiés `vehicle`/`turret`/`environmental`/`unattributed`/`other` : ils
	// alimentent le donut « Frags par type d'arme » (JOIN weapons.role) mais sont
	// EXCLUS de l'insight coach (NON_COMBAT_WEAPON_ROLES, web) — sinon « Spartan »
	// (~8.8k) fausserait blind_spot_power. faction/damage vides (non pertinents pour
	// un bucket non-combat). class == role. name = proper noun / libellé neutre.
	//
	// V73-3.2 : véhicules et tourelles ne sont plus « non-combat » côté sunburst — ils
	// ont leur propre classe et un niveau 2 PAR ENGIN, keyé sur le weapon_key ci-dessous
	// (c'est bien pourquoi chaque engin garde une clé distincte malgré class == role).
	// Leur exclusion de l'insight coach et du graphe de précision, elle, est INCHANGÉE.
	{"h5_vehicle_ghost", titleH5, "Ghost", "vehicle", "vehicle", "vehicle", "", "", ""},
	{"h5_vehicle_mongoose", titleH5, "Mongoose", "vehicle", "vehicle", "vehicle", "", "", ""},
	{"h5_vehicle_warthog", titleH5, "Warthog", "vehicle", "vehicle", "vehicle", "", "", ""},
	{"h5_vehicle_banshee", titleH5, "Banshee", "vehicle", "vehicle", "vehicle", "", "", ""},
	{"h5_vehicle_mantis", titleH5, "Mantis", "vehicle", "vehicle", "vehicle", "", "", ""},
	{"h5_vehicle_scorpion", titleH5, "Scorpion", "vehicle", "vehicle", "vehicle", "", "", ""},
	{"h5_vehicle_wraith", titleH5, "Wraith", "vehicle", "vehicle", "vehicle", "", "", ""},
	{"h5_vehicle_wasp", titleH5, "Wasp", "vehicle", "vehicle", "vehicle", "", "", ""},
	{"h5_vehicle_phaeton", titleH5, "Phaeton", "vehicle", "vehicle", "vehicle", "", "", ""},
	{"h5_turret_chaingun", titleH5, "Chaingun Turret", "turret", "turret", "turret", "", "", ""},
	{"h5_turret_splinter", titleH5, "Splinter Turret", "turret", "turret", "turret", "", "", ""},
	{"h5_turret_rocket_pod", titleH5, "Rocket Pod Turret", "turret", "turret", "turret", "", "", ""},
	{"h5_turret_gauss", titleH5, "Gauss Turret", "turret", "turret", "turret", "", "", ""},
	{"h5_turret_shade_plasma", titleH5, "Shade Plasma Turret", "turret", "turret", "turret", "", "", ""},
	{"h5_turret_scorpion_ai", titleH5, "Scorpion Anti-Infantry Turret", "turret", "turret", "turret", "", "", ""},
	{"h5_turret_plasma", titleH5, "Plasma Turret", "turret", "turret", "turret", "", "", ""},
	{"h5_turret_hunter_arm", titleH5, "Hunter Arm Turret", "turret", "turret", "turret", "", "", ""},
	{"h5_environmental", titleH5, "Environmental Explosives", "environmental", "environmental", "environmental", "", "", ""},
	{"h5_unattributed", titleH5, "Unattributed", "unattributed", "unattributed", "unattributed", "", "", ""},
	{keyH5OtherUGC, titleH5, "Other", "other", "other", "other", "", "", ""},
}

// weaponRegistryInfiniteFilmshell — ids filmshell Infinite (source labels.go,
// suffixe 42c9679f = vraie arme). Plusieurs ids/arme = variantes (Ranked, skins).
var weaponRegistryInfiniteFilmshell = []weaponNumericID{
	{"hinf_br75", 0x2b1824d542c9679f},
	{keyHinfBandit, 0x2fb21c8742c9679f},
	{keyHinfBandit, 0x6acdc44d42c9679f}, // "Bandit Evo"
	{"hinf_ma40_ar", 0x48c19d2d42c9679f},
	{"hinf_ma5k_avenger", 0xf5c335dfe7232c0f},
	{"hinf_vk78_commando", 0xfd98554c42c9679f},
	{"hinf_s7_sniper", 0x0a1992bc42c9679f},
	{"hinf_cqs48_bulldog", 0xb619d84a42c9679f},
	{"hinf_hydra", 0x767db96d42c9679f},
	{"hinf_m41_spnkr", 0x71ab0a2c42c9679f},
	{"hinf_fuel_rod_spnkr", 0x9d6aaed242c9679f},
	{"hinf_sidekick", 0xf408190f42c9679f},
	{"hinf_plasma_pistol", 0xc354294642c9679f},
	{"hinf_needler", 0xb533957e42c9679f},
	{"hinf_sentinel_beam", 0xa0955e9e42c9679f},
	{keyHinfEnergySword, 0x4ff3937e42c9679f},
	{keyHinfEnergySword, 0x4ff3937e8978aa7a}, // Duelist
	{keyHinfEnergySword, 0x4ff3937e1ec48c7a}, // Elite Bloodblade
	{keyHinfEnergySword, 0x0c55765f7a9376a0}, // Infected
	{keyHinfGravityHammer, 0x841ac5e542c9679f},
	{keyHinfGravityHammer, 0x841ac5e5a730e49f}, // Diminisher of Hope
	{keyHinfGravityHammer, 0x841ac5e5d8d07ca1}, // Rushdown
	{"hinf_skewer", 0x0d20c46942c9679f},
	{"hinf_cindershot", 0x230447b142c9679f},
	{"hinf_heatwave", 0x2ac9c2ff42c9679f},
	{"hinf_ravager", 0xc30d87c742c9679f},
	{keyHinfShockRifle, 0x9387a8b942c9679f},
	{keyHinfShockRifle, 0x1a22fee642c9679f}, // Ranked
	{"hinf_disruptor", 0x84bd29ed42c9679f},
	{"hinf_mangler", 0x80977ba542c9679f},
	// Mutilator — id filmshell pose le 2026-09-13. L entree `hinf_mutilator` du registre
	// avait ete posee le 2026-09-10 SANS son id : la famille 0xd7915565 restait donc absente
	// de `FilmshellWeaponKeysByFamily`, seule jointure famille -> weapon_key du catalogue de
	// rejeu, et l arme s affichait « 0xD7915565 » sur les socles comme dans la vue de match.
	// L id est MESURE : il vient de `labels.go` (seed weapon_labels, « Mutilator » /
	// « Mutilateur », present depuis avril). Garde-rail : TestFilmshellCouvreLeSeedDeLabels.
	{"hinf_mutilator", 0xd791556542c9679f},
	{"hinf_pulse_carbine", 0x30484ea642c9679f},
	{"hinf_stalker_rifle", 0xdaf193c742c9679f},
	// Seconde famille du Stalker Rifle, la « standard » (decodeur v1.7.0, F8.1) : meme arme, autre identifiant de film ; le nom
	// est prouve par l effet de degat de sa touche, nomme « Stalker Rifle ». Elle se publie sous la meme cle.
	{"hinf_stalker_rifle", 0xadb7822542c9679f},
	{"hinf_vestige_carbine", 0x3e07021742c9679f},
	{"hinf_frag_grenade", 0xb6dbead842c9679f},
	{"hinf_plasma_grenade", 0xc1e1bab042c9679f},
	{"hinf_dynamo_grenade", 0x3ad55da442c9679f},
	// RETOURS DU REJEU, lots M6.3 et M6.4 (2026-09-24) — trois familles OBSERVEES au parc sous leur
	// seul hexadecimal, etablies sur pieces (instrument
	// `libs/gamefiles/himodule/m6_bobine_mains_nues_research_test.go`, modules installes en lecture
	// seule ; la variante est lue dans la liste du tag, comme `42C9679F` pour l arsenal) :
	//   - MAINS NUES : l objet que le jeu remet a chaque bipede (cf. filmshell/unarmed.go) ;
	//   - BOBINE A FUSION UNSC : `forge_fusion_coil_mp` (table `MiscWeaponTags` du Lua global,
	//     31 documents) et `fusion_coil` (table `WeaponTags`, 5 documents) — chacune DECLARE le
	//     degat que `damagetag/data/labels.tsv` range en explosion `kineticunsc`, celle de cette
	//     cle. Ramassees, tenues, lachees, elles s affichaient « 0xE9E7FF79 » et « 0x1D63A8CD ».
	{keyHinfUnarmed, filmshell.UnarmedWeaponID},
	{keyHinfCoilKinetic, 0xe9e7ff79fab48286}, // forge_fusion_coil_mp
	{keyHinfCoilKinetic, 0x1d63a8cdfab48286}, // fusion_coil
}

// weaponRegistryH5Stock — stock_ids H5 (source : catalogue officiel weapon_labels
// metadata H5, www.haloapi.com via cmd/h5-metadata-fetch, figé 2026-06-23).
// Plusieurs ids/arme = variantes/skins (Halo 2 BR, Retro Beam Rifle, SPNKr,
// Flagnum, Halo One Pistol) qui résolvent vers l'arme canonique.
var weaponRegistryH5Stock = []weaponNumericID{
	{"h5_assault_rifle", 313138863},
	{"h5_battle_rifle", 424645655},
	{"h5_battle_rifle", 4222743534}, // Halo 2 Battle Rifle
	{"h5_dmr", 523953283},
	{keyH5Magnum, 4096745987},
	{keyH5Magnum, 2758094302}, // Halo One Pistol
	{keyH5Magnum, 2244200496}, // Flagnum
	{"h5_smg", 723388907},
	{"h5_shotgun", 3484334713},
	{"h5_sniper_rifle", 669296699},
	{"h5_rocket_launcher", 723523180},
	{"h5_rocket_launcher", 2902827823},  // SPNKr Rocket Launcher
	{"h5_grenade_launcher", 1390323522}, // Reach Grenade Launcher
	{"h5_railgun", 3682788176},
	{"h5_saw", 2278207101},
	{"h5_hydra", 1579758889}, // Hydra Launcher
	{"h5_spartan_laser", 3885603197},
	{"h5_carbine", 4108759423},
	{"h5_energy_sword", 2650887244},
	{"h5_plasma_pistol", 524558978},
	{"h5_plasma_rifle", 2015271382}, // Brute Plasma Rifle
	{"h5_fuel_rod", 2670072722},     // Fuel Rod Cannon
	{"h5_storm_rifle", 2133511419},
	{"h5_beam_rifle", 2862629816},
	{"h5_beam_rifle", 907086443}, // Retro Beam Rifle
	{"h5_plasma_caster", 4054937266},
	{"h5_needler", 2050745863},
	{"h5_gravity_hammer", 2899979324},
	{"h5_light_rifle", 2511447508}, // "LightRifle"
	{"h5_binary_rifle", 2140505068},
	{"h5_boltshot", 4153405209},
	{"h5_incineration_cannon", 4086418184},
	{"h5_sentinel_beam", 3143603656},
	{"h5_suppressor", 2681172411},
	{"h5_scattershot", 3808094875},
	// ── Long-tail v_weapon_kills (audit 2026-07-17, stock_ids réels) ──
	// Grenades (armes tenues, rôle `grenade`) — gros volume du long-tail.
	{"h5_frag_grenade", 4106030681},     // "FRAG GRENADE"    (~10.5k frags)
	{"h5_plasma_grenade", 2460880172},   // "PLASMA GRENADE"  (~5.3k frags)
	{"h5_splinter_grenade", 3190813201}, // "SPLINTER GRENADE" (~2.1k frags)
	// Mêlée d'objectif / REQ (armes tenues, rôle `melee`).
	{"h5_golf_club", 409331533}, // "Golf Club" (~0.36k frags)
	{"h5_oddball", 393532233},   // "Ball" = Oddball (~0.18k frags)
	//
	// ── Hors-arsenal classé (décision produit 2026-07-17) ──
	// Les 26 stock_ids suivants sont des frags NON-COMBAT. Ils ONT désormais un rôle
	// dédié pour apparaître dans le donut « Frags par type d'arme », MAIS ces rôles
	// (vehicle/turret/environmental/unattributed/other) sont exclus de l'insight
	// coach côté web (NON_COMBAT_WEAPON_ROLES). Ne PAS les mapper vers les sentinels
	// mêlée/grenade (disjoints) — sinon double-comptage.
	// Véhicules → h5_vehicle_* (role `vehicle`) :
	{"h5_vehicle_ghost", 3010146366},    // "Ghost"    (~1.2k)
	{"h5_vehicle_mongoose", 1063919886}, // "Mongoose" (~0.9k)
	{"h5_vehicle_warthog", 4028516791},  // "Warthog"  (~0.8k)
	{"h5_vehicle_banshee", 419783896},   // "Banshee"  (~0.4k)
	{"h5_vehicle_mantis", 3227919741},   // "Mantis"   (~0.25k)
	{"h5_vehicle_scorpion", 1730553442}, // "Scorpion" (~0.24k)
	{"h5_vehicle_wraith", 1206711506},   // "Wraith"   (~0.1k)
	{"h5_vehicle_wasp", 3207900961},     // "Wasp"     (~0.1k)
	{"h5_vehicle_phaeton", 3394982816},  // "Phaeton"  (~5)
	// Tourelles → h5_turret_* (role `turret`) :
	{"h5_turret_chaingun", 2988661926},    // "Chaingun Turret"    (~0.36k)
	{"h5_turret_splinter", 1749823285},    // "Splinter Turret"    (~0.24k)
	{"h5_turret_rocket_pod", 2907783784},  // "Rocket Pod Turret"  (~0.2k)
	{"h5_turret_gauss", 4233134183},       // "Gauss Turret"       (~68)
	{"h5_turret_shade_plasma", 698769165}, // "Shade Plasma Turret" (~25)
	{"h5_turret_scorpion_ai", 244872079},  // "Scorpion Anti-Infantry Turret" (~8)
	{"h5_turret_plasma", 2023669721},      // "Plasma Turret"      (~7)
	{"h5_turret_hunter_arm", 1351500565},  // "Hunter Arm Turret"  (~6)
	// Environnement → h5_environmental (role `environmental`) :
	{"h5_environmental", 47178948}, // "Environmental Explosives" (~0.6k, hasard de map)
	// Bucket d'attribution → h5_unattributed (role `unattributed`). IRRÉDUCTIBLE :
	// stock_id natif réel, disjoint des compteurs mêlée/assassinat (le ventiler =
	// double-comptage, investigation 2026-07-17).
	{"h5_unattributed", 3168248199}, // "Spartan" (~8.8k)
	// UGC / inconnus (absents de weapon_labels) → un SEUL bucket h5_other_ugc
	// (role `other`). Plusieurs weapon_ids → un weapon_key (autorisé).
	{keyH5OtherUGC, 2457457776}, // (~2.3k)
	{keyH5OtherUGC, 390856427},  // (~11)
	{keyH5OtherUGC, 3541732101}, // (~6)
	{keyH5OtherUGC, 642449794},  // (~4)
	{keyH5OtherUGC, 2497647768}, // (~4)
	{keyH5OtherUGC, 2631958027}, // (~2)
	{keyH5OtherUGC, 2957796559}, // (~2)
}
