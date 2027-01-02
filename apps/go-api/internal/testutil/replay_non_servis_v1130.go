package testutil

// replay_non_servis_v1130.go — CE QUE LE DECODEUR v1.13.0 (schema 177) ECRIT ET QUE L'API NE PUBLIE PAS DANS LE
// DOCUMENT DU REJEU 2D.
//
// La scene 3D ne perd rien a ces absences : sa route sert le document STOCKE (`service/replay_full_document.go`), pas
// la projection `replayview`. Le miroir dans le contrat se fait le jour ou la page 2D lit un de ces champs.

const (
	motifV1130Calque = "2026-12-29 (decodeur v1.13.0) : calque sans lecteur dans le rejeu 2D ; la scene 3D le recoit avec " +
		"le document stocke."
	motifV1130Champ = "2026-12-29 (decodeur v1.13.0) : champ sans lecteur dans le rejeu 2D ; la scene 3D le recoit avec " +
		"le document stocke."
	motifV1130Compteur = "2026-12-29 (decodeur v1.13.0) : compteur de couverture sans lecteur dans LevelUp."
)

func init() {
	for _, cle := range []string{"ReplayDocument.ControlSpans", "ReplayDocument.GrenadeSwaps", "ReplayDocument.OvertimeClock"} {
		ReplayChampsNonServis[cle] = motifV1130Calque
	}
	for _, cle := range []string{"Damage.Amounts", "EquipmentEpisode.Q", "Shot.SecondBarrel", "WeaponPad.Previews"} {
		ReplayChampsNonServis[cle] = motifV1130Champ
	}
	for _, cle := range []string{
		"ClocksCoverage.OvertimeImpossible", "ClocksCoverage.OvertimePublished", "ClocksCoverage.OvertimeReads",
		"ClocksCoverage.OvertimeUnmeasuredState", "Coverage.ControlSpans", "Coverage.Scope",
		"ProjectileCoverage.ShotByCreator", "ProjectileCoverage.ShotRejectedByAim",
		"ProjectileCoverage.ShotRejectedByCreator", "ProjectileCoverage.ShotRejectedByType",
	} {
		ReplayChampsNonServis[cle] = motifV1130Compteur
	}
	for _, nom := range []string{"ControlSpan", "GrenadeSwap", "PadPreview"} {
		ReplayTypesNonServis[nom] = motifV1130Calque
	}
	for _, nom := range []string{"ControlSpanCoverage", "ScopeCoverage"} {
		ReplayTypesNonServis[nom] = motifV1130Compteur
	}
}
