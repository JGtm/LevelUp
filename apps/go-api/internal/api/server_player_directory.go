// Package api — server_player_directory.go : assemblage de l'annuaire des
// joueurs (ADR 0035 D2).
//
// Wiring pur (aucune décision métier) : il branche les sources sur ce que le
// process possède déjà — les profils (`config.AppConfig`), les comptes
// (`userstore.Store`), les credentials (`MultiUserTokenStore`, ADR 0023), le
// suivi live (le daemon watcher), le disque (`PathResolver`) et, pour l'écriture,
// le créateur de profil (`service.ProfileService`, writer unique de
// `db_profiles.json`).
//
// Une source absente retire sa part de la réponse sans faire échouer l'endpoint.
// Le daemon est lu par petites interfaces (WatchedPlayers d'un côté, IsRunning +
// AddPlayer de l'autre) plutôt que par son type concret : le watcher n'est pas
// atteignable ici autrement que derrière DaemonController, et l'annuaire n'a
// besoin que de ces questions-là.
//
// Extrait de server_apiv1.go, assembleur de montage sans logique :
// on n'y ajoute pas d'adaptateurs.
package api

import (
	"levelup/go-api/internal/config"
	auth_platform "levelup/go-api/internal/platform/auth"
	"levelup/go-api/internal/platform/groupstore"
	"levelup/go-api/internal/platform/userstore"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/playerdirectory"
	"levelup/go-api/internal/watcher"
)

// playerDirectoryDeps regroupe ce que l'annuaire compose. Une structure plutôt
// qu'une liste de paramètres : elle a dépassé le seuil de 5 en gagnant le
// créateur de profil (CLAUDE.md règle 5).
type playerDirectoryDeps struct {
	cfg    *config.AppConfig
	users  *userstore.Store
	tokens *auth_platform.MultiUserTokenStore
	groups *groupstore.GroupStore
	daemon watcher.DaemonController
	// profiles est le *service.ProfileService partagé : writer unique de
	// db_profiles.json, donc à la fois créateur (Onboard) et purgeur.
	profiles profileWriter
	// credentials rejoue, à la création du profil, les jetons d'une connexion qui l'a
	// précédé (wizard : connexion puis déclaration). nil = rien à rejouer.
	credentials playerdirectory.CredentialSeeder
	// cycle relance le cycle de synchronisation quand la création d'un profil n'a écrit aucun jeton
	// (seconde création des deux jeux du premier lancement). nil = pas de relance.
	cycle playerdirectory.CycleLauncher
}

// profileWriter est ce que l'annuaire attend du service de profils : créer et
// purger. Déclaré ici plutôt que d'importer le type concret — le câblage n'a pas
// à en savoir plus, et les deux interfaces restent celles du consommateur.
type profileWriter interface {
	playerdirectory.ProfileCreator
	playerdirectory.ProfilePurger
}

// buildPlayerDirectory assemble l'annuaire : il sert GET /admin/identities en
// lecture et POST /setup/players en écriture (Onboard, ADR 0035 D4). Une SEULE
// instance pour les deux — le créateur de profil qu'elle porte est le writer
// unique de db_profiles.json.
func buildPlayerDirectory(d playerDirectoryDeps) port.PlayerDirectory {
	deps := playerdirectory.Deps{}
	if d.profiles != nil {
		deps.Creator = d.profiles
		deps.Purge.Profiles = d.profiles
	}
	if d.cfg != nil {
		deps.Profiles = d.cfg
		deps.FS = playerDirectoryFS(d.cfg)
	}
	if d.users != nil {
		deps.Accounts = d.users
		deps.Purge.Accounts = d.users
	}
	if d.tokens != nil {
		deps.Tokens = d.tokens
		deps.Purge.Tokens = d.tokens
	}
	if d.groups != nil {
		deps.Purge.Groups = d.groups
	}
	if d.credentials != nil {
		deps.Credentials = d.credentials
	}
	if d.cycle != nil {
		deps.Cycle = d.cycle
	}
	// Le watcher peut être désactivé (daemon nil) ou n'être qu'un contrôleur de
	// test : sans WatchedPlayers, l'annuaire se lit sur les registres fichiers.
	if w, ok := d.daemon.(playerdirectory.WatchedReader); ok {
		deps.Watched = w
	}
	// Le retrait du suivi live n'est pas sur DaemonController : il est propre au
	// daemon réel, et l'ajouter à l'interface forcerait tous ses doubles de test à
	// l'implémenter sans usage (même raisonnement que WatchedReader ci-dessus).
	if w, ok := d.daemon.(playerdirectory.WatcherRemover); ok {
		deps.Purge.Watcher = w
	}
	// DaemonController porte déjà IsRunning + AddPlayer : la notification du
	// suivi live après création de profil n'a besoin de rien de plus. Interface
	// nil-safe côté annuaire, mais une interface NON NIL portant un pointeur nil
	// ne l'est pas — d'où le test explicite.
	if d.daemon != nil {
		deps.Watcher = d.daemon
	}
	return playerdirectory.New(deps)
}

// playerDirectoryFS choisit le témoin disque de l'annuaire. Hors démo : le dépôt. En démo : la
// fixture, adossée à sa disposition (DemoLayout) et à son roster (DemoRoster) — jamais le dépôt,
// que la démo publique listait alors comme orphelins sur un poste de dev (lot B-C2 du backlog
// 2026-09-26). La fixture nomme ses dossiers autrement que les clés de profil (demo-player -> DEMO) :
// le roster fait la correspondance, un balayage nu y inventerait des orphelins. Sans racine démo
// (fixture non posée) : pas de témoin, l'annuaire tolère l'absence.
func playerDirectoryFS(cfg *config.AppConfig) playerdirectory.FS {
	if !cfg.DemoMode {
		return playerdirectory.NewPathFS(cfg.RepoRoot)
	}
	if cfg.DemoFixturesDir == "" {
		return nil
	}
	roster := make([]playerdirectory.DemoPlayerDir, 0, len(config.DemoRoster))
	for _, r := range config.DemoRoster {
		roster = append(roster, playerdirectory.DemoPlayerDir{Key: r.Slug, Dir: r.Dir})
	}
	return playerdirectory.NewDemoFS(cfg.DemoLayout(), roster)
}
