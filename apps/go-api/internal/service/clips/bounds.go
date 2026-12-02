package clips

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"levelup/go-api/internal/domain/title"
)

// bounds.go — les bornes du clip et l'identité d'une demande.

// validBounds : les bornes d'un moment sont un intervalle non vide du film. La durée du clip (de 8 à 20 s) n'est pas
// décidée ici : la page de rendu applique ses règles de durée aux bornes du moment.
func validBounds(startMs, endMs int64) bool {
	return startMs >= 0 && endMs > startMs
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
