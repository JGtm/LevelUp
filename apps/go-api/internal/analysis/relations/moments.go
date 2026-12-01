package relations

// moments.go — découpage d'une journée en quatre moments pour la grille
// « Rythme des rencontres » (Communauté > Relations, vue « Par jour et moment »).
// Calcul pur : l'heure et le jour reçus sont DÉJÀ dans le fuseau de l'utilisateur
// (la requête les extrait du fragment canonique de l'instant de départ ; ce paquet
// ne convertit aucun fuseau).

// Moments de la journée, dans l'ordre servi par l'API et affiché par le web.
const (
	MomentMorning   = 0 // matin : de 6 h à 12 h
	MomentAfternoon = 1 // après-midi : de 12 h à 18 h
	MomentEvening   = 2 // soir : de 18 h à minuit
	MomentNight     = 3 // nuit : de minuit à 6 h, rattachée au jour d'AVANT
	MomentCount     = 4
)

// Bornes (heure locale) des moments. La nuit couvre [0, momentMorningStart).
const (
	momentMorningStart   = 6
	momentAfternoonStart = 12
	momentEveningStart   = 18
	hoursPerDay          = 24
	daysPerWeek          = 7
)

// DayMoment range un match joué à l'heure `hour` (0..23) du jour de semaine `dow`
// (0=dimanche … 6=samedi, convention de `EXTRACT(dow ...)`) dans son (jour, moment).
// La nuit suit le soir : un match du lundi à 2 h compte dans « dimanche, nuit », donc
// le jour retourné est celui d'AVANT (dimanche=0 → samedi=6). ok=false si l'heure ou
// le jour sort de sa plage ; la cellule n'est alors pas rangeable.
func DayMoment(dow, hour int) (day, moment int, ok bool) {
	if dow < 0 || dow >= daysPerWeek || hour < 0 || hour >= hoursPerDay {
		return 0, 0, false
	}
	switch {
	case hour < momentMorningStart:
		return (dow + daysPerWeek - 1) % daysPerWeek, MomentNight, true
	case hour < momentAfternoonStart:
		return dow, MomentMorning, true
	case hour < momentEveningStart:
		return dow, MomentAfternoon, true
	default:
		return dow, MomentEvening, true
	}
}
