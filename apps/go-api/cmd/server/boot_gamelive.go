// boot_gamelive.go : la vérification rapide des nouveaux matchs pendant que le jeu tourne sur le poste
// (internal/sync/gamelive). Déclarée au SEUL profil desktop (taskGameLiveCheck, ADR 0044 D-5) et armée
// seulement quand la détection du jeu l'est (capacité GameProcessWatch) : sans elle, le jeu n'est jamais
// « lancé » et la boucle n'aurait rien à faire.
//
// ORDRE : après `startWatcher` et `launchGameWatch` (main.go). La porte de déduplication du planificateur est
// posée par le démarrage du suivi, et la boucle lit l'état du jeu que tient la détection.
package main

import (
	"context"
	"log/slog"
	"sort"

	"levelup/go-api/internal/config"
	"levelup/go-api/internal/domain"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/platform/auth"
	"levelup/go-api/internal/platform/gameproc"
	"levelup/go-api/internal/service/playerdirectory"
	syncpkg "levelup/go-api/internal/sync"
	"levelup/go-api/internal/sync/gamelive"
	"levelup/go-api/internal/sync/inflight"
)

// launchGameLiveCheck lance la boucle de vérification rapide, sous le contexte des tâches de fond et dans
// leur groupe d'attente (l'arrêt l'annule puis l'attend avant la fermeture des bases). Sans capacité, sans
// détection du jeu armée, sans pool de jetons ou sous un profil qui coupe la tâche, rien n'est lancé.
func launchGameLiveCheck(st *bootState) {
	if !st.cfg.Capabilities.GameProcessWatch || st.gameWatcher == nil || st.autoScheduler == nil ||
		st.autoSyncPool == nil || st.boot == nil {
		return
	}
	cfg := st.cfg
	history := newWatcherMatchFetcher(st.autoSyncPool)
	syncer := newWatcherSyncTrigger(cfg, watcherDeps{autoScheduler: st.autoScheduler, haloPool: st.autoSyncPool}, &auth.StoredTokens{})
	directory := playerdirectory.New(playerdirectory.Deps{
		Profiles: cfg,
		Tokens:   auth.NewMultiUserTokenStore(cfg.PathResolver().WatcherTokensDir()),
	})
	loop := &gamelive.Loop{
		Game:    gameproc.Default(),
		Targets: hostPlayerTargets(directory, cfg, titleHasPCClient),
		History: history,
		Syncer:  syncer,
		Gate:    newGameLiveGate(st.autoScheduler.Gate(), st.autoScheduler),
		Tracked: cfg.TrackedProfileGate(),
	}
	ctx := st.schedulerCtx
	st.boot.launch(loopTask(taskGameLiveCheck, true, ctx, loop.Run))
}

// gameLiveGate est la porte de la boucle : la réservation est celle du gate de l'ordonnanceur, mais « en vol »
// compose aussi les cycles de l'auto-sync (inflight.SyncInFlight), que le gate ne voit pas sans suivi de présence.
type gameLiveGate struct {
	syncpkg.SyncGate
	cycles inflight.Cycles
}

func newGameLiveGate(gate syncpkg.SyncGate, cycles inflight.Cycles) gamelive.Gate {
	return gameLiveGate{SyncGate: gate, cycles: cycles}
}

// IsInFlightT : une synchronisation du joueur est en vol, côté gate ou côté cycle d'auto-sync.
func (g gameLiveGate) IsInFlightT(titleSlug, gamertag string) bool {
	return inflight.SyncInFlight(g.SyncGate, g.cycles, titleSlug, gamertag)
}

// titleHasPCClient dit si le titre déclare un client PC (`process_names`) : seul un titre dont le jeu peut
// tourner sur le poste est vérifié. Lu sur le descripteur, jamais sur un slug.
func titleHasPCClient(slug string) bool {
	d := title.DefaultRegistry().Get(slug)
	return d != nil && len(d.ProcessNames) > 0
}

// identityLister : la lecture unifiée des identités (satisfaite par la sortie de playerdirectory.New).
type identityLister interface {
	List(ctx context.Context) (domain.AdminIdentitiesResponse, error)
}

// playersLoader : la lecture des profils de suivi (satisfaite par *config.AppConfig).
type playersLoader interface {
	LoadPlayers(titleFilter ...string) ([]domain.PlayerSummary, error)
}

// hostPlayerTargets rend la résolution du joueur du poste. Le serveur de bureau est mono-utilisateur
// (ADR 0045 D-7) : le joueur du poste est l'identité de l'annuaire (clé xuid, ADR 0035) qui s'est connectée
// sur ce poste, c'est-à-dire qui porte un jeton de rafraîchissement vivant, et qui a un profil suivi sur un
// titre dont le jeu tourne sur PC. Plusieurs identités possibles : la première par xuid, journalisé.
// Aucune identité : liste vide, la boucle n'a rien à vérifier.
func hostPlayerTargets(dir identityLister, players playersLoader, hasPCClient func(slug string) bool) gamelive.Targets {
	return func(ctx context.Context) ([]gamelive.Target, error) {
		ids, err := dir.List(ctx)
		if err != nil {
			return nil, err
		}
		all, err := players.LoadPlayers()
		if err != nil {
			return nil, err
		}
		syncable := domain.SyncablePlayers(all)
		matched := 0
		var out []gamelive.Target
		for _, xuid := range signedInXUIDs(ids.Identities) {
			mine := targetsOf(xuid, syncable, hasPCClient)
			if len(mine) == 0 {
				continue
			}
			matched++
			if out == nil {
				out = mine
			}
		}
		if matched > 1 {
			slog.InfoContext(ctx, "game_live: plusieurs comptes connectés sur ce poste avec un profil suivi, le premier par xuid est vérifié",
				"comptes", matched)
		}
		return out, nil
	}
}

// signedInXUIDs rend, triés, les xuid des identités qui portent un jeton de rafraîchissement vivant.
func signedInXUIDs(identities []domain.IdentityRecord) []string {
	var xuids []string
	for _, rec := range identities {
		if rec.XUID != "" && rec.Token != nil && rec.Token.HasRefreshToken && !rec.Token.ReauthRequired {
			xuids = append(xuids, rec.XUID)
		}
	}
	sort.Strings(xuids)
	return xuids
}

// targetsOf rend les couples suivis d'un xuid sur les titres à client PC.
func targetsOf(xuid string, syncable []domain.PlayerSummary, hasPCClient func(slug string) bool) []gamelive.Target {
	var out []gamelive.Target
	for _, p := range syncable {
		slug := p.TitleSlug
		if slug == "" {
			slug = title.DefaultSlug
		}
		if p.XUID == xuid && hasPCClient(slug) {
			out = append(out, gamelive.Target{XUID: xuid, Gamertag: p.Gamertag, TitleSlug: slug})
		}
	}
	return out
}

var (
	_ playersLoader = (*config.AppConfig)(nil)
)
