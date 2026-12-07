package testutil

// replay_non_servis_v190.go — CE QUE LE DECODEUR v1.9.0 (schema 130) ECRIT ET QUE L'API NE PUBLIE PAS.
//
// Meme regle que `replay_non_servis_v180.go` : un champ ou un calque sans lecteur dans LevelUp reste dans le decodeur,
// qui est public ; le miroir se fait le jour ou un lecteur le lit (contrat, `openapi.yaml`, `generated.ts`, schema web
// et colonnes ensemble). Chaque entree porte la date de la decision.

const (
	motifV190Calque = "2026-12-07 (decodeur v1.9.0) : calque du schema 130 sans lecteur dans LevelUp ; il reste dans le " +
		"document stocke, que lit le gate du corpus, et se sert le jour ou un lecteur le demande."
	motifV190ParArme = "2026-12-07 (decodeur v1.9.0) : detail par arme, par bot et par victime-bot du schema 130 ; aucun " +
		"lecteur dans LevelUp, la fiche lit `shotStats[].shots`, `hits`, `coverage` et `sufficient`, deja servis."
	motifV190Compteur = "2026-12-07 (decodeur v1.9.0) : compteur de couverture du schema 130 ; aucun lecteur ici, la fiche " +
		"ne lit que les compteurs qui disent qu'une valeur est approximative et ils sont deja servis."
)

func init() {
	for _, cle := range []string{"ReplayDocument.OffUnitDamage", "ReplayDocument.ProjectileCreations"} {
		ReplayChampsNonServis[cle] = motifV190Calque
	}
	for _, cle := range []string{"ShotStat.Weapons", "ShotStat.Bot", "ShotStat.Bid", "Hit.VictimSlot"} {
		ReplayChampsNonServis[cle] = motifV190ParArme
	}
	for _, cle := range []string{
		"HitCoverage.WeaponByEffect", "HitCoverage.WeaponByOwner", "HitCoverage.WeaponByLastShot", "HitCoverage.WeaponNone",
		"HitCoverage.WeaponShotDisagrees", "HitCoverage.BotVictims", "HitCoverage.OffUnitVehicle", "HitCoverage.OffUnitObject",
		"HitCoverage.OffUnitPublished", "HitCoverage.OffUnitOutOfAxis", "HitCoverage.OffUnitObjectNoCreation",
		"HitCoverage.OffUnitObjectKinded", "HitCoverage.OffUnitObjectTagged", "HitCoverage.OffUnitObjectNamed",
		"HitCoverage.ObjectCreations", "HitCoverage.ObjectCreationsDesynced", "ProjectileCoverage.Creations",
	} {
		ReplayChampsNonServis[cle] = motifV190Compteur
	}
	for _, nom := range []string{"OffUnitDamage", "ProjectileCreation"} {
		ReplayTypesNonServis[nom] = motifV190Calque
	}
	ReplayTypesNonServis["WeaponStat"] = motifV190ParArme
	ReplayTypesNonServis["ProjectileCreationCoverage"] = motifV190Compteur
}
