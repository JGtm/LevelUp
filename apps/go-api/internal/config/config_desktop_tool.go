// config_desktop_tool.go — la configuration d'un outil en ligne de commande qui opère sur
// l'installation de BUREAU (ADR 0045) : racine de données et coffre de jetons de l'application.
package config

import (
	"errors"
	"os"
	"path/filepath"
)

// DesktopDataDirName : le dossier de données de l'application de bureau sous %LOCALAPPDATA%. Même
// nom que la coquille (apps/desktop/src-tauri/src/roots.rs, DATA_DIR_NAME) : les deux doivent
// désigner le même dossier.
const DesktopDataDirName = "LevelUp"

// LoadDesktopTool charge la configuration comme [Load] (chemins d'état du dépôt, aucune validation
// de démarrage) mais sous le profil de déploiement desktop : le chiffreur des jetons est le coffre du
// système (installTokenCipher, capacité TokenVault) et la racine de données est celle de la
// coquille, LEVELUP_DATA_DIR si elle est posée, sinon %LOCALAPPDATA%\LevelUp. La racine des
// ressources reste celle du processus. L'application doit être fermée : un seul processus écrit
// une base DuckDB (ADR 0013).
//
// Effets de bord du profil desktop, ceux de resolveDesktop : le secret de session est lu dans la
// racine de données, et créé s'il manque ; le fuseau et la langue du système sont lus ; le
// `.env.local` de la racine de données est chargé sans écraser une variable déjà posée. Un
// LEVELUP_DEMO_MODE=true est refusé (resolveDeployment).
func LoadDesktopTool() (*AppConfig, error) {
	if getEnvOrDefault(EnvDataDir, "") == "" {
		local := getEnvOrDefault("LOCALAPPDATA", "")
		if local == "" || !filepath.IsAbs(local) {
			return nil, errors.New("racine de données du bureau introuvable : " + EnvDataDir +
				" et LOCALAPPDATA sont absents ou relatifs")
		}
		if err := os.Setenv(EnvDataDir, filepath.Join(local, DesktopDataDirName)); err != nil {
			return nil, err
		}
	}
	cfg, err := load(true, LaunchModeDesktop)
	if cfg != nil {
		cfg.stateFromRepo = true
	}
	return cfg, err
}
