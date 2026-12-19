// Package api — registry_build_queue.go : runners de la FILE DURABLE de
// construction et du protocole ouvrier (piste F §1/§2/§4bis).
//
// LA FRONTIÈRE DE SÉCURITÉ EST ICI. EnqueueReplayBuild est le seul endroit du
// système où les tokens Halo servent pour un travail délégué : il résout le
// MANIFESTE du film (authentifié) et dépose les URL CDN PRÉ-SIGNÉES (non
// authentifiées) dans le job. Tout ce que l'ouvrier verra jamais, c'est ça.
// Déplacer cette résolution chez l'ouvrier lui imposerait un token Halo et
// ruinerait le découpage — c'est la ligne à ne pas franchir.
//
// Tous les runners dégradent proprement quand le store monitoring n'est pas
// ouvert (erreur explicite, jamais de panic) : sans lui, il n'y a pas de file, et
// le rejeu retombe sur son chemin local existant.
package wire

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"levelup/go-api/internal/domain"
	titlePkg "levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/observability"
	"levelup/go-api/internal/ops"
	"levelup/go-api/internal/platform/duckdb"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/replaybuild"
	syncpkg "levelup/go-api/internal/sync"
)

// replayManifestRPS : débit de résolution des manifestes de film. Très
// conservateur — une mise en file est un geste unitaire d'admin ou de post-sync,
// jamais une rafale.
const replayManifestRPS = 3

// EnqueueReplayBuild met en file la construction du rejeu 2D d'un match, travail
// RÉSOLU compris (URL CDN pré-signées de tous les morceaux du film).
//
// Rend (job, créé). créé=false quand le même match est déjà en file ou en cours :
// re-cliquer ne double pas le travail.
//
// Un film absent côté serveur (~29 % du corpus, ils expirent) est une ERREUR de
// mise en file, pas un job qui échouera plus tard chez l'ouvrier : mieux vaut le
// dire tout de suite à celui qui clique.
//
// C'est la mise en file de l'ACTION ADMIN : priorité de rattrapage (domain.BuildPriorityRattrapage).
// Le fil de l'eau post-sync passe par [ServiceRegistry.EnqueueReplayBuildJob], qui porte la sienne.
func (r *ServiceRegistry) EnqueueReplayBuild(ctx context.Context, titleSlug, matchID string) (domain.BuildQueueJob, bool, error) {
	return r.enqueueReplayBuild(ctx, titleSlug, matchID, domain.BuildPriorityRattrapage)
}

// enqueueReplayBuild est la mise en file commune, à la priorité donnée.
func (r *ServiceRegistry) enqueueReplayBuild(ctx context.Context, titleSlug, matchID string, priority int) (domain.BuildQueueJob, bool, error) {
	if r.monitoringStore == nil {
		return domain.BuildQueueJob{}, false, fmt.Errorf("file de construction indisponible (store monitoring non ouvert)")
	}
	// L'IDENTITÉ ET LES FAITS SE LISENT ICI, ET C'EST LE SEUL ENDROIT OÙ ILS PEUVENT L'ÊTRE :
	// l'ouvrier n'a pas de base, et le job est tout ce qu'il recevra jamais. Deux SELECT
	// courts sous les handles data-quality, relâchés AVANT la résolution réseau du manifeste
	// (même geste que RunReplayBuild — on ne tient pas une lecture shared pendant un
	// aller-retour réseau). readReplayJobInputs porte ce contrat et le seam qui l'exerce sans base.
	fullID, names, facts, err := r.readReplayJobInputs(ctx, titleSlug, matchID)
	if err != nil {
		return domain.BuildQueueJob{}, false, err
	}

	chunks, err := r.resolveFilmChunkURLs(ctx, fullID)
	if err != nil {
		return domain.BuildQueueJob{}, false, err
	}

	payload := &domain.BuildQueuePayload{
		MatchID:   fullID,
		ShortID:   titlePkg.FilmShortMatchID(fullID),
		TitleSlug: titleSlug,
		MapNames:  names,
		Chunks:    chunks,
	}
	// DES FAITS VIDES NE SONT PAS UNE ERREUR DE MISE EN FILE : un film du cache dont le match
	// n'est pas au registre se construit quand même, seulement appauvri. On le DIT (règle n°3 :
	// jamais de dégradation muette) et on n'embarque rien plutôt qu'un objet vide.
	if !facts.Empty() {
		payload.Facts = &facts
	} else {
		monitoringLog.WarnContext(ctx, "build queue: aucun fait de match à embarquer — "+
			"l'artefact sortira sans actions d'objectif, sans zones de mode, sans socles de "+
			"drapeau et sans compteurs de joueur",
			"match_id", fullID, "title", titleSlug)
	}

	job, created, err := r.monitoringStore.EnqueueBuildJob(ctx, ops.EnqueueBuildJobRequest{
		JobType:   string(domain.JobTypeReplayBuild),
		TitleSlug: titleSlug,
		MatchID:   fullID,
		Payload:   payload,
		Priority:  priority,
	})
	if err != nil {
		return domain.BuildQueueJob{}, false, err
	}
	if created {
		observability.IncCounter("build_queue_replay_enqueued_total")
		observability.ReportMatchStep(titleSlug, fullID, domain.MatchStepReplayEnqueued, "")
		monitoringLog.InfoContext(ctx, "build queue: rejeu 2D mis en file",
			"job_id", job.JobID, "match_id", fullID, "title", titleSlug, "chunks", len(chunks),
			"faits", !facts.Empty(), "joueurs", len(facts.Players), "variante", facts.GameVariantName)
	}
	return job, created, nil
}

// ReplayPlacement rend la décision courante « où se construit un rejeu », lue au
// moment de l'appel (le réglage vit dans app_settings, éditable sans redémarrage).
//
// UN SEUL POINT DE DÉCISION, TROIS APPELANTS : le fil de l'eau post-sync
// (replayartifacts.Hook.Placement), l'action admin (ce runner), et — délibérément
// PAS — le CLI de backfill, outil d'opérateur qui garde son chemin direct.
func (r *ServiceRegistry) ReplayPlacement(ctx context.Context) replaybuild.Placement {
	setting := ""
	if r.settingsStore != nil {
		if s, _ := r.settingsStore.Load(); s != nil {
			setting = strings.TrimSpace(s.ReplayBuildLocation)
		}
	}
	p, err := replaybuild.DecidePlacement(setting, replaybuild.PlacementEnv{
		Production:       r.cfg.IsProduction(),
		WorkerConfigured: strings.TrimSpace(r.cfg.BuildWorkerToken) != "",
	})
	replaybuild.LogPlacement(ctx, "admin", p, err)
	return p
}

// errReplayTooLarge : le dernier rejeu construit pour ce match a été refusé pour sa taille.
var errReplayTooLarge = errors.New("rejeu refusé pour sa taille, pas de relance automatique")

// EnqueueReplayBuildJob est la forme attendue par le fil de l'eau post-sync
// (replayartifacts.EnqueueFunc) : le job et l'idempotence ne l'intéressent pas,
// seulement le fait que la mise en file ait abouti, à la priorité que la sélection a posée.
//
// UN REJEU REFUSÉ POUR SA TAILLE NE SE RELANCE PAS ICI : le match n'a pas d'artefact, donc le rattrapage le
// reproposerait à chaque cycle, et l'ouvrier le reconstruirait pour le même refus. L'action admin
// ([ServiceRegistry.EnqueueReplayBuild]) garde le droit de le relancer.
func (r *ServiceRegistry) EnqueueReplayBuildJob(ctx context.Context, titleSlug, matchID string, priority int) error {
	if r.monitoringStore != nil {
		code, err := r.monitoringStore.LastBuildJobErrorCode(ctx, string(domain.JobTypeReplayBuild), titleSlug, matchID)
		if err != nil {
			// Une lecture ratée ne prive pas un match de son rejeu : au pire, une construction de trop.
			monitoringLog.WarnContext(ctx, "build queue: dernier job du match illisible — mise en file maintenue",
				"match_id", matchID, "title", titleSlug, "err", err)
		}
		if code == domain.BuildJobErrorCodeArtifactTooLarge {
			return fmt.Errorf("%w (match %s)", errReplayTooLarge, matchID)
		}
	}
	_, _, err := r.enqueueReplayBuild(ctx, titleSlug, matchID, priority)
	return err
}

// filmChunkResolver est la SEULE opération Halo de la mise en file : résoudre le
// manifeste d'un film (authentifié) et rendre les références de ses morceaux (URL CDN
// pré-signées). Extrait en interface pour que la frontière soit exerçable sans réseau
// (cf. registry_build_queue_test.go, volet A) ; le seul implémenteur de production est
// *syncpkg.HaloAPIClient, construit à la volée depuis les tokens.
type filmChunkResolver interface {
	GetFilmChunkURLs(ctx context.Context, matchID string) ([]syncpkg.FilmChunkRef, bool, error)
}

// resolveFilmChunkURLs résout le manifeste du film et rend les URL pré-signées de
// ses morceaux. C'est LE geste qui exige les tokens — et le seul. Le seam
// r.replayFilmResolver (nil en production) court-circuite la construction du client
// pour que les tests exercent la frontière sans réseau.
func (r *ServiceRegistry) resolveFilmChunkURLs(ctx context.Context, matchID string) ([]domain.BuildQueueChunk, error) {
	resolver := r.replayFilmResolver
	if resolver == nil {
		tokens, err := r.haloTokensForDrain(ctx)
		if err != nil {
			return nil, fmt.Errorf("résolution du manifeste de film: %w", err)
		}
		resolver = syncpkg.NewHaloAPIClient(tokens.SpartanToken, tokens.ClearanceToken, replayManifestRPS)
	}
	return chunksFromResolver(ctx, resolver, matchID)
}

// chunksFromResolver mappe les références de morceaux du manifeste en travail de job
// (URL pré-signées). Séparé de la construction du client — donc de tout token — pour
// être testable avec un résolveur mocké. Un film absent/expiré côté serveur (~29 % du
// corpus) est une ERREUR de mise en file, dite tout de suite à celui qui clique.
func chunksFromResolver(ctx context.Context, resolver filmChunkResolver, matchID string) ([]domain.BuildQueueChunk, error) {
	refs, found, err := resolver.GetFilmChunkURLs(ctx, matchID)
	if err != nil {
		return nil, fmt.Errorf("résolution du manifeste de film: %w", err)
	}
	if !found || len(refs) == 0 {
		return nil, fmt.Errorf("film absent ou expiré côté serveur pour %s — rien à construire", matchID)
	}
	out := make([]domain.BuildQueueChunk, 0, len(refs))
	for _, ref := range refs {
		out = append(out, domain.BuildQueueChunk{
			Index: ref.Index, ChunkType: ref.ChunkType,
			StartMS: ref.StartMS, DurationMS: ref.DurationMS, URL: ref.URL,
		})
	}
	return out, nil
}

// readReplayJobInputs lit l'identité (match_id complet + noms de carte candidats) et
// les faits d'un match pour la mise en file : deux SELECT courts sous les handles
// data-quality, relâchés au retour (defer) AVANT que l'appelant ne parte résoudre le
// manifeste sur le réseau. Une erreur d'identité est fatale à la mise en file ; des
// faits illisibles dégradent (facts vide), jamais fatals — même contrat que
// RunReplayBuild. Le seam r.replayJobFactsFn (nil en production) l'exerce sans base.
func (r *ServiceRegistry) readReplayJobInputs(ctx context.Context, titleSlug, matchID string) (string, []string, port.MatchFacts, error) {
	if r.replayJobFactsFn != nil {
		return r.replayJobFactsFn(ctx, titleSlug, matchID)
	}
	h, err := r.dataQualityHandles(ctx, titleSlug)
	if err != nil {
		return "", nil, port.MatchFacts{}, err
	}
	defer h.Close()
	fullID, names, err := replayMatchIdentity(ctx, duckdb.NewReplayRegistryRepo(h.Shared, h.Meta), matchID)
	if err != nil {
		return "", nil, port.MatchFacts{}, err
	}
	return fullID, names, replayMatchFacts(ctx, duckdb.NewReplayFactsRepo(h.Shared), fullID), nil
}

// StoreBuildArtifact valide l'artefact rendu par un ouvrier et le range à la
// place canonique du match. C'est le dernier maillon du transport : l'ouvrier
// pousse, le web valide et RANGE (piste F §1).
//
// L'IDENTITÉ DU MATCH VIENT DU JOB, JAMAIS DU FICHIER. Le job dit quel match cet
// ouvrier a le droit d'écrire ; l'artefact doit s'y conformer (sinon refus).
// C'est ce qui empêche un dépôt d'atterrir sous le nom d'un autre match.
func (r *ServiceRegistry) StoreBuildArtifact(ctx context.Context, jobID, workerID string, blob []byte) (domain.BuildArtifactReceipt, error) {
	if r.monitoringStore == nil {
		return domain.BuildArtifactReceipt{}, fmt.Errorf("file de construction indisponible (store monitoring non ouvert)")
	}
	job, err := r.monitoringStore.ClaimedBuildJob(ctx, jobID, workerID)
	if err != nil {
		observability.IncCounter("build_queue_artifacts_rejected_not_claimed_total")
		return domain.BuildArtifactReceipt{}, err
	}
	slug := job.TitleSlug
	if slug == "" {
		slug = titlePkg.DefaultSlug
	}
	stored, err := replaybuild.StoreArtifact(ctx, r.cfg.RepoRoot, slug, job.MatchID, blob)
	if err != nil {
		if errors.Is(err, domain.ErrBuildArtifactInvalid) {
			observability.IncCounter("build_queue_artifacts_rejected_invalid_total")
		} else {
			observability.IncCounter("build_queue_artifacts_rejected_write_total")
		}
		return domain.BuildArtifactReceipt{}, err
	}
	observability.IncCounter("build_queue_artifacts_received_total")
	observability.ReportMatchStep(slug, job.MatchID, domain.MatchStepArtifactStored, "worker")
	observability.AddInt("build_queue_artifact_bytes_total", int64(stored.Bytes))
	monitoringLog.InfoContext(ctx, "build queue: artefact reçu et rangé",
		"job_id", jobID, "worker_id", workerID, "match_id", job.MatchID, "title", slug,
		"bytes", stored.Bytes, "tracks", stored.Tracks, "path", stored.Path)
	// L'ARTEFACT EST RANGÉ : les dérivations se déclenchent ICI AUSSI (constat A1). Avant le
	// 2026-09-06, elles n'étaient câblées que sur la cuisson locale — or `local` est REFUSÉ en
	// production par construction : le jour de l'activation de l'ouvrier distant,
	// `match_usage_*`, `match_bomb_stats` et `real_start_time` seraient restés vides sans
	// qu'aucun compteur ne le dise. Best-effort : le reçu part quoi qu'il arrive.
	r.deriverArtefactRange(ctx, slug, job.MatchID, stored.Path)
	return domain.BuildArtifactReceipt{
		JobID: jobID, MatchID: job.MatchID,
		Bytes: stored.Bytes, SchemaVersion: stored.SchemaVersion,
	}, nil
}

// ClaimBuildJob prend le prochain job pour un ouvrier (protocole ouvrier).
func (r *ServiceRegistry) ClaimBuildJob(ctx context.Context, workerID, hostname, version string) (*domain.BuildQueueJob, error) {
	if r.monitoringStore == nil {
		return nil, fmt.Errorf("file de construction indisponible (store monitoring non ouvert)")
	}
	job, err := r.monitoringStore.ClaimBuildJob(ctx, workerID, hostname, version)
	if err == nil && job != nil {
		observability.ReportMatchStep(job.TitleSlug, job.MatchID, domain.MatchStepReplayClaimed, "")
	}
	return job, err
}

// CompleteBuildJob enregistre le résultat d'un job (protocole ouvrier).
//
// LE COMPTE RENDU EST LE POINT FINAL, PAS LE POINT DE PASSAGE. Un job de
// construction de rejeu ne peut être déclaré RÉUSSI que si son artefact est
// arrivé et porte la version de schéma courante : c'est le fichier qui fait foi,
// pas la parole de l'ouvrier. Un succès annoncé sans artefact est REFUSÉ (409) ;
// le job reste `running`, son bail expire, et il repart en file — mécanique déjà
// livrée, rien à ajouter pour que le travail ne se perde pas.
func (r *ServiceRegistry) CompleteBuildJob(ctx context.Context, req ops.CompleteBuildJobRequest) error {
	if r.monitoringStore == nil {
		return fmt.Errorf("file de construction indisponible (store monitoring non ouvert)")
	}
	if err := r.requireArtifactBeforeSuccess(ctx, req); err != nil {
		return err
	}
	if err := r.monitoringStore.CompleteBuildJob(ctx, req); err != nil {
		return err
	}
	if req.Succeeded {
		observability.IncCounter("build_queue_jobs_succeeded_total")
	} else {
		observability.IncCounter("build_queue_jobs_failed_total")
	}
	return nil
}

// requireArtifactBeforeSuccess refuse un compte rendu de SUCCÈS dont l'artefact
// n'est pas là. Ne concerne que les jobs de construction de rejeu — les autres
// types de travail n'ont pas de fichier à produire.
//
// La preuve est le FICHIER à la place canonique, avec la bonne version de schéma
// (replaybuild.ArtifactUpToDate) : un artefact d'une version antérieure ne vaut
// pas mieux qu'une absence, il faut le reconstruire.
func (r *ServiceRegistry) requireArtifactBeforeSuccess(ctx context.Context, req ops.CompleteBuildJobRequest) error {
	if !req.Succeeded {
		return nil
	}
	job, err := r.monitoringStore.ClaimedBuildJob(ctx, req.JobID, req.WorkerID)
	if err != nil {
		return err // ErrBuildJobNotClaimed → 409, même refus que le rendu périmé
	}
	if job.JobType != string(domain.JobTypeReplayBuild) {
		return nil
	}
	slug := job.TitleSlug
	if slug == "" {
		slug = titlePkg.DefaultSlug
	}
	path := r.cfg.PathResolver().ReplayArtifactPath(slug, job.MatchID)
	if replaybuild.ArtifactUpToDate(path) {
		return nil
	}
	observability.IncCounter("build_queue_complete_without_artifact_total")
	monitoringLog.WarnContext(ctx, "build queue: succès annoncé sans artefact — refusé",
		"job_id", req.JobID, "worker_id", req.WorkerID, "match_id", job.MatchID, "path", path)
	return fmt.Errorf("%w (aucun artefact à jour reçu pour %s)", ops.ErrBuildJobNotClaimed, job.MatchID)
}

// HeartbeatBuildWorker enregistre un battement d'ouvrier (protocole ouvrier).
func (r *ServiceRegistry) HeartbeatBuildWorker(ctx context.Context, req ops.HeartbeatRequest) error {
	if r.monitoringStore == nil {
		return fmt.Errorf("file de construction indisponible (store monitoring non ouvert)")
	}
	return r.monitoringStore.HeartbeatBuildWorker(ctx, req)
}

// BuildQueueReport agrège la file et les ouvriers pour le dashboard admin.
// Enabled dit si le protocole ouvrier est ouvert (jeton configuré) : sans lui, la
// file peut se remplir mais personne ne viendra la vider — l'admin doit le voir.
func (r *ServiceRegistry) BuildQueueReport(ctx context.Context, limit int) (domain.AdminBuildQueueResponse, error) {
	if r.monitoringStore == nil {
		return domain.AdminBuildQueueResponse{
			GeneratedAt: time.Now().UTC().Format(time.RFC3339),
			Jobs:        []domain.BuildQueueJob{},
			Workers:     []domain.BuildQueueWorker{},
			MatchDelays: []domain.MatchDelay{},
		}, nil
	}
	resp, err := r.monitoringStore.BuildQueueReport(ctx, limit)
	if err != nil {
		return resp, err
	}
	resp.Enabled = strings.TrimSpace(r.cfg.BuildWorkerToken) != ""
	return resp, r.attachMatchDelays(ctx, &resp)
}

// reclaimBuildQueue rend à la file les jobs dont le bail a expiré. Greffé sur la
// boucle de flush monitoring (pas un cron de plus) : la reprise doit se voir même
// quand plus aucun ouvrier vivant ne vient déclencher un claim.
func (r *ServiceRegistry) reclaimBuildQueue(ctx context.Context) {
	if r.monitoringStore == nil {
		return
	}
	n, err := r.monitoringStore.ReclaimExpiredBuildJobs(ctx)
	if err != nil {
		monitoringLog.WarnContext(ctx, "build queue: reprise des bails expirés échouée (best-effort)", "err", err)
		return
	}
	if n > 0 {
		observability.AddInt("build_queue_jobs_reclaimed_total", int64(n))
	}
}
