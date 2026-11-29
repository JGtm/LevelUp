package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Genres de limite d'historique (valeurs de HistoryLimit.Kind).
const (
	// HistoryLimitAll : tout l'historique que l'API liste. C'est le sens d'une limite absente.
	HistoryLimitAll = "all"
	// HistoryLimitSince : les matchs commencés à partir d'une date (jour UTC, bornes comprises).
	HistoryLimitSince = "since"
	// HistoryLimitLast : les N matchs les plus récents de la liste de l'API.
	HistoryLimitLast = "last"
)

// HistoryLimitMaxMatches borne un nombre de matchs récents : la profondeur maximale d'un parcours de
// l'historique (sync/historystate.MaxDepth, que TestHistoryLimitMaxMatchesSuitLaProfondeur garde égale).
const HistoryLimitMaxMatches = 50_000

// ErrInvalidHistoryLimit : la limite demandée n'a pas de sens (genre inconnu, date illisible, nombre de
// matchs hors bornes).
var ErrInvalidHistoryLimit = errors.New("domain: limite d'historique invalide")

// historyLimitDateLayout : la date d'une limite « depuis le ».
const historyLimitDateLayout = "2006-01-02"

// HistoryLimit est la profondeur d'historique qu'un joueur veut suivre sur un titre : tout, depuis une
// date, ou les N derniers matchs. La valeur zéro vaut « tout » (comportement d'avant la limite). Rangée
// dans la fiche du profil suivi (db_profiles.json), lue par le rattrapage de l'historique, jamais par
// le delta des nouveaux matchs.
//
// Resserrer la limite ne supprime aucun match déjà rangé ; l'élargir fait reprendre le rattrapage.
type HistoryLimit struct {
	Kind    string `json:"kind" enum:"all,since,last" doc:"all : tout l'historique ; since : depuis une date ; last : les N derniers matchs."`
	Since   string `json:"since,omitempty" doc:"Date de début (AAAA-MM-JJ, UTC), pour kind=since."`
	Matches int    `json:"matches,omitempty" doc:"Nombre de matchs les plus récents, pour kind=last."`
}

// IsAll dit que la limite ne borne rien (genre « all » ou valeur zéro).
func (l HistoryLimit) IsAll() bool { return l.Kind == "" || l.Kind == HistoryLimitAll }

// Normalized valide la limite et la rend sous sa forme canonique : « tout » sans date ni nombre, une
// date réécrite AAAA-MM-JJ, un nombre de 1 à HistoryLimitMaxMatches. Les champs étrangers au genre sont
// refusés (une date avec le genre « last » est une erreur de saisie, pas une valeur à ignorer).
func (l HistoryLimit) Normalized() (HistoryLimit, error) {
	switch {
	case l.IsAll():
		if l.Since != "" || l.Matches != 0 {
			return HistoryLimit{}, fmt.Errorf("%w: « tout l'historique » ne porte ni date ni nombre", ErrInvalidHistoryLimit)
		}
		return HistoryLimit{Kind: HistoryLimitAll}, nil
	case l.Kind == HistoryLimitSince:
		if l.Matches != 0 {
			return HistoryLimit{}, fmt.Errorf("%w: « depuis le » ne porte pas de nombre de matchs", ErrInvalidHistoryLimit)
		}
		d, err := time.Parse(historyLimitDateLayout, strings.TrimSpace(l.Since))
		if err != nil {
			return HistoryLimit{}, fmt.Errorf("%w: date %q (attendu AAAA-MM-JJ)", ErrInvalidHistoryLimit, l.Since)
		}
		if d.After(time.Now().UTC()) {
			// Le jour courant (UTC) est permis ; une date postérieure ne porte sur aucun match.
			return HistoryLimit{}, fmt.Errorf("%w: date %s dans le futur", ErrInvalidHistoryLimit, l.Since)
		}
		return HistoryLimit{Kind: HistoryLimitSince, Since: d.Format(historyLimitDateLayout)}, nil
	case l.Kind == HistoryLimitLast:
		if l.Since != "" {
			return HistoryLimit{}, fmt.Errorf("%w: « derniers matchs » ne porte pas de date", ErrInvalidHistoryLimit)
		}
		if l.Matches < 1 || l.Matches > HistoryLimitMaxMatches {
			return HistoryLimit{}, fmt.Errorf("%w: %d matchs (de 1 à %d)", ErrInvalidHistoryLimit, l.Matches, HistoryLimitMaxMatches)
		}
		return HistoryLimit{Kind: HistoryLimitLast, Matches: l.Matches}, nil
	default:
		return HistoryLimit{}, fmt.Errorf("%w: genre %q", ErrInvalidHistoryLimit, l.Kind)
	}
}

// Key est la forme texte de la limite, rangée dans la base joueur avec la fin de l'historique : « all »,
// « since:2026-01-01 » ou « last:100 ». ParseHistoryLimitKey la relit.
func (l HistoryLimit) Key() string {
	switch l.Kind {
	case HistoryLimitSince:
		return HistoryLimitSince + ":" + l.Since
	case HistoryLimitLast:
		return fmt.Sprintf("%s:%d", HistoryLimitLast, l.Matches)
	default:
		return HistoryLimitAll
	}
}

// ParseHistoryLimitKey relit une forme texte de [HistoryLimit.Key]. Faux pour un texte qui n'en est pas
// une : l'appelant ne présume alors de rien.
func ParseHistoryLimitKey(key string) (HistoryLimit, bool) {
	kind, rest, _ := strings.Cut(strings.TrimSpace(key), ":")
	l := HistoryLimit{Kind: kind}
	switch kind {
	case HistoryLimitAll:
		if rest != "" {
			return HistoryLimit{}, false
		}
	case HistoryLimitSince:
		l.Since = rest
	case HistoryLimitLast:
		if _, err := fmt.Sscanf(rest, "%d", &l.Matches); err != nil {
			return HistoryLimit{}, false
		}
	default:
		return HistoryLimit{}, false
	}
	n, err := l.Normalized()
	if err != nil {
		return HistoryLimit{}, false
	}
	return n, true
}

// Excludes dit si l'entrée de la liste de l'API à la position `pos` (0 = la plus récente) et commencée à
// `startTime` (RFC 3339, vide ou illisible = inconnue) est hors de la limite. La liste est triée du plus
// récent au plus ancien : dès qu'une entrée est exclue, toutes les suivantes le sont. Une date inconnue
// n'exclut jamais (« depuis le » ne se décide pas sur ce qu'on ne sait pas).
func (l HistoryLimit) Excludes(pos int, startTime string) bool {
	switch l.Kind {
	case HistoryLimitLast:
		return pos >= l.Matches
	case HistoryLimitSince:
		since, err := time.Parse(historyLimitDateLayout, l.Since)
		if err != nil {
			return false
		}
		at, err := time.Parse(time.RFC3339, startTime)
		// La date zéro (« 0001-01-01 ») est la forme d'une date inconnue : elle n'exclut pas non plus.
		return err == nil && !at.IsZero() && at.UTC().Before(since)
	default:
		return false
	}
}

// CutIndex rend, pour une page de `count` entrées de la liste de l'API commençant à la position `start`
// (`startTime(i)` : le début de la i-ième entrée de la page), le nombre d'entrées qui précèdent la première
// que la limite exclut, et vrai quand elle en a exclu une. Sans entrée exclue : `count` et faux.
func (l HistoryLimit) CutIndex(start, count int, startTime func(i int) string) (int, bool) {
	for i := 0; i < count; i++ {
		if l.Excludes(start+i, startTime(i)) {
			return i, true
		}
	}
	return count, false
}

// Covers dit que l'historique parcouru sous la limite `l` contient tout ce que `want` demande : une fin
// d'historique rangée sous `l` reste vraie quand le joueur choisit `want`. « Tout » couvre tout ; deux
// dates ou deux nombres se comparent ; une date et un nombre ne se comparent pas (faux : la passe
// suivante reparcourt, les matchs connus sont sautés, et range la fin sous la nouvelle limite).
func (l HistoryLimit) Covers(want HistoryLimit) bool {
	switch {
	case l.IsAll():
		return true
	case want.IsAll():
		return false
	case l.Kind == HistoryLimitSince && want.Kind == HistoryLimitSince:
		return l.Since <= want.Since // AAAA-MM-JJ : l'ordre du texte est l'ordre des dates
	case l.Kind == HistoryLimitLast && want.Kind == HistoryLimitLast:
		return l.Matches >= want.Matches
	default:
		return false
	}
}
