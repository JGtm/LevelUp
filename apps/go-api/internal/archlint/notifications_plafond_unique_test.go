// Package archlint — notifications_plafond_unique_test.go : garde-rail « toute notification passe par le
// Service, donc par le plafond de la synchronisation ».
//
// POURQUOI. Le plafond de trois notifications par synchronisation (notifications/budget.go) se décide dans
// notifications.Service, point de passage commun des émetteurs d'après-sync (deltas, progression et coach,
// Prestige, médailles, rivaux, fin de synchronisation). Une écriture directe dans le dépôt des notifications
// ou dans le persister social contournerait la portée de synchronisation : une nouveauté partirait hors
// plafond, sans synthèse et sans relais mesuré.
//
// INTERDIT (hors tests) : appeler CreateNotification hors de internal/platform/duckdb/ et
// internal/persist/ ; écrire (Insert, MarkRead, MarkAllRead, Delete) sur un NotificationsRepo hors de
// internal/platform/duckdb/ et du Service. Les fichiers qui construisent un NotificationsRepo hors du
// paquet de stockage sont listés (lecture seule : dédoublonnage, journal du Parcours) ; une entrée
// nouvelle exige une date et une raison.
package archlint

import (
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// notificationsRepoReaders : fichiers (relatifs à apps/go-api) qui construisent un NotificationsRepo hors
// du paquet de stockage, avec la raison datée. Lecture seule : aucun d'eux n'écrit.
var notificationsRepoReaders = map[string]string{
	"internal/api/wire/ascension_journey.go":        "2026-12-14 : le journal du Parcours relit les paliers de classement",
	"internal/api/wire/ascension_journey_levels.go": "2026-12-14 : le journal du Parcours relit les niveaux de prestige",
	"internal/api/wire/post_sync_deltas.go":         "2026-12-14 : relecture des paliers récents (dédoublonnage des deltas)",
	"internal/api/wire/post_sync_progression.go":    "2026-12-14 : relecture des alertes récentes du coach (dédoublonnage)",
	"internal/api/wire/prestige_setup.go":           "2026-12-14 : relecture des événements de Prestige déjà notifiés (dédoublonnage)",
	"internal/api/wire/registry_notifications.go":   "2026-12-14 : construit le dépôt du Service (seul écrivain, via Service)",
}

var (
	notifRepoWrite = regexp.MustCompile(`\.(Insert|MarkRead|MarkUnread|MarkAllRead|Delete)\(`)
	notifRepoNew   = regexp.MustCompile(`NewNotificationsRepo\(`)
	notifCreate    = regexp.MustCompile(`\.CreateNotification\(`)
)

func TestNotificationsEcritesSeulementParLeService(t *testing.T) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller a échoué")
	}
	root := filepath.Join(filepath.Dir(thisFile), "..", "..")
	seenReaders := map[string]bool{}
	for _, dir := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			rel, _ := filepath.Rel(root, path)
			rel = filepath.ToSlash(rel)
			if strings.HasPrefix(rel, "internal/platform/duckdb/") || strings.HasPrefix(rel, "internal/archlint/") {
				return nil
			}
			src, rerr := os.ReadFile(path)
			if rerr != nil {
				return rerr
			}
			text := string(src)
			if notifCreate.MatchString(text) && !strings.HasPrefix(rel, "internal/persist/") {
				t.Errorf("%s appelle CreateNotification hors de platform/duckdb et persist : passer par notifications.Service", rel)
			}
			if notifRepoNew.MatchString(text) {
				if _, listed := notificationsRepoReaders[rel]; !listed {
					t.Errorf("%s construit un NotificationsRepo hors de l'allowlist datée : passer par notifications.Service", rel)
				}
				seenReaders[rel] = true
				if notifRepoWrite.MatchString(text) {
					t.Errorf("%s construit un NotificationsRepo et écrit (Insert/MarkRead/Delete) : le plafond ne le verrait pas", rel)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	for rel := range notificationsRepoReaders {
		if !seenReaders[rel] {
			t.Errorf("entrée d'allowlist inutile : %s ne construit plus de NotificationsRepo, la retirer", rel)
		}
	}
}
