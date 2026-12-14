package playerdims

// Clés stables des mesures. Le libellé de chaque clé vit dans le catalogue de messages du serveur.
const (
	MeasureAccuracy            = "accuracy"
	MeasureWeaponAccuracy      = "weapon_accuracy"
	MeasureDamagePerKill       = "damage_per_kill"
	MeasurePerfectKills        = "perfect_kills"
	MeasureLifeDuration        = "life_duration"
	MeasureDamageTakenPerDeath = "damage_taken_per_death"
	MeasureShieldRecharges     = "shield_recharges"
	MeasureIsolatedDeathShare  = "isolated_death_share"
	MeasureFirstBloodBalance   = "first_blood_balance"
	MeasureShieldlessKills     = "shieldless_kills"
	MeasureRevengeKills        = "revenge_kills"
	MeasureKillDistance        = "kill_distance"
	MeasureDeathDistance       = "death_distance"
	MeasureAssists             = "assists"
	MeasurePreparedKillShare   = "prepared_kill_share"
	MeasureNearTeammateTime    = "near_teammate_time"
	MeasureTeammateDistance    = "teammate_distance"
	MeasureMVPShare            = "mvp_share"
	MeasureObjectiveTakeShare  = "objective_take_share"
	MeasureObjectiveDefShare   = "objective_defend_share"
	MeasureObjectiveHoldShare  = "objective_hold_share"
	MeasureObjectiveKills      = "objective_kills"
	MeasureFlagGrabsNet        = "flag_grabs_net"
	MeasurePowerWeaponsTaken   = "power_weapons_taken"
	MeasurePowerKillsPerPickup = "power_kills_per_pickup"
	MeasureBonusTaken          = "bonus_taken"
	MeasureBonusKills          = "bonus_kills"
	MeasureEquipmentUsedShare  = "equipment_used_share"

	// Mesures nouvelles, sous garde-fou de validité.
	MeasureOutnumberedDeathShare = "outnumbered_death_share"
	MeasureLostDuelShield        = "lost_duel_shield"
	MeasureIsolatedKillShare     = "isolated_kill_share"
)

// Catalog rend toutes les mesures connues, regroupées par dimension dans l'ordre de présentation. Un
// titre n'en sert qu'une partie : l'appelant retire celles que ses capacités ne couvrent pas.
func Catalog() []MeasureDef {
	def := func(key string, dim DimensionKey, higher bool, unit Unit, src Source) MeasureDef {
		return MeasureDef{Key: key, Dimension: dim, HigherIsBetter: higher, Unit: unit, Source: src}
	}
	style := func(key string, dim DimensionKey, unit Unit, src Source) MeasureDef {
		return MeasureDef{Key: key, Dimension: dim, HigherIsBetter: true, Unit: unit, Source: src, Style: true}
	}
	guarded := func(key string, dim DimensionKey, higher bool, unit Unit, src Source) MeasureDef {
		d := def(key, dim, higher, unit, src)
		d.Guarded = true
		return d
	}
	return []MeasureDef{
		def(MeasureAccuracy, DimShooting, true, UnitFraction, SourceAll),
		def(MeasureWeaponAccuracy, DimShooting, true, UnitFraction, SourceFilm),
		def(MeasureDamagePerKill, DimShooting, false, UnitDamage, SourceAll),
		def(MeasurePerfectKills, DimShooting, true, UnitCount, SourceAll),

		def(MeasureLifeDuration, DimSurvival, true, UnitSeconds, SourceAll),
		def(MeasureDamageTakenPerDeath, DimSurvival, true, UnitDamage, SourceAll),
		def(MeasureShieldRecharges, DimSurvival, true, UnitCount, SourceFilm),
		def(MeasureIsolatedDeathShare, DimSurvival, false, UnitFraction, SourceFilm),
		guarded(MeasureOutnumberedDeathShare, DimSurvival, false, UnitFraction, SourceFilm),
		guarded(MeasureLostDuelShield, DimSurvival, true, UnitFraction, SourceFilm),

		def(MeasureFirstBloodBalance, DimDuels, true, UnitCount, SourceAll),
		def(MeasureShieldlessKills, DimDuels, true, UnitCount, SourceFilm),
		def(MeasureRevengeKills, DimDuels, true, UnitCount, SourceFilm),
		style(MeasureKillDistance, DimDuels, UnitGameUnits, SourceFilm),
		style(MeasureDeathDistance, DimDuels, UnitGameUnits, SourceFilm),

		def(MeasureAssists, DimTeamplay, true, UnitCount, SourceAll),
		def(MeasurePreparedKillShare, DimTeamplay, true, UnitFraction, SourceFilm),
		def(MeasureNearTeammateTime, DimTeamplay, true, UnitFraction, SourceFilm),
		def(MeasureTeammateDistance, DimTeamplay, false, UnitMeters, SourceFilm),
		def(MeasureMVPShare, DimTeamplay, true, UnitFraction, SourceFilm),
		guarded(MeasureIsolatedKillShare, DimTeamplay, false, UnitFraction, SourceFilm),

		def(MeasureObjectiveTakeShare, DimObjective, true, UnitFraction, SourceAll),
		def(MeasureObjectiveDefShare, DimObjective, true, UnitFraction, SourceAll),
		def(MeasureObjectiveHoldShare, DimObjective, true, UnitFraction, SourceAll),
		def(MeasureObjectiveKills, DimObjective, true, UnitCount, SourceAll),
		def(MeasureFlagGrabsNet, DimObjective, true, UnitCount, SourceFilm),

		def(MeasurePowerWeaponsTaken, DimResources, true, UnitCount, SourceFilm),
		def(MeasurePowerKillsPerPickup, DimResources, true, UnitCount, SourceFilm),
		def(MeasureBonusTaken, DimResources, true, UnitCount, SourceFilm),
		def(MeasureBonusKills, DimResources, true, UnitCount, SourceFilm),
		def(MeasureEquipmentUsedShare, DimResources, true, UnitRatio, SourceFilm),
	}
}

// DimensionOfMeasure rend la dimension de la mesure `key` du catalogue ; faux si la clé n'est pas une
// mesure du catalogue. Source unique mesure -> dimension : un objectif se rattache à une dimension par sa
// mesure, jamais par un champ d'axe.
func DimensionOfMeasure(key string) (DimensionKey, bool) {
	for _, d := range Catalog() {
		if d.Key == key {
			return d.Dimension, true
		}
	}
	return "", false
}
