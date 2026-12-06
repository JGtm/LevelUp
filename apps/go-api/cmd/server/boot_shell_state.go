// boot_shell_state.go — l'état du serveur publié à la coquille de bureau (événement `server_state`) : le relevé des
// faits (synchronisation, reconnexion Xbox, rendu de clip, file du rejeu 3D) et la boucle qui compose l'état
// (internal/analysis/shellstate) et l'écrit à chaque changement. Branché par launchShellIntegration, sous la capacité
// ShellIntegration et en -mode desktop seulement.
package main

import (
	"context"
	"log/slog"
	"time"

	"levelup/go-api/internal/analysis/shellstate"
	"levelup/go-api/internal/i18n"
	"levelup/go-api/internal/platform/auth"
)

// serverStateEvery : l'intervalle du relevé. L'âge de la dernière synchronisation s'écrit à la minute et l'avancement
// d'un rendu au pour cent : un relevé de quelques secondes suffit, et seul un changement s'écrit.
const serverStateEvery = 5 * time.Second

// serverStateWriter : ce que la boucle appelle pour écrire l'événement (satisfait par *desktopEvents).
type serverStateWriter interface {
	ServerState(s shellstate.State)
}

// factsReader : le relevé des faits (satisfait par *shellFactSources).
type factsReader interface {
	Facts(ctx context.Context) shellstate.Facts
}

// shellFactSources relève les faits de ses sources ; une source nil est absente (profil, réglage) et ne compte pas.
type shellFactSources struct {
	// syncRunning : chaque source d'un cycle de synchronisation (ordonnanceur, suivi de présence) ; une seule suffit.
	syncRunning []func() bool
	// lastSyncAt : la fin du dernier cycle connu ; zéro : aucun.
	lastSyncAt func() time.Time
	// reauthNeeded : un compte du poste doit repasser par la connexion Xbox.
	reauthNeeded func() (bool, error)
	// clipRendering : la page rend un clip, avec son avancement.
	clipRendering func() (bool, float64)
	// replay3d : préparations 3D en cours ou en file.
	replay3d func() int
	// reauthFailing : la dernière lecture des jetons a échoué (une journalisation par série de pannes).
	reauthFailing bool
}

// newShellFactSources assemble les sources présentes dans ce démarrage.
func newShellFactSources(st *bootState) *shellFactSources {
	src := &shellFactSources{reauthNeeded: reauthReader(auth.NewMultiUserTokenStore(st.cfg.WatcherTokensDir()))}
	if sched := st.autoScheduler; sched != nil {
		src.syncRunning = append(src.syncRunning, sched.CycleRunning)
		src.lastSyncAt = func() time.Time { last, _ := sched.ManualWindow(); return last }
	}
	if d := st.watcherDaemon; d != nil {
		src.syncRunning = append(src.syncRunning, d.SyncRunning)
	}
	if st.reg != nil {
		src.clipRendering = st.reg.ClipQueue().Rendering
		if r3 := st.reg.Replay3D(); r3 != nil {
			src.replay3d = r3.PendingCount
		}
	}
	return src
}

// allTokensLoader : la lecture de tous les jetons du poste (satisfaite par *auth.MultiUserTokenStore).
type allTokensLoader interface {
	LoadAll() (map[string]*auth.UserTokens, error)
}

// reauthReader rend la lecture « un compte du poste doit se reconnecter » : un fichier de jetons marqué par l'échec
// définitif de son rafraîchissement. Le profil de bureau ne garde que les comptes de l'utilisateur de la machine.
func reauthReader(store allTokensLoader) func() (bool, error) {
	return func() (bool, error) {
		all, err := store.LoadAll()
		if err != nil {
			return false, err
		}
		for _, t := range all {
			if t != nil && t.ReauthRequired {
				return true, nil
			}
		}
		return false, nil
	}
}

// Facts relève les faits de chaque source présente.
func (s *shellFactSources) Facts(ctx context.Context) shellstate.Facts {
	var f shellstate.Facts
	for _, running := range s.syncRunning {
		f.SyncRunning = f.SyncRunning || running()
	}
	if s.lastSyncAt != nil {
		f.LastSyncAt = s.lastSyncAt()
	}
	if s.reauthNeeded != nil {
		needed, err := s.reauthNeeded()
		if err != nil && !s.reauthFailing {
			slog.WarnContext(ctx, "shell: jetons illisibles, l'état publié ne signale aucune reconnexion", "err", err)
		}
		s.reauthFailing = err != nil
		f.ReauthNeeded = needed
	}
	if s.clipRendering != nil {
		f.ClipRendering, f.ClipProgress = s.clipRendering()
	}
	if s.replay3d != nil {
		f.Replay3DPending = s.replay3d()
	}
	return f
}

// runServerStateLoop écrit l'état une première fois, puis à chaque changement lu aux tics (ticks nil : un ticker de
// every, arrêté avec la boucle). La langue est celle des réglages ; des réglages illisibles gardent la précédente.
// Bloquant : à lancer dans une goroutine suivie.
func runServerStateLoop(ctx context.Context, facts factsReader, store settingsLoader, w serverStateWriter,
	ticks <-chan time.Time, every time.Duration, now func() time.Time) {
	if ticks == nil {
		ticker := time.NewTicker(every)
		defer ticker.Stop()
		ticks = ticker.C
	}
	loc := i18n.Default
	var last *shellstate.State
	failing := false
	poll := func() {
		cfg, err := store.Load()
		switch {
		case err == nil:
			loc = i18n.Parse(cfg.Lang)
		case !failing:
			slog.WarnContext(ctx, "shell: réglages illisibles, l'état publié garde la langue précédente", "err", err)
		}
		failing = err != nil
		current := shellstate.Compose(loc, now(), facts.Facts(ctx))
		if last != nil && last.Equal(current) {
			return
		}
		last = &current
		w.ServerState(current)
	}
	poll()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			poll()
		}
	}
}
