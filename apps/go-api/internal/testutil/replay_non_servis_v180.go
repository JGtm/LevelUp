package testutil

// replay_non_servis_v180.go — CE QUE LE DECODEUR v1.8.0 (schema 129) ECRIT ET QUE L'API NE PUBLIE PAS.
//
// Meme regle que `replay_non_servis_v170.go` : un compteur sans lecteur dans LevelUp reste dans le decodeur, qui est
// public ; le miroir se fait le jour ou un lecteur le lit. `tracks[].endCause` a un lecteur (le rejeu web) et se sert ;
// `eliminations[].victim` et `scoreTimeline.teams[].teamId`, que la version rend plus souvent presents, sont servis
// depuis longtemps. Chaque entree porte la date de la decision.

const (
	motifV180Compteur = "2026-12-07 (decodeur v1.8.0) : compteur de couverture du schema 129 ; aucun lecteur ici, la fiche " +
		"ne lit que les compteurs qui disent qu'une valeur est approximative et ils sont deja servis. Le gate du corpus lit " +
		"le document stocke et classe ces feuilles dans `replaydiff/polarite_table.go`."
	motifV180CausesDeFin = "2026-12-07 (decodeur v1.8.0) : decompte des causes de fin de vie ; le client lit la cause de chaque " +
		"piste (`tracks[].endCause`), pas le decompte."
)

func init() {
	for _, cle := range []string{
		"EliminationCoverage.FeedRead", "EliminationCoverage.VictimFeed", "EliminationCoverage.VictimFeedAmbiguous",
		"FlagCarriesCoverage.NamedByBotEntry",
	} {
		ReplayChampsNonServis[cle] = motifV180Compteur
	}
	ReplayChampsNonServis["TrackCoverage.EndCauses"] = motifV180CausesDeFin
	ReplayTypesNonServis["EndCauseCoverage"] = motifV180CausesDeFin
}
