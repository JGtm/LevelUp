// Package ops — resources.go : helpers PURS du monitoring ressources (A5,
// DC-4) : runtime Go, tailles de fichiers DB + WAL, statut disque (seuils
// nommés A5.3 — VPS 2 Go RAM / disque serré, pièges BuildKit/restic connus).
package ops

import (
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"runtime"
	"strings"
	"time"

	"levelup/go-api/internal/domain"
)

// Seuils disque A5.3 (nommés, jamais de littéral chez les callers).
// Deux familles COMBINÉES (pire des deux gagne) :
//   - plancher ABSOLU d'espace libre (fin de partie sur tout disque) ;
//   - POURCENTAGE d'occupation (alerte précoce sur un disque qui se remplit —
//     ajouté après l'incident disque-plein VPS du 2026-07-13 : à 82 % le
//     2026-07-07, seuls les seuils absolus étaient loin, aucune alerte), MAIS
//     seulement quand il reste aussi peu d'espace en Go : sur un disque de 1 To,
//     86 % d'occupation laissent 140 Go libres et ne méritent aucune alerte.
const (
	// DiskFreeWarnBytes : en-dessous, statut warn (2 Go).
	DiskFreeWarnBytes = 2 << 30
	// DiskFreeCriticalBytes : en-dessous, statut critical (500 Mo).
	DiskFreeCriticalBytes = 500 << 20
	// DiskUsedWarnPercent : au-delà de 80 % d'occupation, statut warn.
	DiskUsedWarnPercent = 80.0
	// DiskUsedCriticalPercent : au-delà de 90 % d'occupation, statut critical.
	DiskUsedCriticalPercent = 90.0
	// DiskPercentWarnFreeBelowBytes : le seuil en pourcentage ne déclenche warn que si l'espace libre est
	// strictement sous 20 Go (profil de l'incident VPS : 82 % pour 18 Go libres).
	DiskPercentWarnFreeBelowBytes = 20 << 30
	// DiskPercentCriticalFreeBelowBytes : le seuil en pourcentage ne déclenche critical que si l'espace libre est
	// strictement sous 10 Go.
	DiskPercentCriticalFreeBelowBytes = 10 << 30
)

// EvaluateDiskStatus mappe (libre, total) vers ok/warn/critical (A5.3).
// totalBytes == 0 (info indisponible) → seuls les seuils absolus s'appliquent.
// Le pourcentage ne compte que combiné à un espace libre en Go sous son seuil.
func EvaluateDiskStatus(freeBytes, totalBytes uint64) string {
	usedPct := DiskUsedPercent(freeBytes, totalBytes)
	pctCritical := usedPct >= DiskUsedCriticalPercent && freeBytes < DiskPercentCriticalFreeBelowBytes
	pctWarn := usedPct >= DiskUsedWarnPercent && freeBytes < DiskPercentWarnFreeBelowBytes
	switch {
	case freeBytes < DiskFreeCriticalBytes || pctCritical:
		return domain.FreshnessStatusCritical
	case freeBytes < DiskFreeWarnBytes || pctWarn:
		return domain.FreshnessStatusWarn
	default:
		return domain.FreshnessStatusOK
	}
}

// DiskUsedPercent calcule le pourcentage d'occupation (0 si total inconnu).
func DiskUsedPercent(freeBytes, totalBytes uint64) float64 {
	if totalBytes == 0 || freeBytes > totalBytes {
		return 0
	}
	return float64(totalBytes-freeBytes) / float64(totalBytes) * 100
}

// CollectRuntimeStats lit l'état runtime Go du process (DC-4).
func CollectRuntimeStats() domain.ResourceRuntime {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return domain.ResourceRuntime{
		Goroutines:     runtime.NumGoroutine(),
		HeapAllocBytes: m.HeapAlloc,
		HeapSysBytes:   m.HeapSys,
		SysBytes:       m.Sys,
		NumGC:          m.NumGC,
	}
}

// DBFileSize retourne la taille d'une base + de son WAL adjacent (0 si absents).
// Best-effort : un fichier manquant (base pas encore créée) n'est pas une erreur
// et reste silencieux ; en revanche une erreur NON-ENOENT (permission, IO —
// symptôme d'un déploiement mal configuré) est LOGGÉE, jamais avalée.
func DBFileSize(name, path string) domain.ResourceDBFile {
	return domain.ResourceDBFile{
		Name:      name,
		Path:      path,
		SizeBytes: statSizeOrLog(name, path),
		WalBytes:  statSizeOrLog(name+" (wal)", path+".wal"),
	}
}

// statSizeOrLog retourne la taille d'un fichier, 0 s'il est absent (silencieux),
// et logge toute autre erreur de stat (permission/IO) au lieu de l'avaler.
func statSizeOrLog(name, path string) int64 {
	info, err := os.Stat(path)
	if err == nil {
		return info.Size()
	}
	if !errors.Is(err, fs.ErrNotExist) {
		slog.Warn("resources: taille de base illisible (déploiement mal configuré ?)",
			"module", "monitoring", "name", name, "path", path, "err", err)
	}
	return 0
}

// DirTotalSize agrège récursivement la taille d'un répertoire (players/ d'un
// titre). Best-effort : entrées illisibles ignorées.
func DirTotalSize(root string) int64 {
	var total int64
	entries, err := os.ReadDir(root)
	if err != nil {
		return 0
	}
	for _, e := range entries {
		full := root + string(os.PathSeparator) + e.Name()
		if e.IsDir() {
			total += DirTotalSize(full)
			continue
		}
		if info, err := e.Info(); err == nil {
			total += info.Size()
		}
	}
	return total
}

// FilmFactsInventory mesure, sur UN dossier PLAT, ce que les faits persistés d'un titre
// occupent : nombre de fichiers, octets, plus vieux et plus récent (M4-D1, décision V17 du
// PLAN_DECODEUR_FILM).
//
// # UN SEUL NIVEAU, ET UNE SEULE EXTENSION
//
// `os.ReadDir` sans récursion — le dossier est plat par construction
// (`PathResolver.FilmFactsDir`). Seuls les fichiers en `title.ExtensionFilmFacts` comptent :
// un temporaire abandonné par une écriture atomique interrompue n'est pas un fait, et le
// compter ferait mentir la mesure.
//
// # BEST-EFFORT, MAIS JAMAIS SILENCIEUX
//
// Dossier absent = rien n'a encore été cuit : la mesure est un zéro légitime, sans log. Toute
// autre erreur (permission, IO) est LOGGÉE — même règle que `statSizeOrLog`, et pour la même
// raison : une table de tailles nulles a l'air d'un rendu cassé, pas d'un déploiement cassé.
func FilmFactsInventory(titleSlug, dir, extension string) domain.ResourceFilmFacts {
	out := domain.ResourceFilmFacts{TitleSlug: titleSlug, Path: dir}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			slog.Warn("resources: dossier des faits de film illisible",
				"module", "monitoring", "title_slug", titleSlug, "path", dir, "err", err)
		}
		return out
	}
	var oldest, newest time.Time
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), extension) {
			continue
		}
		info, infoErr := e.Info()
		if infoErr != nil {
			slog.Warn("resources: fait de film illisible",
				"module", "monitoring", "title_slug", titleSlug, "name", e.Name(), "err", infoErr)
			continue
		}
		out.Files++
		out.SizeBytes += info.Size()
		if mod := info.ModTime().UTC(); oldest.IsZero() || mod.Before(oldest) {
			oldest = mod
		}
		if mod := info.ModTime().UTC(); newest.IsZero() || mod.After(newest) {
			newest = mod
		}
	}
	if !oldest.IsZero() {
		out.OldestAt, out.NewestAt = oldest.Format(time.RFC3339), newest.Format(time.RFC3339)
	}
	return out
}
