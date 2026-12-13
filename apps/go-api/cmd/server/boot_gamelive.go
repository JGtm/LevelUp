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
	"levelup/go-api/internal/watcher"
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
	history := st.sharedMatchHistory()
	syncer := newWatcherSyncTrigger(cfg, watcherDeps{autoScheduler: st.autoScheduler, haloPool: st.autoSyncPool}, &auth.StoredTokens{})
	directory := playerdirectory.New(playerdirectory.Deps{
		Profiles: cfg,
		Tokens:   auth.NewMultiUserTokenStore(cfg.PathResolver().WatcherTokensDir()),
	})
	loop := &gamelive.Loop{
		Game:    gameproc.Default(),
		Targets: hostPlayerTargets(directory, cfg, titleHasPCClient, presenceInGame(st.watcherDaemon, titleHasPCClient)),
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
// titre dont le jeu tourne sur PC. Plusieurs comptes possibles : quand le suivi de présence est actif
// (`inGame` non nil), celui dont la présence dit que Halo tourne, le premier par xuid s'il y en a plusieurs ;
// sinon le premier par xuid. Ce repli, quand il y a plusieurs comptes et un suivi de présence, est rendu
// PROVISOIRE : la boucle résout de nouveau tant que la présence ne désigne personne. La boucle journalise le
// compte pris et sa raison. Aucune identité : aucun couple, la boucle n'a rien à vérifier.
func hostPlayerTargets(dir identityLister, players playersLoader, hasPCClient func(slug string) bool,
	inGame func(xuid string) bool) gamelive.Targets {
	return func(ctx context.Context) (gamelive.Selection, error) {
		ids, err := dir.List(ctx)
		if err != nil {
			return gamelive.Selection{}, err
		}
		all, err := players.LoadPlayers()
		if err != nil {
			return gamelive.Selection{}, err
		}
		syncable := domain.SyncablePlayers(all)
		var candidates []string // xuid triés, chacun avec au moins un couple suivi
		for _, xuid := range signedInXUIDs(ids.Identities) {
			if len(targetsOf(xuid, syncable, hasPCClient)) > 0 {
				candidates = append(candidates, xuid)
			}
		}
		if len(candidates) == 0 {
			return gamelive.Selection{}, nil
		}
		chosen, why := candidates[0], "premier_par_xuid"
		if inGame != nil {
			for _, xuid := range candidates {
				if inGame(xuid) {
					chosen, why = xuid, "presence_en_jeu"
					break
				}
			}
		}
		// Provisoire : plusieurs comptes possibles, un suivi de présence qui peut encore basculer, et le repli
		// retenu faute de compte en jeu. Le jeu se lance avant que la présence Xbox le dise : le choix se refait.
		provisional := inGame != nil && len(candidates) > 1 && why == "premier_par_xuid"
		return gamelive.Selection{
			Targets:     targetsOf(chosen, syncable, hasPCClient),
			Provisional: provisional,
			Reason:      why,
		}, nil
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

// presenceInGame dit, d'après le suivi de présence, si le jeu tourne pour un compte : le compte porte un suivi live
// en jeu sur un titre à client PC. Nil sans suivi de présence (watcher désactivé) : le choix du compte ne s'appuie
// alors que sur l'ordre des xuid. Un suivi arrêté ou qui ne voit personne en jeu rend faux pour tous.
func presenceInGame(d *watcher.Daemon, hasPCClient func(slug string) bool) func(xuid string) bool {
	if d == nil {
		return nil
	}
	provider := watcher.NewStateProvider(d)
	return func(xuid string) bool {
		for _, p := range provider.GetStatus().Players {
			slug := p.TitleSlug
			if slug == "" {
				slug = title.DefaultSlug
			}
			if p.XUID == xuid && p.InGame && hasPCClient(slug) {
				return true
			}
		}
		return false
	}
}
