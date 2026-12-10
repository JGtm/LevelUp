package testutil

// replay_non_servis_v1111.go — CE QUE LE DECODEUR v1.11.1 (schemas 131 a 154) ECRIT ET QUE L'API NE PUBLIE PAS.
//
// Meme regle que `replay_non_servis_v190.go` : un champ ou un calque sans lecteur dans LevelUp reste dans le decodeur,
// qui est public ; le miroir se fait le jour ou un lecteur le lit (contrat, `openapi.yaml`, `generated.ts`, schema web
// et colonnes ensemble). Chaque entree porte la date de la decision. Le seul champ de cette liste que LevelUp lit est
// `Shot.Pos` (le rejeu 2D n'y dessine pas un tir sans position) : il est servi, donc absent d'ici.

const (
	motifV1111Calque = "2026-12-10 (decodeur v1.11.1) : calque des schemas 131 a 154 sans lecteur dans LevelUp ; il reste dans le " +
		"document stocke, que lit le gate du corpus, et se sert le jour ou un lecteur le demande."
	motifV1111Champ = "2026-12-10 (decodeur v1.11.1) : champ des schemas 131 a 154 sans lecteur dans LevelUp ; la fiche et " +
		"le rejeu 2D lisent les champs deja servis de la meme structure."
	motifV1111Compteur = "2026-12-10 (decodeur v1.11.1) : compteur de couverture des schemas 131 a 154 ; aucun lecteur ici, " +
		"la fiche ne lit que les compteurs qui disent qu'une valeur est approximative et ils sont deja servis."
	motifV1111Scene = "2026-12-10 (decodeur v1.11.1) : lu par la scene 3D dans le document qu'elle prepare elle-meme " +
		"(`KillCauses` : adaptateur `scene3d` ; `Flight`, `Item`, `EquipClass` : sa copie du document), jamais par le rejeu 2D."
	motifV1111Zone = "2026-12-10 (decodeur v1.11.1) : etendue verticale et type d'objet d'une zone d'objectif ; la scene 3D les " +
		"lit pour dessiner le mur d'une zone de colline, la page lui passe 0 (marqueur) tant qu'aucun lecteur ne les sert."
)

func init() {
	for _, cle := range []string{
		"ReplayDocument.GrenadeItems", "ReplayDocument.ObjectKnockbacks", "ReplayDocument.PadCandidatePicks", "ReplayDocument.Pings",
	} {
		ReplayChampsNonServis[cle] = motifV1111Calque
	}
	ReplayChampsNonServis["ReplayDocument.KillCauses"] = motifV1111Scene
	for _, cle := range []string{"GrappleLine.Item", "GroundWeapon.Flight", "MapWeaponPads.EquipmentPads", "MapWeaponPadDTO.EquipClass"} {
		ReplayChampsNonServis[cle] = motifV1111Scene
	}
	for _, cle := range []string{"ObjectiveZoneDTO.UpZ", "ObjectiveZoneDTO.DownZ", "ObjectiveZoneDTO.TypeID"} {
		ReplayChampsNonServis[cle] = motifV1111Zone
	}
	for _, cle := range []string{"Damage.Category", "Hit.Category", "Shot.Charged", "MapWeaponPadDTO.EquipGlow"} {
		ReplayChampsNonServis[cle] = motifV1111Champ
	}
	for _, cle := range []string{
		"BridgeHealth.LivesCutContradicted", "Coverage.GrenadeItems", "Coverage.Pings", "GestureCoverage.Reassigned",
		"GrappleCoverage.ItemAttaches", "GrappleCoverage.ItemFires", "GrappleCoverage.ItemNoPickup", "GrappleCoverage.ItemPulls",
		"GrappleCoverage.ItemUnresolved", "HitCoverage.DamagesByEnded", "HitCoverage.DamagesByNoLife", "HitCoverage.OffUnitByEnded",
		"HitCoverage.OffUnitByNoLife", "KnockbackCoverage.Objects", "KnockbackCoverage.ObjectsBeforeOrigin", "LayerCoverage.ByHandle",
		"LayerCoverage.Position", "ReloadCoverage.Reassigned", "ShotAimCoverage.LastKnown", "TrackCoverage.EndsBounded",
		"TrackCoverage.Overlaps",
	} {
		ReplayChampsNonServis[cle] = motifV1111Compteur
	}
	for _, nom := range []string{"GrappleItem", "GrenadeItem", "ObjectKnockback", "Ping", "EquipmentPadDTO", "GroundWeaponFlight"} {
		ReplayTypesNonServis[nom] = motifV1111Calque
	}
	ReplayTypesNonServis["KillCause"] = motifV1111Scene
	for _, nom := range []string{"GrenadeItemCoverage", "PingCoverage", "ShotPositionCoverage"} {
		ReplayTypesNonServis[nom] = motifV1111Compteur
	}
}
