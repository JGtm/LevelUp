package clips

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
)

// bounds.go — les bornes du clip et l'identité d'une demande.

// ClipWindow ramène les bornes d'un moment à la durée d'un clip, de [domain.ClipMinDurationMs] à
// [domain.ClipMaxDurationMs] : un moment plus court est allongé de sa fin, un moment plus long perd le début de sa
// marge (la fin, où se joue l'action, est gardée). ok faux : bornes inversées ou vides.
func ClipWindow(startMs, endMs int64) (start, end int64, ok bool) {
	if startMs < 0 || endMs <= startMs {
		return 0, 0, false
	}
	switch span := endMs - startMs; {
	case span < domain.ClipMinDurationMs:
		return startMs, startMs + domain.ClipMinDurationMs, true
	case span > domain.ClipMaxDurationMs:
		return endMs - domain.ClipMaxDurationMs, endMs, true
	}
	return startMs, endMs, true
}

// jobKey : la clé d'une demande, indépendante de la forme (courte ou complète) de l'identifiant du match.
func jobKey(titleSlug, matchID, momentID string) string {
	return titleSlug + "/" + title.FilmShortMatchID(matchID) + "/" + momentID
}

// jobID : l'identifiant d'une demande, sûr dans une URL, stable pour une même clé.
func jobID(titleSlug, matchID, momentID string) string {
	sum := sha256.Sum256([]byte(jobKey(titleSlug, matchID, momentID)))
	return hex.EncodeToString(sum[:8])
}

// maxMomentIDLen : la plus longue identité de moment acceptée (celle du détecteur est un hexadécimal court).
const maxMomentIDLen = 64

// validMomentID : l'identité d'un moment est un hexadécimal non vide et court ; elle entre dans un nom de fichier.
func validMomentID(id string) bool {
	if id == "" || len(id) > maxMomentIDLen {
		return false
	}
	return strings.Trim(id, "0123456789abcdefABCDEF") == ""
}
