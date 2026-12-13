package wire

import (
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/port"
)

// WithWeaponsWithoutHead injecte la table PAR TITRE des armes sans tête (slug -> clé de l'arme -> vrai),
// figée dans le manifeste weapon_names.toml du titre et chargée au boot. Titre sans liste -> absent -> aucune
// arme sans tête. Retourne le registre pour chaînage.
func (r *ServiceRegistry) WithWeaponsWithoutHead(byTitle map[string]map[string]bool) *ServiceRegistry {
	r.weaponsWithoutHead = byTitle
	return r
}

// weaponAccuracyFor construit le dépôt de précision par arme d'un joueur : les lectures de sa base, plus la
// liste figée des armes sans tête de son titre (port.WeaponHeadPolicy).
func (r *ServiceRegistry) weaponAccuracyFor(pdb *duckdb.PlayerDB) port.WeaponAccuracyRepository {
	return weaponAccuracySource{WeaponAccuracyRepo: duckdb.NewWeaponAccuracyRepo(pdb), withoutHead: r.weaponsWithoutHead}
}

// weaponAccuracySource complète les lectures DuckDB de la précision par arme par la liste des armes sans tête.
type weaponAccuracySource struct {
	*duckdb.WeaponAccuracyRepo
	withoutHead map[string]map[string]bool
}

// WeaponsWithoutHead retourne la liste du titre, par CLÉ de map (jamais une comparaison de slug).
func (s weaponAccuracySource) WeaponsWithoutHead(slug string) map[string]bool {
	return s.withoutHead[slug]
}
