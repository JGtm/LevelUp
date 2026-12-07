// Package replayshare range les rejeux 2D générés dans un dossier PARTAGÉ entre plusieurs
// serveurs (réglage `replay_artifacts_dir`) et rend le geste de nettoyage `levelup replay prune`.
//
// RANGEMENT : <dossier>/<titre>/<empreinte des couches>/. L'empreinte désigne ce que le décodeur
// de film applique : une version différente d'une couche de décodage (source, profil, grammaire,
// faits de kills, faits d'objectifs) donne un autre dossier, donc deux versions cohabitent sans
// s'écraser. Les revisions viennent de la brique du décodeur (`replay.RevisionsCourantesDesCouches`) ;
// rien n'est inventé ici.
//
// LA COUCHE DE PUBLICATION N'ENTRE PAS DANS L'EMPREINTE. Elle bouge à chaque montée de schéma, et
// c'est ce cas que la republication depuis les faits sert en place (replaybuild.VerdictRepublier,
// même exclusion que `decodageIntact`) : l'inclure déplacerait tout le parc à chaque montée de
// schéma et rendrait la republication inatteignable.
package replayshare

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

const (
	// dirPrefix préfixe chaque dossier d'empreinte : prune ne touche que les noms de cette forme,
	// jamais un dossier étranger que l'utilisateur aurait mis dans le dossier partagé.
	dirPrefix = "couches-"
	// dirHexLen : nombre de chiffres hexadécimaux conservés de l'empreinte.
	dirHexLen = 12
	// publicationFamily : la famille que l'empreinte ignore (cf. l'en-tête du paquet).
	publicationFamily = "publication"
)

var dirNameRe = regexp.MustCompile(`^` + dirPrefix + `[0-9a-f]{` + strconv.Itoa(dirHexLen) + `}$`)

// Fingerprint rend le nom du dossier d'empreinte du binaire courant, ex. `couches-0123456789ab`.
func Fingerprint() string { return fingerprintOf(replay.RevisionsCourantesDesCouches()) }

// fingerprintOf calcule l'empreinte d'une table famille -> révision, indépendamment de l'ordre des
// entrées et sans la famille de publication.
func fingerprintOf(revisions map[string]string) string {
	lines := make([]string, 0, len(revisions))
	for family, rev := range revisions {
		if family == publicationFamily {
			continue
		}
		lines = append(lines, family+"="+rev)
	}
	sort.Strings(lines)
	sum := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return dirPrefix + hex.EncodeToString(sum[:])[:dirHexLen]
}

// IsFingerprintDir dit si name a la forme d'un dossier d'empreinte.
func IsFingerprintDir(name string) bool { return dirNameRe.MatchString(name) }
