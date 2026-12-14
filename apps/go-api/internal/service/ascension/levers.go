package ascension

import (
	"sort"

	"levelup/go-api/internal/analysis/playerdims"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/sync/skill"
)

// maxSubLevers : nombre maximal de sous-leviers servis par levier.
const maxSubLevers = 3

// leverSubMeasures est la table levier -> sous-leviers. Un levier est une composante de la note LUSR
// (skill.CompositeWeights) ; ses sous-leviers sont les mesures du profil par dimensions qui la servent. Chaque
// mesure sert UN levier. La table vit ici parce que le service lit déjà la note (tier.go) et le catalogue des
// mesures : elle cite les deux jeux de constantes, ce que playerdims, qui n'importe pas sync/, ne peut pas
// faire.
//
// Hors table, volontairement : les mesures de style (Def.Style : distance des frags et des morts, qui
// décrivent une manière de jouer sans bon ni mauvais côté) et les mesures gardées par le garde-fou de
// validité (Def.Guarded), tant qu'elles ne sont pas servies. Toute autre mesure du catalogue y figure
// exactement une fois (levers_test.go) : une mesure ajoutée sans rattachement fait échouer le test.
// damage_efficiency et medal_exploit n'ont aucun sous-levier : leur entrée est vide, pas absente.
//
// L'ordre d'une liste ne classe rien : il départage deux mesures de même position.
var leverSubMeasures = map[string][]string{
	skill.MetricKeyKillsVsExpected: {
		playerdims.MeasureFirstBloodBalance, playerdims.MeasureShieldlessKills, playerdims.MeasureRevengeKills,
		playerdims.MeasurePreparedKillShare, playerdims.MeasurePowerWeaponsTaken, playerdims.MeasurePowerKillsPerPickup,
		playerdims.MeasureBonusTaken, playerdims.MeasureBonusKills, playerdims.MeasureObjectiveKills,
	},
	skill.MetricKeyDeathsVsExpected: {
		playerdims.MeasureLifeDuration, playerdims.MeasureIsolatedDeathShare, playerdims.MeasureNearTeammateTime,
		playerdims.MeasureTeammateDistance, playerdims.MeasureShieldRecharges, playerdims.MeasureEquipmentUsedShare,
	},
	skill.MetricKeyOffensiveConv:   {playerdims.MeasureDamagePerKill, playerdims.MeasurePerfectKills},
	skill.MetricKeyAccuracyDelta:   {playerdims.MeasureAccuracy, playerdims.MeasureWeaponAccuracy},
	skill.MetricKeyDefensiveResist: {playerdims.MeasureDamageTakenPerDeath},
	skill.MetricKeyWinFactor: {
		playerdims.MeasureObjectiveTakeShare, playerdims.MeasureObjectiveDefShare, playerdims.MeasureObjectiveHoldShare,
		playerdims.MeasureFlagGrabsNet, playerdims.MeasureAssists, playerdims.MeasureMVPShare,
	},
	skill.MetricKeyDamageEfficiency: nil,
	skill.MetricKeyMedalExploit:     nil,
}

// withSubLevers joint à chaque levier ses sous-leviers : les mesures de la table positionnées chez le joueur.
func withSubLevers(gains []domain.AscensionComponentGain, prof playerdims.Profile, loc i18n.Locale) []domain.AscensionLever {
	out := make([]domain.AscensionLever, 0, len(gains))
	for _, g := range gains {
		out = append(out, domain.AscensionLever{
			Key: g.Key, Label: g.Label, Gain: g.Gain, Matches: g.Matches, SubLevers: subLeversOf(g.Key, prof, loc),
		})
	}
	return out
}

// subLeversOf rend les sous-leviers du levier `lever` : ses mesures positionnées sous le seuil de point fort,
// celles que les seuils classent déjà « à travailler » d'abord, puis la position la plus basse (la plus grande
// marge) d'abord, au plus maxSubLevers. Une liste vide, jamais nil.
func subLeversOf(lever string, prof playerdims.Profile, loc i18n.Locale) []domain.AscensionSubLever {
	rank := map[string]int{}
	for i, k := range leverSubMeasures[lever] {
		rank[k] = i
	}
	flagged := map[string]string{}
	for _, h := range prof.ToImprove {
		flagged[h.Measure.Def.Key] = string(h.Kind)
	}
	out := []domain.AscensionSubLever{}
	for _, d := range prof.Dimensions {
		for _, m := range d.Measures {
			if _, ok := rank[m.Def.Key]; !ok || m.Position == nil || *m.Position >= playerdims.StrengthThreshold {
				continue
			}
			out = append(out, domain.AscensionSubLever{
				Key: m.Def.Key, Label: i18n.Msg(loc, "ascension.measure."+m.Def.Key, nil), Dimension: string(d.Key),
				Value: m.Value, Reference: reference(m), Position: *m.Position, ToImproveKind: flagged[m.Def.Key],
			})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if fi, fj := out[i].ToImproveKind != "", out[j].ToImproveKind != ""; fi != fj {
			return fi
		}
		if out[i].Position != out[j].Position {
			return out[i].Position < out[j].Position
		}
		return rank[out[i].Key] < rank[out[j].Key]
	})
	return out[:min(len(out), maxSubLevers)]
}
