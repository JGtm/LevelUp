// Package archlint — no_shared_writer_on_request_path_test.go : garde-rail « pas de writer
// partagé sur le chemin d'une requête HTTP » (plan sécurité du 2026-10-15, lot L5, C3-3).
//
// POURQUOI. Prendre le writer de la base partagée la bascule en écriture : les lecteurs de
// tout le site répondent 503 après 3 s. Une route /players qu'un compte peut rejouer en
// boucle (l'exclusion de match recalculait tout l'historique sous ce writer) devient un
// déni de service. Les écritures per-match passent par la file persist ; un calcul qui lit
// la base partagée la lit (Provider.Get / OpenReadForQuery) et n'écrit qu'en base joueur.
//
// CE QUI EST INTERDIT dans les paquets du chemin de requête (internal/api, internal/service)
// et dans les fichiers nommés de internal/sync qu'ils appellent : un appel direct à
// AcquireWriter, AcquireSharedWriterStandalone, AcquireMetadataWriterStandalone, ou aux
// aides qui les prennent pour le compte de l'appelant (RecalculatePlayerSessions), HORS de
// l'allowlist ci-dessous. L'analyse suit les appels directs ; un appel indirect par un autre
// paquet n'est pas vu : le recalcul « avec amis » (friends_recompute.go) est donc analysé
// lui-même.
package archlint

import (
	"go/ast"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// writerAcquiringCalls — noms d'appels qui prennent un writer partagé (ou de metadata).
var writerAcquiringCalls = map[string]bool{
	"AcquireWriter":                   true,
	"AcquireSharedWriterStandalone":   true,
	"AcquireMetadataWriterStandalone": true,
	"RecalculatePlayerSessions":       true,
	// NewSharedWriterAcquirer construit l'acquisition d'un writer partagé pour le compte de l'appelant
	// (sync/engine_acquire.go) : la prise a lieu à chaque appel de la fonction rendue, sur le chemin de
	// requête de l'appelant.
	"NewSharedWriterAcquirer": true,
}

// requestPathRoots — paquets dont le code tourne sous une requête HTTP. internal/importstore (stockage des
// services d'import, ajouté le 2026-11-12 quand les prises de writer ont quitté internal/service) en fait partie.
var requestPathRoots = []string{"internal/api", "internal/service", "internal/importstore"}

// requestPathExtraFiles — fichiers de internal/sync appelés directement par une requête.
var requestPathExtraFiles = []string{
	"internal/sync/match_recomputer.go",
	"internal/sync/friends_recompute.go",
}

// requestPathWriterAllowlist — fichier → nombre d'appels autorisés, avec la raison et la
// date. DÉCROISSANTE : une entrée dont le compte baisse doit être abaissée dans le même
// commit ; n'en ajouter qu'avec une justification datée.
var requestPathWriterAllowlist = map[string]struct {
	n      int
	reason string
}{
	// 2026-10-16 : routes d'administration (RequireAdmin) ou de protocole ouvrier (jeton
	// dédié), jamais /players ni anonymes.
	"internal/api/wire/registry_actions.go":                 {1, "reset des lying bits : action admin (RequireAdmin), single-flight"},
	"internal/api/wire/registry_asset_names_sweep.go":       {1, "balayage des noms d'assets : action admin, sérialisée"},
	"internal/api/wire/registry_build_queue_derivations.go": {1, "protocole ouvrier de rejeu (jeton dédié RequireWorkerToken) : dérivations d'un artefact déposé, writer pris par sync.NewSharedWriterAcquirer, attente bornée à acquireWriterDepot (8 s, constat C7), un artefact à la fois"},
	"internal/api/wire/registry_replay_generation_film.go":  {1, "2026-11-17 : file de génération à la demande (capacité GenerateReplays, bureau et poste de développement) : bit film absent posé depuis la goroutine de la file, jamais sous la requête, un film à la fois, attente bornée à 8 s"},
	"internal/api/wire/registry_kickoff_revision.go":        {1, "2026-11-18 : rattrapage du coup d'envoi de la base partagée au démarrage (tâche de fond du passage des révisions, ADR 0050), jamais sous une requête ; writer pris par sync.NewSharedWriterAcquirer en rafales courtes, un lot de matchs par rafale"},
	"internal/api/wire/registry_weapon_precision.go":        {1, "2026-12-12 : rattrapage de la précision par arme et des têtes au démarrage (tâche de fond à part, exceptDemo, jamais sous une requête) ; writer pris par sync.NewSharedWriterAcquirer en rafales courtes de 100 matchs, après lecture des artefacts hors de l'écrivain, une partie en cours l'écarte"},
	"internal/service/sync_jobs_recalc.go":                  {1, "POST /settings/sessions/recalculate : recalcul des sessions, réglage d'administration (extrait de settings.go le 2026-10-19, passé du handler au service des jobs de sync le 2026-11-12)"},
	// 2026-10-16 : import OpenSpartan, RequireAuth, un import à la fois par compte, fichier
	// validé avant la prise du writer (L5-4).
	// 2026-11-12 : les prises de writer de l'import OpenSpartan et de l'import depuis le site ont quitté
	// internal/service pour internal/importstore (ports de internal/port) ; mêmes raisons, comptes inchangés ou
	// abaissés (les quatre prises du writer partagé du recalcul d'après-import passent par un seul helper).
	"internal/importstore/openspartan_shared.go":          {1, "import OpenSpartan : writer pris après validation du fichier"},
	"internal/importstore/openspartan_post_import.go":     {2, "suite de l'import OpenSpartan : un import à la fois par compte"},
	"internal/service/openspartan_post_import_service.go": {1, "suite de l'import OpenSpartan : recalcul des sessions, un import à la fois par compte"},
	"internal/importstore/site.go":                        {1, "import depuis le site (lot L22.b, 2026-11-03) : writer pris après la vérification de l'archive, un import à la fois, lancé par l'utilisateur de l'application de bureau (capacité ImportFromSite, profil desktop seul)"},
	// 2026-10-17 : exclusion de match (PATCH …/matches/{id}/exclusion, RequireAuth). Le rejeu
	// LUSR v2 écrit l'état du joueur côté shared : décision D-6 du plan backlog 2026-10-16
	// (utilisateur) — le recalcul prend l'écrivain par RAFALES COURTES (sentinelle de reset, puis
	// les états du rejeu calculé en mémoire), jamais en continu, et les demandes concurrentes d'un
	// même joueur sont absorbées (coalesce.Runs). Remplace l'ancien contrat « jamais l'écrivain »
	// (TestMatchRecomputer_TakesTheSharedWriterInShortBurstsOnly).
	"internal/sync/match_recomputer.go": {1, "exclusion de match : rejeu LUSR v2 par rafales courtes, jamais en continu (D-6)"},
}

// writerCallSites rend, par fichier analysé, le nombre d'appels à une fonction de prise de writer.
func writerCallSites(src goSource) int {
	n := 0
	ast.Inspect(src.File, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		switch fn := call.Fun.(type) {
		case *ast.Ident:
			if writerAcquiringCalls[fn.Name] {
				n++
			}
		case *ast.SelectorExpr:
			if writerAcquiringCalls[fn.Sel.Name] {
				n++
			}
		}
		return true
	})
	return n
}

func requestPathWriterProblems(sources []goSource, allow map[string]struct {
	n      int
	reason string
}) []string {
	counts := map[string]int{}
	for _, src := range sources {
		if n := writerCallSites(src); n > 0 {
			counts[src.Rel] = n
		}
	}
	var out []string
	for rel, n := range counts {
		if limit := allow[rel].n; n > limit {
			out = append(out, rel+" : "+strconv.Itoa(n)+" prise(s) de writer, allowlist "+strconv.Itoa(limit))
		} else if n < limit {
			out = append(out, rel+" : "+strconv.Itoa(n)+" prise(s) < allowlist "+strconv.Itoa(limit)+" — ABAISSER l'entrée")
		}
	}
	for rel := range allow {
		if _, ok := counts[rel]; !ok {
			out = append(out, rel+" : plus aucune prise de writer — RETIRER l'entrée de l'allowlist")
		}
	}
	sort.Strings(out)
	return out
}

func TestNoSharedWriterOnRequestPath(t *testing.T) {
	sources := goSourcesUnder(t, requestPathRoots...)
	for _, f := range requestPathExtraFiles {
		dir := f[:strings.LastIndex(f, "/")]
		for _, src := range goSourcesUnder(t, dir) {
			if src.Rel == f {
				sources = append(sources, src)
			}
		}
	}
	if problems := requestPathWriterProblems(sources, requestPathWriterAllowlist); len(problems) > 0 {
		t.Errorf("prise du writer partagé sur le chemin d'une requête HTTP hors allowlist (bascule en écriture "+
			"de toute la base = 503 pour les lecteurs) : lire par Provider.Get / OpenReadForQuery et écrire en base "+
			"joueur, ou justifier l'entrée (date + raison) :\n  %s", strings.Join(problems, "\n  "))
	}
}

func TestRequestPathWriterGuardDetectsDefects(t *testing.T) {
	bad := parseGoSnippet(t, "internal/service/x.go", `package service
func f() { _, _, _ = AcquireSharedWriterStandalone(nil, nil, ""); p.AcquireWriter(nil) }`)
	if got := requestPathWriterProblems([]goSource{bad}, nil); len(got) != 1 {
		t.Fatalf("deux prises de writer non signalées : %v", got)
	}
	clean := parseGoSnippet(t, "internal/service/y.go", `package service
func f() { _, _, _ = acquireSharedReaderStandalone(nil, nil, "") }`)
	if got := requestPathWriterProblems([]goSource{clean}, nil); len(got) != 0 {
		t.Fatalf("faux positif : %v", got)
	}
}
