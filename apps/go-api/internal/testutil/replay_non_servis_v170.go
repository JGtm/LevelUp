package testutil

// replay_non_servis_v170.go — CE QUE LE DECODEUR v1.7.0 (schema 128) ECRIT ET QUE L'API NE PUBLIE PAS.
//
// Meme regle que `replay_non_servis_v160.go` : un champ sans lecteur dans LevelUp reste dans le decodeur, qui est public ;
// le miroir se fait le jour ou un lecteur le lit. Les champs neufs sont tous des AJOUTS (calques et compteurs) : aucun
// champ lu par LevelUp ne change de forme. Chaque entree porte la date de la decision.

const (
	motifV170Calque = "2026-11-29 (decodeur v1.7.0) : calque neuf du schema 128 (marqueurs de zone, options de la variante) ; " +
		"aucun lecteur ici, il reste dans le decodeur."
	motifV170Compteur = "2026-11-29 (decodeur v1.7.0) : compteur de couverture du schema 128 ; aucun lecteur ici, la fiche " +
		"ne lit que les compteurs qui disent qu'une valeur est approximative et ils sont deja servis. Le gate du corpus lit " +
		"le document stocke et classe ces feuilles dans `replaydiff/polarite_table.go`."
	motifV170NomNeuf = "2026-11-29 (decodeur v1.7.0) : nouveau nom de `carrierTeamUnknown` (le decodeur ecrit les deux, meme valeur, " +
		"pendant la v1.x) ; le champ servi garde l'ancien nom, aucun lecteur ne demande le neuf."
)

func init() {
	for _, cle := range []string{"ReplayDocument.ZoneMarkers", "MatchRules.Options", "Coverage.Rules"} {
		ReplayChampsNonServis[cle] = motifV170Calque
	}
	for _, cle := range []string{
		"FlagCarriesCoverage.FlagScript", "FlagCarriesCoverage.GaugeReadsPlaced", "FlagCarriesCoverage.NamedByEntry",
		"GroundWeaponCoverage.Families", "PadDatingStats.Families", "TrackCoverage.BodiesWithoutPosition",
		"ZonesCoverage.Markers", "ZonesCoverage.LettersRead", "ZonesCoverage.LettersAgreed", "ZonesCoverage.LettersUnmatched",
	} {
		ReplayChampsNonServis[cle] = motifV170Compteur
	}
	ReplayChampsNonServis["FlagCarriesCoverage.FlagNotNamedByTeam"] = motifV170NomNeuf
	for _, nom := range []string{
		"ZoneMarker", "RuleOption", "RulesCoverage",
	} {
		ReplayTypesNonServis[nom] = motifV170Calque
	}
	for _, nom := range []string{
		"GroundWeaponFamilies", "PadDatingFamilies",
	} {
		ReplayTypesNonServis[nom] = motifV170Compteur
	}
}
