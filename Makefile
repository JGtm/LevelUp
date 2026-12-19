# =============================================================================
# LevelUp — Makefile
#
# Usage:
#   make dev           # Lance l'API Go (air) + frontend Vite (http://localhost:5173)
#   make go-api-build  # Compile le binaire Go
#   make go-api-test   # Lance les tests Go
#   make go-api-test-gamefiles # Corpus gamefiles : cartes + catalogues commis (exige Halo installe, ~6 min)
#   make replay-corpus-gate # Non-regression rejeu sur corpus temoin (exige le parc local)
#   make replay-equiv  # Harnais d equivalence du rejeu : digests par etape (exige le parc local, ~12 min)
#   make install-web   # Installe les dépendances npm
#   make test-web      # Tests Vitest frontend
#   make openapi-gen   # Régénère api/openapi.yaml (Huma + fragment manuel)
#   make generate-types # Génère les types TypeScript depuis openapi.yaml
#   make check-types   # Vérifie les types TypeScript
#   make gate-push     # Filet local avant merge vers main (~25 min, cf. cible)
#   make desktop-build # Serveur Go + coquille Tauri (profil debug)
#   make desktop-test  # Tests de la coquille Rust contre le faux serveur + faux serveur Go
#   make desktop-dev   # Coquille Tauri sur le vrai serveur, donnees de developpement
#   make desktop-installer # Installeur NSIS (serveur, front, ffmpeg LGPL, ressources), sans secret
#   make desktop-installer-quick # Installeur de test, moteur seul compresse en zlib (rapide, jamais livre)
#   make desktop-refresh # Remplace serveur et front de l application INSTALLEE, sans installeur (application fermee)
#   make desktop-e2e   # Installe, lance, ferme, relance, desinstalle l installeur construit (donnees jetables)
# =============================================================================

# Charge .env.local (puis .env) s'ils existent — permet aux worktrees
# de partager la config du repo principal via un symlink.
# Note : on NE fait PAS -include car Make ne parse pas la syntaxe shell.
# Le chargement se fait via set -a / source dans les recettes shell.
LOAD_DOTENV := if [ -f .env.local ]; then set -a; . ./.env.local; set +a; fi; \
               if [ -f .env ]; then set -a; . ./.env; set +a; fi

.PHONY: help web dev stop restart test-web test-e2e test-e2e-ui demo-visual check-types \
        generate-types install-web \
        go-api-build go-api-test go-api-test-gamefiles go-api-dev _go-api-run \
        go-api-test-shared-social-gate install-git-hooks gate-push replay-corpus-gate replay-equiv \
        go-api-test-coverage-ratchet openapi-gen openapi-check \
        desktop-build desktop-test desktop-dev desktop-installer desktop-installer-quick desktop-refresh desktop-e2e

## Affiche cette aide
help:
	@grep -E '^##' Makefile | sed 's/^## //'

# =============================================================================
# Web frontend
# =============================================================================

## Lance le frontend React/Vite en mode dev (port 5173)
web:
	cd apps/web && npm run dev

## Lance l'API Go seule en mode dev (air)
go-api-dev: _go-api-run

## Génère le fichier de types TypeScript depuis le schéma OpenAPI Go
## Usage : make generate-types
## Délègue au script npm generate-types (openapi-typescript
## apps/go-api/api/openapi.yaml -> apps/web/src/lib/api/generated.ts).
generate-types:
	cd apps/web && npm run generate-types

## Installe les dépendances npm dans apps/web/
install-web:
	cd apps/web && npm install

## Vérifie les types TypeScript du frontend (sans compilation)
check-types:
	cd apps/web && npm run typecheck

## Lance les tests Vitest du frontend (mode run = pas de watch)
test-web:
	cd apps/web && npm run test:run

## Lance les tests E2E Playwright (prérequis : make dev en cours dans un autre terminal)
## Usage : make test-e2e
test-e2e:
	cd apps/web && npm run test:e2e

## Lance les tests E2E avec l'UI Playwright (mode interactif)
test-e2e-ui:
	cd apps/web && npm run test:e2e:ui

## Harnais de régression VISUELLE sur la fixture démo synthétique (déterministe).
## Génère la fixture (tests/fixtures/demo-root, isolée de data/), démarre l'API en
## mode démo + Vite, joue le projet Playwright `visual` avec E2E_VISUAL_PLAYER=demo-player,
## puis arrête les serveurs. NE PAS lancer `make dev` en parallèle (mêmes ports).
## Usage : make demo-visual [ARGS="--update-snapshots"]
##         make demo-visual ARGS="--verify-determinism"   # preuve zéro diff (2 générations)
demo-visual:
	bash scripts/demo-visual-harness.sh $(ARGS)

# =============================================================================
# Go API — cibles build/run/test (Sprint 34)
# =============================================================================

GO_API_DIR := apps/go-api
# Briques Go publiées (ADR 0043), dépendances de apps/go-api/go.mod : leurs tests se jouent depuis
# apps/go-api, à la version que fixe go.mod.
BRIQUE_FILM := github.com/JGtm/halo-infinite-film-decoder
BRIQUE_FICHIERS := github.com/JGtm/halo-infinite-files-reader
API_PORT ?= 8000
# Version depuis le dernier tag Git (fallback "dev" si pas de tag).
# Le fichier VERSION a été supprimé 2026-05-22 : numéro de version plus affiché
# côté UI (FeedbackDrawer.appVersion=null), seul le ldflags injection sert
# pour les logs boot + notif Discord nouvelle version.
GO_VERSION := $(shell git describe --tags --abbrev=0 2>/dev/null || echo "dev")
# Racine du repo de données (contient db_profiles.json + data/players/).
# Laisser vide par défaut pour la résoudre au runtime depuis le repo courant.
# Surchargeable via env si on veut pointer ailleurs.
LEVELUP_DATA_ROOT ?=
VITE_API_PROXY_TARGET ?= http://127.0.0.1:$(API_PORT)
# Vrai si une API est déjà en route sur API_PORT : prête (/health 200) OU en démarrage
# (/health 503 server_starting : le serveur écoute avant d'avoir ouvert ses bases, cf.
# apps/go-api/cmd/server/boot_gate.go). Utilisé dans un `if` shell.
API_RUNNING_CHECK = { curl -fsS "http://127.0.0.1:$(API_PORT)/health" >/dev/null 2>&1 || curl -sS "http://127.0.0.1:$(API_PORT)/health" 2>/dev/null | grep -q '"server_starting"'; }
GO_LDFLAGS := -ldflags "-X main.version=$(GO_VERSION)"
# air hot-reload — which air donne le chemin complet depuis le PATH (plus robuste
# que go env GOPATH qui retourne vide quand USERPROFILE n'est pas transmis au shell make)
AIR := $(or $(shell which air 2>/dev/null),$(shell cygpath -u "$$(go env GOPATH)")/bin/air)

ifeq ($(OS),Windows_NT)
GO_API_CLEANUP_CMD := cmd //C "taskkill /F /IM server.exe /T >NUL 2>&1 || exit /B 0"
# Arret ROBUSTE des serveurs dev : on tue par PORT (API + Vite 5173), insensible au
# nom du binaire (server.exe, server_redeploy.exe, enfant de air, etc.) + air par nom.
# Single-quotes obligatoires : empechent sh d'expanser $_ avant PowerShell.
STOP_SERVERS_CMD := powershell -NoProfile -Command '@($(API_PORT),5173) | ForEach-Object { Get-NetTCPConnection -LocalPort $$_ -State Listen -ErrorAction SilentlyContinue } | ForEach-Object { Stop-Process -Id $$_.OwningProcess -Force -ErrorAction SilentlyContinue }; Stop-Process -Name air,server,server_redeploy -Force -ErrorAction SilentlyContinue; exit 0'
else
GO_API_CLEANUP_CMD := true
STOP_SERVERS_CMD := bash -c 'for p in $(API_PORT) 5173; do pid=$$(lsof -ti tcp:$$p 2>/dev/null); [ -n "$$pid" ] && kill -9 $$pid 2>/dev/null; done; pkill -f bin/air 2>/dev/null; true'
endif

## Régénère apps/go-api/api/openapi.yaml (document Huma + fragment manuel)
## Usage : make openapi-gen   puis   make generate-types
## Le contrat est GÉNÉRÉ : ne jamais éditer openapi.yaml à la main — éditer le
## handler/DTO Go, ou api/openapi_manual_fragment.yaml pour le non-dérivable.
## Verrouillé par TestOpenAPIYAMLIsUpToDate (go test ./internal/api/).
openapi-gen:
	cd $(GO_API_DIR) && CGO_ENABLED=1 go run ./cmd/openapi-gen

## Vérifie que openapi.yaml est à jour sans l'écrire (sortie 1 si drift), PUIS que
## generated.ts en dérive bien (sinon le front resterait typé sur l'ancien contrat
## avec un tsc vert). Le second maillon est aussi joué par la CI (job Frontend) via
## src/lib/api/generated-types-fresh.guard.test.ts — même script, une seule logique.
openapi-check:
	cd $(GO_API_DIR) && CGO_ENABLED=1 go run ./cmd/openapi-gen -check
	node tools/check-generated-types-fresh.mjs

## Go API: compile le binaire server (Linux — requiert CGo/DuckDB)
go-api-build:
	cd $(GO_API_DIR) && CGO_ENABLED=1 go build $(GO_LDFLAGS) -o bin/server ./cmd/server/

# (interne) Demarre le serveur Go seul avec hot-reload (air)
_go-api-run:
	@if $(API_RUNNING_CHECK); then \
		echo "  [i] LevelUp API deja en route (prete ou en demarrage) sur http://127.0.0.1:$(API_PORT) -- reutilisation."; \
		exit 0; \
	fi
	@$(GO_API_CLEANUP_CMD)
	@REPO_ROOT="$(LEVELUP_DATA_ROOT)"; \
	if [ -z "$$REPO_ROOT" ]; then REPO_ROOT="$$(pwd -W 2>/dev/null || pwd)"; fi; \
	cd $(GO_API_DIR) && CGO_ENABLED=1 \
		LEVELUP_REPO_ROOT="$$REPO_ROOT" \
		LEVELUP_API_PORT="$(API_PORT)" \
		$(AIR) -c .air.toml || true

## Demarre l'app LevelUp (API Go + frontend Vite). Ctrl+C arrete tout.
dev:
	@if $(API_RUNNING_CHECK); then \
		echo "  [!] LevelUp API deja en cours (prete ou en demarrage) sur le port $(API_PORT). Arretez-la d'abord."; \
		exit 1; \
	fi
	@echo "  [*] Demarrage API (port $(API_PORT)) + Web (port 5173)..."
	@echo "  --> Ouvrir http://localhost:5173 dans le navigateur"
	@echo ""
	@$(LOAD_DOTENV); \
	REPO_ROOT="$(LEVELUP_DATA_ROOT)"; \
	if [ -z "$$REPO_ROOT" ]; then REPO_ROOT="$$(pwd -W 2>/dev/null || pwd)"; fi; \
	TRAPPED=0; \
	_cleanup() { \
		if [ "$$TRAPPED" = "1" ]; then return; fi; \
		TRAPPED=1; \
		echo ""; \
		echo "  [..] Arret des serveurs..."; \
		[ -n "$$PID_API" ] && kill $$PID_API 2>/dev/null; \
		[ -n "$$PID_WEB" ] && kill $$PID_WEB 2>/dev/null; \
		$(GO_API_CLEANUP_CMD); \
		wait $$PID_API $$PID_WEB 2>/dev/null; \
		echo "  [OK] Serveurs arretes."; \
	}; \
	trap _cleanup INT TERM; \
	(cd $(GO_API_DIR) && CGO_ENABLED=1 \
		LEVELUP_REPO_ROOT="$$REPO_ROOT" \
		LEVELUP_API_PORT="$(API_PORT)" \
		$(AIR) -c .air.toml || true) & PID_API=$$!; \
	(cd apps/web && VITE_API_PROXY_TARGET="$(VITE_API_PROXY_TARGET)" npm run dev) & PID_WEB=$$!; \
	wait

## Arrete les serveurs dev (API + front Vite). Kill par port, donc insensible au
## nom du binaire (server.exe / server_redeploy.exe / air).
stop:
	@echo "  [..] Arret des serveurs dev (API:$(API_PORT) + Web:5173)..."
	-@$(STOP_SERVERS_CMD)
	@echo "  [OK] Serveurs arretes."

## Redemarre tout : arret propre (stop) puis demarrage (dev, foreground — Ctrl+C arrete).
## stop + dev en PREREQUIS (executes dans l'ordre, sans -j) : evite un appel recursif
## $(MAKE) dont le chemin GnuWin32 "C:/Program Files (x86)/..." casse sh (parentheses).
restart: stop dev

## Go API: lance les tests (sans CGo — domain/analysis/contract)
## Délai par processus de test : 600s, la valeur des pas miroirs du job CI (ci.yml). Le paquet
## internal/grammar du décodeur de film dure à lui seul plus de deux minutes sur un poste de
## développement : un délai plus court fait échouer la cible par dépassement, pas par régression.
## Les briques se jouent à la version que fixe apps/go-api/go.mod (cache de modules, ADR 0043).
go-api-test:
	cd $(GO_API_DIR) && CGO_ENABLED=0 LEVELUP_DEMO_MODE=true \
		go test ./internal/domain/... ./internal/analysis/... \
			./internal/games/weapons/... \
			./contracttest/... \
		-v -timeout 600s -count=1
	cd $(GO_API_DIR) && CGO_ENABLED=0 go test $(BRIQUE_FICHIERS)/hinavmesh/ $(BRIQUE_FICHIERS)/mapvar/ -timeout 600s -count=1
	cd $(GO_API_DIR) && CGO_ENABLED=0 DECODEUR_FILM_RACINE_DONNEES=$(CURDIR) go test $(BRIQUE_FILM)/internal/profile/... \
		$(BRIQUE_FILM)/internal/grammar/... $(BRIQUE_FILM)/internal/facts/... $(BRIQUE_FILM)/replay/... -timeout 600s -count=1

## Go API: corpus gamefiles du module — retro-ingenierie des cartes ET catalogues commis
## (EXIGE Halo Infinite installe, ~6 min)
##
## Joue TOUS les paquets qui portent des `*_gamefiles_test.go`, pas seulement ceux de la brique himap
## (decouverte D1 (3.1.2) du 2026-09-16 : les tags hors himap n'etaient joues par AUCUNE
## commande du depot). La liste est EXPLICITE et non `./cmd/...` : sous le tag, un paquet sans
## fichier gamefiles n'apporte que du temps de compilation. Le ratchet
## `archlint.TestCibleMakefileGamefilesCouvreLeCorpus` rougit si un paquet entre au corpus
## sans entrer ici.
##
## Les 45 fichiers `*_gamefiles_test.go` du paquet himap de la brique des cartes (au 2026-10-28) decodent les modules du JEU
## et balaient les 26 cartes du catalogue. Mesure du 2026-09-05 : `TestBalayageCoquille`
## seul prend 1 246 s (20 min 47 s) et passe — ce n'est pas un blocage, c'est le prix du
## balayage. Ils sont derriere `//go:build gamefiles` pour que le `go test` du paquet
## reste utilisable (22 s au lieu d'interminable). Les trois paquets `cmd/` verifient qu'un
## catalogue COMMIS est bien celui que son outil regenere depuis l'installation (mesure du
## 2026-09-17 : 9,0 s a eux trois). Depuis le 2026-10-28 (plan D1, lot 2), les tests de la brique
## `himap` qui lisent des donnees de LevelUp (catalogue d'objectifs, caches de rejeu, config)
## vivent dans `internal/gamefilescorpus/` (tests seuls, 25 fichiers `*_gamefiles_test.go`) et
## appellent `himap` par son API exportee. La brique est une dependance publiee (ADR 0043) : la cible
## joue son corpus a la version que fixe go.mod, puis celui de go-api.
##
## Sans installation du jeu, chaque test prend son `t.Skip` et la cible est vide en 1 s.
## Cibler une carte : BALAYAGE_CARTES=aquarius_map ; installation ailleurs :
## LEVELUP_HALO_DEPLOY=<chemin>. Les tests natifs de `hinavmesh` (brique des fichiers du jeu) ne
## cherchent pas l'installation : sans LEVELUP_HALO_DEPLOY ils prennent leur t.Skip ; la cible
## transmet la variable telle qu'elle est posee dans l'environnement.
go-api-test-gamefiles:
	@[ -n "$$LEVELUP_HALO_DEPLOY" ] || echo "LEVELUP_HALO_DEPLOY non posee : les tests natifs de hinavmesh prennent leur t.Skip (le dossier deploy de Halo Infinite)"
	cd $(GO_API_DIR) && CGO_ENABLED=1 go test -tags=gamefiles -count=1 -timeout 3600s github.com/JGtm/halo-infinite-map-images/himap/ github.com/JGtm/halo-infinite-files-reader/hinavmesh/ github.com/JGtm/halo-infinite-files-reader/himodule/ github.com/JGtm/halo-infinite-files-reader/hiweapon/ github.com/JGtm/halo-infinite-film-decoder/weaponcanon/ -v
	cd $(GO_API_DIR) && CGO_ENABLED=1 go test -tags=gamefiles -count=1 -timeout 3600s \
		./internal/gamefilescorpus/ \
		./cmd/film-profiles-build/ ./cmd/mapfond-build/ ./cmd/mapstruct-build/ ./cmd/chatter-build/ -v

## Coquille desktop (Tauri 2, ADR 0045) : compile le vrai serveur Go sous le nom du sidecar, puis la
## coquille en profil debug. L installeur NSIS est la cible desktop-installer.
desktop-build:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/desktop-dev.ps1
	cd apps/desktop/src-tauri && cargo build

## Coquille desktop : cargo test (contrat contre le faux serveur Go, compile par go build), clippy
## sans avertissement, format, puis vet et tests du faux serveur (GOWORK=off : module a part).
desktop-test:
	cd apps/desktop/src-tauri && cargo test && cargo clippy --all-targets -- -D warnings && cargo fmt --check
	cd apps/desktop/testdata/fake-sidecar && GOWORK=off go vet ./... && GOWORK=off go test -count=1 ./...
	node --test apps/desktop/scripts/smoke-3d.test.mjs

## Coquille desktop en developpement : compile le serveur, lance `tauri dev` sur la racine du
## depot et sur %LOCALAPPDATA%\LevelUp-dev (jamais les donnees de l application installee).
desktop-dev:
	powershell -NoProfile -ExecutionPolicy Bypass -File scripts/desktop-dev.ps1 -Tauri

## Installeur NSIS de LevelUp : memes etapes que le job desktop-build de release.yml (front, serveur Go,
## ffmpeg et ffprobe LGPL a somme de controle epinglee, ressources, tauri build), sans cle de signature.
## Pour signer aussi l updater : powershell -File apps/desktop/scripts/build-installer.ps1 -SigningKey <cle>.
desktop-installer:
	powershell -NoProfile -ExecutionPolicy Bypass -File apps/desktop/scripts/build-installer.ps1

## Installeur de TEST : seul le moteur seul, compresse en zlib, sans archive du paquet ni signature, dans
## src-tauri/target/release/installers-quick. Affiche la commande qui l installe par-dessus l existant.
desktop-installer-quick:
	powershell -NoProfile -ExecutionPolicy Bypass -File apps/desktop/scripts/build-installer.ps1 -Quick

## Rafraichit l application installee (serveur, front, config, docs) sans installeur ; refuse si elle tourne.
## Autre dossier : powershell -File apps/desktop/scripts/refresh-install.ps1 -InstallDir <dossier>.
desktop-refresh:
	powershell -NoProfile -ExecutionPolicy Bypass -File apps/desktop/scripts/refresh-install.ps1

## Test de bout en bout de l installeur construit par desktop-installer : installation silencieuse, deux
## lancements, fermeture par WM_CLOSE, arret propre, desinstallation qui conserve les donnees (racine jetable).
desktop-e2e:
	powershell -NoProfile -ExecutionPolicy Bypass -File apps/desktop/scripts/e2e-install.ps1 -Installer "$$(ls apps/desktop/src-tauri/target/release/installers/LevelUp_*_x64-setup.exe | head -n 1)"

## Go API: gate de non-regression des artefacts de rejeu sur corpus temoin. DEFAUT
## (--reference=base) : cuit chaque temoin DEUX FOIS (code du HEAD, code d'une revision de
## base — origin/main ou HEAD^) dans deux racines de travail jetables (jamais le parc), et
## compare les deux artefacts frais par TOUS les axes de cmd/replay-diff (dont la somme des
## durees par calque). Toute perte sort en code 1 : le signal est binaire, une perte ne peut
## venir que du diff en cours de revue. Mode --reference=parc (balayage de release, contre
## l'artefact deja cuit) disponible mais INFORMATIF sauf --strict — cf. docs/COMMANDS.md.
##
## A LANCER AVANT tout merge qui monte la version du decodeur de film, touche replaybuild, filmdec, ou bumpe
## SchemaVersion. EXIGE le parc local de developpement (chunks de film) ET l'acces en lecture
## a la base partagee du titre pour les faits du match ; PAS le jeu installe. Marche SANS FLAG
## depuis un depot qui porte sa propre base partagee (le cas courant, cf. docs/COMMANDS.md pour
## le detail des 10 options si votre topologie l'exige) ; duree mesuree (7 temoins, 2026-09-07,
## les deux modes) : cf. .ai/archive/V7.5/v2/CORPUS_TEMOIN_2026-09-06.md.
##
## Par defaut, un SEUL temoin absent (cache de film purge ou partiel) fait sortir en code 4
## (couverture incomplete) — un gate qui ne compare rien ne doit jamais sortir en 0
## (`--allow-missing` restaure l'ancien avertissement seul, pour un usage delibere).
##
## Codes du gate : 0 ok, 1 perte, 2 usage, 3 erreur de cuisson, 4 couverture incomplete
## (cmd/replay-corpus-gate/report.go). Le binaire est COMPILE puis lance, jamais `go run` : `go run`
## rend 1 pour tout code non nul de son programme. make, lui, sort en 2 sur toute recette en echec et
## imprime le code du gate dans sa ligne `*** [replay-corpus-gate] Erreur N` ; un script qui doit
## distinguer 1 et 4 lance directement apps/go-api/bin/replay-corpus-gate (ignore par git).
## Options du gate : make replay-corpus-gate ARGS="--temoins <id>".
replay-corpus-gate:
	cd $(GO_API_DIR) && CGO_ENABLED=0 go build -o bin/replay-corpus-gate$$(go env GOEXE) ./cmd/replay-corpus-gate \
		&& ./bin/replay-corpus-gate$$(go env GOEXE) $(ARGS)

## Harnais d equivalence du rejeu (cmd/replay-equiv) : compare les digests par etape de 20 films aux
## references figees (replay/testdata/equivalence du decodeur, a la version que fixe go.mod). EXIGE le
## parc local, ~12 min ; code 1 = ecart. Liste des xuids d origine : data/film_identites/xuids_originaux.txt
## (local, hors depot ; sinon -originaux ou LEVELUP_IDENTITES_ORIGINALES). Re-figer les references
## (`-update`) se fait sur un clone du decodeur (ou qu il soit sur le disque) designe par un espace de travail local
## (scripts/briques-workspace.sh), puis par une nouvelle version publiee.
## Depuis un worktree, le parc et la liste des originaux sont lus dans le depot PRINCIPAL (celui qui porte
## le .git commun) : un worktree n a pas de donnees, et sans cette regle les 20 films echouaient en code 11.
## LEVELUP_REPO_ROOT et LEVELUP_IDENTITES_ORIGINALES, s ils sont poses, priment.
replay-equiv:
	@REPO="$${LEVELUP_REPO_ROOT:-$$(cd "$$(git rev-parse --path-format=absolute --git-common-dir)/.." && (pwd -W 2>/dev/null || pwd))}"; \
	IDS="$${LEVELUP_IDENTITES_ORIGINALES:-$$REPO/data/film_identites/xuids_originaux.txt}"; \
	echo "[replay-equiv] parc lu sous $$REPO"; \
	cd $(GO_API_DIR) && LEVELUP_REPO_ROOT="$$REPO" LEVELUP_IDENTITES_ORIGINALES="$$IDS" go run ./cmd/replay-equiv

## Go API: lance les tests avec rapport de couverture
go-api-coverage:
	cd $(GO_API_DIR) && CGO_ENABLED=0 LEVELUP_DEMO_MODE=true \
		go test ./internal/domain/... ./internal/analysis/... ./contracttest/... \
		-coverprofile=coverage.out -covermode=atomic -timeout 60s
	cd $(GO_API_DIR) && go tool cover -func=coverage.out | tail -1

## Go API: lint (2026-07-22, F8 — aligné sur la CI)
##
## Le lint qui FAIT FOI est le job CI `go-lint` (.github/workflows/ci.yml) :
## golangci-lint v2.12.2 sur TOUT apps/go-api, config apps/go-api/.golangci.yml (les briques ont le leur dans leur depot),
## avec RATCHET `--new-from-merge-base=origin/main` — seules les issues AJOUTÉES
## rougissent ; la dette baseline (~479 issues gelées) reste invisible.
##
## Ce target reproduit CE lint QUAND golangci-lint est installé (même ratchet →
## n'échoue jamais sur la dette gelée). Sinon (binaire absent — cas de certains
## environnements de dev), REPLI VOLONTAIRE sur `go vet` domain+analysis (miroir
## exact du step vet du job CI `go-test`, CGO-free) + message renvoyant au job qui
## fait foi. Scope réduit du repli assumé : `go vet` ne couvre pas gocyclo/funlen/
## lll ; ceux-ci sont vérifiés en CI. Retrait du repli : quand golangci-lint entre
## dans l'image de dev standard.
go-api-lint:
	cd $(GO_API_DIR) && \
	if command -v golangci-lint >/dev/null 2>&1; then \
		echo "golangci-lint présent — lint complet (ratchet CI, dette gelée exclue)."; \
		golangci-lint run --timeout 15m --new-from-merge-base=origin/main; \
	else \
		echo "golangci-lint absent — REPLI go vet (domain+analysis). Le lint complet FAIT FOI en CI (job go-lint, .github/workflows/ci.yml)."; \
		go vet ./internal/domain/... ./internal/analysis/... ./internal/games/weapons/... \
			$(BRIQUE_FILM)/internal/profile/... $(BRIQUE_FILM)/internal/grammar/... $(BRIQUE_FILM)/internal/facts/... $(BRIQUE_FILM)/replay/...; \
	fi

## Installe les hooks git du projet (lefthook — seul système de hooks).
##
## HISTORIQUE (2026-07-26) : cette cible copiait scripts/git-hooks/pre-commit
## dans .git/hooks/pre-commit, donc PAR-DESSUS le shim lefthook — elle cassait
## l'installation (plus aucun hook lefthook joué, et le hook copié était lui-même
## remplacé au prochain `lefthook install`). Les deux systèmes ont été fusionnés :
## lefthook.yml porte désormais tous les hooks, gate ADR 0021 inclus (stage
## pre-push, cf. scripts/git-hooks/lefthook/shared-social-gate.sh).
## Bypass exceptionnel : LEFTHOOK=0 git commit / git push (à documenter).
install-git-hooks:
	@command -v lefthook >/dev/null 2>&1 || { \
		echo "[install-git-hooks] lefthook absent du PATH."; \
		echo "  Installation : go install github.com/evilmartians/lefthook@latest"; \
		exit 1; \
	}
	lefthook install

## Go API: gate ADR 0021 — tests invariants shared_social (récupération auto WAL,
## CHECKPOINT systématique, sentinelle AST anti-ATTACH). À lancer en CI sur PR
## qui touche pool/media/persist/shared_social ; race-clean exigé.
##
## Couvre :
##   - openSharedSocialWithWALRecovery + quarantineOrphanWAL + isWALReplayFailure
##   - CheckpointSharedSocial (helper Phase 3.2)
##   - sentinelle AST NoATTACHOnSocialDB + socialReceiverLabel
##   - tests intégration SetMediaMatchAssociation/SetMediaLike/ToggleSharedLike
##   - E2E kill brutal + restart cycle (sub-process)
go-api-test-shared-social-gate:
	cd $(GO_API_DIR) && CGO_ENABLED=1 \
		go test -race -count=1 -timeout 90s \
		-run 'TestOpenSharedSocial|TestIsWALReplayFailure|TestQuarantineOrphanWAL|TestCheckpointSharedSocial|TestSet.*PersistsAfter|TestToggle.*PersistsAfter|TestNoATTACHOnSocialDB|TestSocialReceiverLabel|TestSentinel|TestRequireSocialPersister|TestErrSocialPersisterNotWired|TestWALOrphanRepro' \
		./internal/platform/duckdb/
	cd $(GO_API_DIR) && CGO_ENABLED=1 \
		go test -race -count=1 -timeout 120s \
		-run 'TestE2E_KillBrutal|TestAssociateMediaWithMatches_RestartCycle|TestE2E_AssociateMedia' \
		./internal/ops/
	cd $(GO_API_DIR) && CGO_ENABLED=1 \
		go test -race -count=1 -timeout 60s \
		-run 'TestMediaE2E_RealDB' \
		./internal/api/handlers/

## Filet local AVANT tout merge/push vers main (~25 min). La CI reste le gate
## d'AUTORITÉ : cette cible ne fait que rejouer localement les 3 gates les plus
## bruyants, qui n'avaient AUCUN équivalent local — d'où les « arrivées rouges »
## sur main (149 des 188 jobs CI rouges sur 14 jours viennent de ces 3 gates).
##
## Contenu, dans l'ordre du plus rapide au plus lent (feedback utile d'abord) :
##   1. ratchet golangci-lint — MÊME commande que le job CI go-lint
##      (--new-from-merge-base=origin/main : la dette gelée reste invisible) ;
##   2. harnais d'equivalence du rejeu (make replay-equiv, ~12 min, exige le parc local) ;
##   3. typecheck + lint web — mêmes scripts npm que le job CI Frontend ;
##   4. baseline de tests Go — scripts/check_test_baseline.sh tests (le plus long) :
##      suite complète avec -tags=integration, en DEUX voies parallèles — la voie film
##      (la brique du décodeur à la version de go.mod, sans DuckDB, jugée contre
##      .ai/baselines/tests_halo-infinite-film-decoder.jsonl) et la voie DuckDB (tout apps/go-api,
##      en -p 1). La durée est celle de la voie DuckDB ; voir le script. Budget par paquet :
##      -timeout=300s, sauf archlint, ops et sync, lourds sous charge, rejoués à part avec
##      GATE_PUSH_HEAVY_TIMEOUT (40m par défaut).
## NON reproduit : le ratchet de COUVERTURE (il rejouerait toute la suite une 2e
## fois avec -coverprofile, doublant la durée) — il reste au job CI go-coverage.
##
## Prérequis : golangci-lint dans le PATH (échec explicite sinon — le but est de
## reproduire la CI, pas de la contourner par un repli silencieux) + gcc/CGO pour
## la baseline (le script bascule seul sur msys64 sous Windows).
# GOWORK=off : le filet juge les briques à la version de go.mod, jamais un espace de travail local.
gate-push: export GOWORK = off
gate-push:
	@command -v golangci-lint >/dev/null 2>&1 || { \
		echo "[gate-push] golangci-lint absent du PATH — gate impossible à reproduire."; \
		echo "  Installation : https://golangci-lint.run/usage/install/ (version CI : v2.12.2)"; \
		exit 1; \
	}
	cd $(GO_API_DIR) && golangci-lint run --timeout 15m --new-from-merge-base=origin/main
	"$(MAKE)" replay-equiv
	cd apps/web && npm run typecheck
	cd apps/web && npm run lint
	bash scripts/check_test_baseline.sh tests

## Coverage ratchet (Gap 4 / Phase 5.1 strict).
go-api-test-coverage-ratchet:
	./scripts/check_coverage_ratchet.sh

## Go API: génère les types depuis openapi.yaml
go-api-gen:
	cd $(GO_API_DIR) && make gen
