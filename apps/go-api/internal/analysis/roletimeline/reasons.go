package roletimeline

import "levelup/go-api/internal/analysis/leadshare"

// Reason est la raison STABLE d'un refus de mesure : une valeur de donnée (écrite en base, comptée,
// imprimée), jamais un libellé d'affichage. Les raisons du temps du match sont celles de
// [leadshare], même valeur.
type Reason string

const (
	// ReasonNone : la mesure est faite.
	ReasonNone Reason = ""
	// ReasonScoreMissing : le document ne porte pas de courbes de joueurs.
	ReasonScoreMissing Reason = Reason(leadshare.ReasonScoreMissing)
	// ReasonScoreTruncated : la lecture du score s'est arrêtée avant la fin du match.
	ReasonScoreTruncated Reason = Reason(leadshare.ReasonScoreTruncated)
	// ReasonClockOriginMissing : l'origine du film n'est pas établie.
	ReasonClockOriginMissing Reason = Reason(leadshare.ReasonClockOriginMissing)
	// ReasonClockStepMissing : le document ne dit pas la durée d'une image.
	ReasonClockStepMissing Reason = Reason(leadshare.ReasonClockStepMissing)
	// ReasonKickoffUnmeasured : le coup d'envoi n'est pas mesuré dans le film.
	ReasonKickoffUnmeasured Reason = Reason(leadshare.ReasonKickoffUnmeasured)
	// ReasonDurationUnknown : le registre ne donne pas la durée du match.
	ReasonDurationUnknown Reason = Reason(leadshare.ReasonDurationUnknown)
	// ReasonWindowIncoherent : la fenêtre jouée est vide ou inversée.
	ReasonWindowIncoherent Reason = Reason(leadshare.ReasonWindowIncoherent)
	// ReasonPlayersUnnamed : un humain du tableau final n'a pas de courbe dans le film.
	ReasonPlayersUnnamed Reason = "players_unnamed"
	// ReasonTooFewPlayers : moins de deux humains, aucun rôle possible.
	ReasonTooFewPlayers Reason = "too_few_players"
)
