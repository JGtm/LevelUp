package testutil

// replay_servis_seuls.go — LES CHAMPS ET LES TYPES DU DOCUMENT DE REJEU SERVI QUI N'ONT AUCUNE SOURCE
// DANS LE DOCUMENT STOCKE.
//
// Le document stocke (`replay.ReplayDocument`, format de cuisson) et le document servi
// (`domain/replaydoc.ReplayDocument`, forme de fil) sont jumeaux, hors ces champs : des calques RESOLUS
// A LA REQUETE depuis le referentiel du titre, que la cuisson n'ecrit jamais et que le decodeur de film
// ne porte pas. Deux gardes de paquets differents confrontent les deux documents et lisent CETTE liste,
// la seule : `service/replayview/parity_test.go` (champ par champ, et copie de la projection) et
// `internal/filmcorpus/document_shape_jumeaux_test.go` (forme serialisee). Une liste par garde
// diverge ; une exception ne s'ajoute donc qu'ici.
//
// Ce fichier n'est lie qu'aux binaires de test : aucun code de production n'importe `testutil`.
//
// UNE ENTREE SE JUSTIFIE PAR UNE DATE ET UN MOTIF (`2026-11-17 : ...`), et ne survit pas a son champ :
// `ReplayServisSeulsIncoherents` rend, pour ce que le garde a VU du document servi, chaque entree sans
// date, sans motif, ou qui ne designe plus rien.

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// ReplayChampsServisSeuls : les champs du document SERVI sans source stockee, par `Type.Champ`, avec la
// date de la decision et son motif. Un calque resolu a la requete et declare par le decodeur est un champ
// jumeau (`medalLabels`, depuis la v1.5.0), plus un champ servi seul.
var ReplayChampsServisSeuls = map[string]string{
	"ReplayDocument.DeadReads": "2026-11-29 : images ou le film lit la mort de chaque joueur (`vitals[].dead`), calculees a la requete par " +
		"service/replay_dead_reads.go depuis le canal des sante du document stocke, qui n'est pas servi (preuve de mort du fil du rejeu).",
	"ReplayDocument.ShieldCycles": "2026-11-22 : instants des bris et des recharges de bouclier de chaque joueur mesure, calcules a la requete " +
		"par service/replay_shield_cycles.go depuis les pistes du document stocke avec analysis/shieldcycle (une seule definition).",
	"MapBackground.Vue3DImage": "2026-12-02 : nom de l'image « Vue 3D » de la carte, tiree du champ stocke `vue3d` quand l'image publiee du sidecar est fraiche " +
		"(copie du calage egale a celui du fond), sinon, au bureau seulement, de l'image rendue par la scene 3D du poste et rangee dans " +
		"le dossier local (service/replay_map_background_vue3d.go) ; vide quand aucune des deux n'est fraiche.",
}

// BaliseServieDifferente : une balise JSON que le document servi ecrit autrement que le stocke, avec sa raison.
type BaliseServieDifferente struct {
	Stocke, Servi, Motif string
}

// ReplayBalisesServiesDifferentes : les champs dont la balise JSON servie differe de la stockee, par `Type.Champ`.
// Les deux gardes qui comparent les documents (`service/replayview/parity_test.go` et
// `internal/filmcorpus/document_shape_jumeaux_test.go`) admettent cette difference et elle seule : la balise stockee
// et la balise servie doivent valoir exactement `Stocke` et `Servi`.
var ReplayBalisesServiesDifferentes = map[string]BaliseServieDifferente{}

// ReplayTypesServisSeuls : les TYPES du document servi qui n'existent que pour un champ de
// `ReplayChampsServisSeuls`, par nom de type, avec la date de la decision. Les gardes les visitent sans leur
// chercher de jumeau stocke.
var ReplayTypesServisSeuls = map[string]string{
	"ShieldCycle": "2026-11-22 : valeur de `ReplayDocument.ShieldCycles`.",
}

// LES DECISIONS DE NON-PUBLICATION. Le sens inverse : ce que le document STOCKE ecrit et que l'API ne publie pas.
// Les memes trois gardes (`service/replayview/parity_test.go`, `columns_champs_test.go` et
// `internal/filmcorpus/document_shape_jumeaux_test.go`) lisent ces deux listes, retirees de la forme STOCKEE.

// ReplayChampsNonServis liste les champs du document STOCKE que l'API ne publie pas, par
// `Type.Champ`, avec la DATE de la decision et son motif. Toute entree se justifie ici, pas
// dans un commit qui retire silencieusement un champ du corps.
//
// Une entree vaut « le decodeur l'ecrit, aucun lecteur de LevelUp ne s'en sert » : un champ servi
// sans lecteur est une promesse que rien ne tient (le miroir se fait le jour ou un lecteur le lit).
var ReplayChampsNonServis = map[string]string{
	"MapBackground.Plan": "2026-12-06 : le vecteur du plan des murs reste dans le sidecar (la cuisson l'ecrit, `--plan-seul` le refait) " +
		"mais aucun lecteur web ne le dessine depuis le 2026-11-29 ; le fond Plan se sert par `planImage` (ADR 0048, amendement du 2026-12-06).",
	"MapBackground.Vue3D": "2026-12-08 : l'image « Vue 3D » publiee du fond et la copie du calage auquel elle a ete rendue restent dans le sidecar ; " +
		"le serveur ne les sert pas telles quelles : son jumeau servi est `vue3dImage` (nom de l'image, present seulement quand la copie " +
		"du calage est celle du fond), et l'image elle-meme se sert par la route de l'image du fond avec `?variante=vue3d`.",
	"MapBackground.PlanModes": "2026-12-07 : le plan par mode reste dans le sidecar (la cuisson l'ecrit, `--plan-seul` le refait) ; le serveur " +
		"en tire seul l'image du mode du match, servie par la route par match, et aucun lecteur web ne lit la structure (ADR 0048, amendement du 2026-12-06).",
	"T0FilmCoverage.Source": "2026-11-22 (decodeur v1.5.0) : la source du coup d'envoi (`roundClock`) n'a aucun lecteur ; " +
		"le coup d'envoi se lit par `t0FilmMs`, que les lecteurs de LevelUp reprennent tel quel.",
	"T0FilmCoverage.StartRead": "2026-11-22 (decodeur v1.5.0) : dit si le depart de l'horloge est lu ou deduit ; " +
		"aucun lecteur ne distingue les deux, le coup d'envoi publie est le meme.",
	"ScoreCoverage.StatsGuarded": "2026-11-22 (decodeur v1.5.0) : emissions de compteurs ecartees par la garde ; " +
		"aucun lecteur, la marque de tir a la tete tient deja compte de la garde (`eliminations[].headshot`).",
	"ScoreCoverage.FrozenRounds": "2026-11-22 (decodeur v1.5.0) : couverture des valeurs figees par manche ; " +
		"aucun lecteur, la fiche du joueur lit les courbes du tableau et les totaux de la feuille.",
	"PlayerScore.FrozenRounds": "2026-11-22 (decodeur v1.5.0) : valeurs figees par manche terminee ; aucun lecteur " +
		"(la fiche du joueur lit les courbes du tableau et les totaux de la feuille).",
	"VehicleCoverage.TurretsByRead": "2026-11-22 (decodeur v1.5.0) : pieces montees dont le porteur est lu a la " +
		"creation ; le porteur lui-meme (`vehicles[].carrier`) est servi, son compteur de lecture n'a aucun lecteur.",
	"VehicleCoverage.TurretParentUnknown": "2026-11-22 (decodeur v1.5.0) : pieces montees au parent inconnu ; " +
		"aucun lecteur, une piece sans porteur n'a simplement pas de porteur a l'ecran.",
	"Hit.Zone":    motifZoneNonLue,
	"Hit.Bone":    motifZoneNonLue,
	"Damage.Zone": motifZoneNonLue,
	"Damage.Bone": motifZoneNonLue,
	"FlagSpan.Path": "2026-12-13 (decodeur v1.12.0) : la chute d'un drapeau lache ({t, x, y, z} par frame) n'a aucun lecteur " +
		"dans le rejeu servi ; la scene 3D la lit dans le decodeur, pas dans le document servi.",
	"ObjectiveObjectPoint.Z": "2026-12-13 (decodeur v1.12.0) : la hauteur d'un objectif au sol n'a aucun lecteur dans le " +
		"rejeu servi ; le rejeu 2D ne dessine que x et y.",
}

// motifZoneNonLue : la zone du corps et l'os de chaque touche (`hits[]`, `damage[]`) n'ont pas encore de lecteur.
const motifZoneNonLue = "2026-12-13 (decodeur v1.12.0) : zone du corps et os de chaque touche ; aucun lecteur pour l'instant, " +
	"la morphologie des touches (part par zone, silhouette de la Synthese) les servira quand elle aura son lecteur."

// Les compteurs de couverture que la montee du decodeur v1.5.0 ajoute et que rien ne lit : la fiche du joueur ne lit
// que ce qui rend une valeur approximative (`reloads.stoppedFrames` et `withoutPlayer`, `stances.control.noTrack`,
// `noPlayer` et `withHole`) et la presence de `coverage.eliminations`. Le reste reste au decodeur, qui est public.
const (
	motifScoreboardNonLu = "2026-11-22 (decodeur v1.5.0) : compteur de la comparaison du score personnel au tableau du film ; " +
		"aucun lecteur, le verdict `complete` suffit et les lecteurs de la fiche s'y tiennent."
	motifRechargementsNonLu = "2026-11-22 (decodeur v1.5.0) : compteur de la lecture des rechargements ; aucun lecteur, la " +
		"fiche ne lit que les trames arretees et les rechargements sans joueur pour dire que le compte est un minimum."
	motifEliminationsNonLu = "2026-11-22 (decodeur v1.5.0) : compteur de la couverture des eliminations ; aucun lecteur, " +
		"seule la presence de la couverture compte et les marques se lisent sur `eliminations[]`."
	motifCommandeNonLu = "2026-11-22 (decodeur v1.5.0) : compteur de la lecture des commandes de deplacement ; aucun " +
		"lecteur, la fiche ne lit que les commandes sans vie, sans joueur ou a trou pour dire que le temps est une estimation."
)

func init() {
	for _, cle := range []string{
		"ScoreActionCoverage.ScoreboardCompared", "ScoreActionCoverage.ScoreboardMissing",
		"ScoreActionCoverage.ScoreboardBehind", "ScoreActionCoverage.TreeShift",
	} {
		ReplayChampsNonServis[cle] = motifScoreboardNonLu
	}
	for _, champ := range []string{"Frames", "ClosedFrames", "Read", "Copies", "BeforeOrigin", "AfterEnd", "Published"} {
		ReplayChampsNonServis["ReloadCoverage."+champ] = motifRechargementsNonLu
	}
	for _, champ := range []string{
		"Eliminations", "WithVictim", "HeadYes", "HeadNo", "HeadUnknown", "HeadNoCounter", "HeadAmbiguous",
		"HeadGuarded", "HeadOrphanRises", "PerfectYes", "PerfectUnknown", "PerfectAmbiguous", "PerfectOrphans",
	} {
		ReplayChampsNonServis["EliminationCoverage."+champ] = motifEliminationsNonLu
	}
	for _, champ := range []string{"Holds", "InnerHoles", "Entries", "Published", "Intervals"} {
		ReplayChampsNonServis["StanceControlCoverage."+champ] = motifCommandeNonLu
	}
}

// ReplayTypesNonServis liste les TYPES du document stocke que l'API ne publie pas du tout, par nom
// de type, avec la DATE de la decision et son motif.
//
// POURQUOI UNE SECONDE LISTE, et pourquoi `ReplayChampsNonServis` ne suffit pas. La revue
// adversariale du 2026-09-05 a montre que l'echappatoire ne couvrait PAS le cas majoritaire :
// un calque ajoute a la cuisson arrive presque toujours avec son propre type
// (`Translocation`, `AbilityImpulse`, `AbilityCharge`, `BombEvent`, `BombPlayerStats` sont
// tous nes ainsi). Ecrire `ReplayChampsNonServis["ReplayDocument.Medals"]` ne suffisait pas : le
// controle « jumeau servi » se fait AU NIVEAU DU TYPE, en amont, et echouait toujours sur
// `MedalEvent`. Il n'existait donc aucune facon d'ajouter un type stocke sans le servir — ce
// qui contredisait frontalement la promesse du lot (« ajouter un calque a la cuisson ne
// touche plus le contrat public ») et ne laissait au mainteneur que deux mauvais choix :
// miroiter dans `replaydoc` un type que le contrat ne veut pas, ou affaiblir le garde-rail.
//
// Un type inscrit ici est VISITE (pour que la decision soit lue et datee) mais le parcours
// ne DESCEND PAS dedans : les types atteignables par lui seul ne sont pas servis non plus,
// et ce n'est pas un oubli.
var ReplayTypesNonServis = map[string]string{
	"MapBackgroundPlan":      "2026-12-06 : type de `MapBackground.Plan`, non servi (voir ce champ).",
	"MapBackgroundPlanModes": "2026-12-07 : type de `MapBackground.PlanModes`, non servi (voir ce champ).",
	"MapBackgroundVue3D":     "2026-12-08 : type de `MapBackground.Vue3D`, non servi (voir ce champ).",
	"FrozenRound":            "2026-11-22 (decodeur v1.5.0) : type de `players[].frozenRounds`, non servi (voir `PlayerScore.FrozenRounds`).",
	"FrozenRoundsCoverage": "2026-11-22 (decodeur v1.5.0) : type de `coverage.score.frozenRounds`, non servi " +
		"(voir `ScoreCoverage.FrozenRounds`).",
}

// motifDate : un motif commence par la date de la decision.
var motifDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}\b`)

// ReplayServisSeulsIncoherents confronte les deux listes a ce qu'un garde a VU du document servi
// (`champsVus` par `Type.Champ`, `typesVus` par nom de type) et rend, triees, les raisons de refuser :
// une entree sans motif ou dont le motif ne commence pas par une date, une entree qui ne designe plus
// ni champ ni type du document servi. Vide quand tout est coherent.
func ReplayServisSeulsIncoherents(champsVus, typesVus map[string]bool) []string {
	var out []string
	verifier := func(liste string, entrees map[string]string, vus map[string]bool) {
		for cle, motif := range entrees {
			switch {
			case strings.TrimSpace(motif) == "":
				out = append(out, fmt.Sprintf("%s : l'entree %q n'a AUCUNE justification", liste, cle))
			case !motifDate.MatchString(motif):
				out = append(out, fmt.Sprintf("%s : le motif de %q ne commence pas par une date (AAAA-MM-JJ)", liste, cle))
			}
			if !vus[cle] {
				out = append(out, fmt.Sprintf("%s : l'entree %q ne designe plus rien dans le document servi — "+
					"une exception qui survit a son champ finit par en couvrir un autre", liste, cle))
			}
		}
	}
	verifier("ReplayChampsServisSeuls", ReplayChampsServisSeuls, champsVus)
	verifier("ReplayTypesServisSeuls", ReplayTypesServisSeuls, typesVus)
	sort.Strings(out)
	return out
}

// BaliseDeclaree dit si la difference entre la balise stockee `stocke` et la balise servie `servi` de `cle`
// (`Type.Champ`) est celle que `ReplayBalisesServiesDifferentes` declare, exactement.
func BaliseDeclaree(cle, stocke, servi string) bool {
	d, ok := ReplayBalisesServiesDifferentes[cle]
	return ok && d.Stocke == stocke && d.Servi == servi
}
