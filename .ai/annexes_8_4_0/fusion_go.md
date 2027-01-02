# Fusion Go de la scène 3D avec l'amont `4a2f260e` (2026-12-29)

Dépôt `JGtm/installation-08`, branche `feat/amont-go`. Trois commits locaux après `099a8d50`, rien de poussé :

- `16ecd65e` : conflits Go fermés sur le décodeur publié v1.12.2.
- `16a78a4b` : construction de modèles d'armes coupée dans l'hôte, anciens maillages Forge comptés et supprimés avec leur carte.
- `2c3d95a0` : bibliothèque des véhicules comptée et préparée, chemin d'import gardé par la synchronisation CUI, docs.

## Contrôles (vérifié)

| Contrôle | Résultat |
|---|---|
| Marqueurs de conflit dans `*.go` | 0 |
| `go build ./...`, `go vet ./...` | propres |
| `genhostserver.mjs --check` | 150 fichiers, 0 périmé, 38 routes liées sur 108 |
| `sqlite` dans `internal/hostserver` | aucun |
| Tests `hostserver`, `theater`, `meshjobs`, `mapmesh`, `build`, `haloapi`, `store`, `refdata` | verts |
| Test `internal/build/publishedcontract` | ROUGE, attendu (voir plus bas) |
| Tests `cmd/...` | 2 rouges, anciens |

`gofmt` (fins de ligne CRLF ignorées) signale 6 fichiers. Pour `fetch_player.go` et `serve_ledger_test.go`, les écarts sont identiques à ceux de `4a2f260e` (vérifié). Les 4 autres sont signalés aussi à `4a2f260e` ou en sont la copie générée (déduit : écarts non comparés ligne à ligne).

## Choix là où une intention a changé

| Endroit | Choix |
|---|---|
| `serve_coatings_setup.go` | Notre arrêt propre (contexte, `closed`, `wg`) et son `rebuild` combinés ; la relance tourne dans une goroutine suivie par `wg`. |
| `meshjobs/runner.go`, `EnqueueFirst` | Une demande réelle retire la marque « d'avance » et passe la construction en « attendue ». Test ajouté. |
| `mapmesh.go` | Ses lectures parallèles, avec `gameRoot` porté par `lighting`. |
| `build/options.go` | Son bloc ; notre `EntreeDuDrapeau` ; `WithSeats` et `filmSeats` supprimés. |
| `serve_ledger.go`, actions | `actions()` lit les gestes et rechargements publiés. L'événement « saut » disparaît : le décodeur publié n'a pas d'action de saut (les postures de saut restent listées). |
| `serve_ledger_places.go`, pings | Type « enemy » sur `p.Enemy` (notre comportement), sans compte d'ennemis. |
| `serve_ledger_rounds.go` | Horloge de manche lue depuis notre liste (`t`, `left`, `state`). |
| `serve_ledger_rounds_test.go` | Le test convertit l'ancienne forme de `testdata/round_transitions.json` ; le fichier reste inchangé car les tests web le lisent. |
| `refdata/labels.go` | `launchSpeeds` retiré. |
| `routes.txt` | 3 routes ouvertes, 4 refusées, comme demandé. |
| `host.go` | `labelRev` rempli ; `weaponModels` reste nil. Test : la route répond « connu, 0 à construire » et ne crée aucun dossier. |
| `host_usage.go`, `host_remove.go` | Les maillages Forge d'anciennes révisions comptent avec leur carte et partent avec elle ; les bibliothèques partagées ne sont jamais supprimées. Tests ajoutés. |
| `host.go`, `libraryFolders` et `libraryJobs` | Bibliothèque `vehicles` ajoutée : elle est donc préparée au démarrage. |

### Générateur : fichiers exclus et fichiers qui résistent

Exclus : `pro_*`, `fetch_player.go`, `gamecms_file.go`, `env_file.go`.

Gardés, car la compilation casse sans eux :

| Fichier | Utilisé par |
|---|---|
| `gpu_adapter*` | `serve.go`, `build_identity.go`, `system_info.go` |
| `gpu_counters_windows` | `diag_sampler.go` |
| `priority_flag*` | `serve.go` |
| `update_signer*` | `self_update.go` |
| `cpuprofile` | `serve_jobs.go` |
| `startup_failure` | `browser.go`, `serve.go`, `serve_launch*.go` |

## À rebrancher avec v1.13.0

| Fichier (`cmd/infinite-theater-3d/` sauf mention) | Ce qui manque | Code amont à remettre (`4a2f260e`) |
|---|---|---|
| `serve_ledger.go`, `shots()` (l. 541) | `Shot.SecondBarrel` | `serve_ledger.go` l. 552-553 (`facts["secondBarrel"]`), et l'assertion de `TestRankedHeatwaveIsNamed` (`serve_weapons_doc_test.go` l. 82). D'ici là, le commentaire de `ledgerRevision` (`serve_ledger_cache.go` l. 59) est faux. |
| `serve_ledger_places.go`, `pings()` (l. 315) | compte d'ennemis d'un ping | `serve_ledger_places.go` l. 332-339 (`EnemyCount`, `enemies`), et le cas retiré de `serve_ledger_pings_test.go`. |
| `internal/refdata/labels.go`, avant `Labels()` (l. 215) | `LabelCatalog.LaunchSpeeds` | `labels.go` l. 183 (table `launchSpeeds`) et l. 261 (affectation). |
| web (`generated.ts`, frontière de lecture) | `controlSpans[]`, `grenadeSwaps[]`, montant de dégât, vitesse du corps | aucune ligne Go. |
| web, horloge de manche | prolongation `overtimeClock[]` | aucune ligne Go ; le web doit convertir la liste publiée en `points` (`remainingS` = `left`, `limitS` = `limit`, `rate` = `state`). |

Hors liste v1.13.0 :

- Section « activations d'équipement » retirée (décidé). Amont : `serve_ledger_more.go` l. 442-472.
- Événement « saut » du journal (amont schéma 111) : aucun équivalent publié ni annoncé.

## Tests rouges

Anciens, rejoués sur `4a2f260e` (dossier `installation-08-wt-amont`) avec les mêmes messages (vérifié) :

- `TestSelfUpdateApplySwap` : compare un chemin Windows long à sa forme courte `~1` du dossier temporaire du poste.
- `TestSelfUpdateRefusesAnotherSigner` : « started a refused update », « an unsigned update went into a signed copy ».

Nouveau et attendu, pas une correction Go possible : `TestSceneReadsOnlyWhatTheDecoderPublishes`. Le `generated.ts` de l'amont type `controlSpans` et `grenadeSwaps`, que v1.12.2 n'écrit pas. Ce test n'existe pas chez l'amont. Il reste rouge jusqu'à v1.13.0 ou jusqu'au travail web.

La pile « assignment to entry in nil map » dans la sortie des tests `cmd` est voulue : c'est le faux processus de décodage en mode « panic » (`decodechild_test.go`).

## Découvertes (non traitées)

- `third_party/README.md` l. 154 cite encore le décodeur v1.10.0 (le `go.mod` est en v1.12.2).
- `host.go` : le commentaire de `ErrNoNetwork` est placé au-dessus de `ErrGameNotFound`.
- `RemoveMap` laisse le dossier d'effets `maps/<clé>.fx/` d'une carte (compté dans « autre »).
