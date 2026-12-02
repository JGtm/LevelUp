# Temps forts — conception du détecteur (item 0.0)

Rédigé le 2026-11-30, en lecture seule. Base : `release/v8.3.0`, décodeur v1.6.1 (`apps/go-api/go.mod:14`),
artefacts de rejeu de schéma 128. Chemins relatifs à `apps/go-api/` (Go) et `apps/web/src/` (web).

Chaque affirmation porte « vérifié » (relu dans le code ou mesuré sur disque) ou « déduit » (raisonné, avec ce
qui le vérifierait).

## 1. Conclusion

- Le document de rejeu suffit pour tous les signaux de D-1. Aucun film n'est relu, aucune base n'est ouverte.
  (vérifié pour 7 signaux sur 9, déduit pour 2 : voir la table)
- Le calcul pour tous les joueurs du film coûte 1 à 26 ms par match. La lecture de l'artefact coûte 86 ms en
  moyenne. Calculer tous les joueurs ou les seuls joueurs sélectionnés coûte donc la même chose. (vérifié)
- D-7 est confirmée par la mesure : un fichier par match, tous les joueurs, 2 à 15 Ko compressé. (vérifié)
- Une limite compte : sur environ 1 match sur 7, le plus souvent à grand effectif, l'élimination ne nomme pas
  sa victime. Distance et arme n'y sont pas lisibles. (vérifié sur un échantillon de 40 artefacts)

## 2. Mesures faites

Dossier mesuré : le dossier des artefacts de Halo Infinite du poste (`PathResolver.ReplayArtifactsDir`,
`internal/domain/title/registry.go:910`). Rien n'a été régénéré ni écrit. Les mesures sont faites par un script
Node jetable, un artefact à la fois.

| Mesure | Valeur | Statut |
|---|---|---|
| Artefacts présents | 1 457, 2 711 Mo au total | vérifié |
| Taille compressée | médiane 1,6 Mo ; 9 sur 10 sous 2,4 Mo ; maximum 11,4 Mo | vérifié |
| Taille une fois décompressé | 5 à 13 Mo en 4 contre 4 ; 48 à 63 Mo pour les deux plus gros | vérifié |
| Part des pistes dans le document | environ 75 % des octets | vérifié sur 7 artefacts |
| Lecture et analyse du JSON (Node) | 86 ms en moyenne, 409 ms au maximum | vérifié sur 40 artefacts |
| Mémoire du processus (Node) | 99 Mo pour un artefact médian, 489 Mo pour le plus gros | vérifié |
| Détection naïve, tous les joueurs | 1 à 3 ms à 8 joueurs ; 13 à 26 ms à 24 joueurs | vérifié sur 7 artefacts |
| Sortie, tous les joueurs, sans seuil | 10 à 19 Ko (2 à 4 Ko compressé) à 8-11 joueurs ; 62 à 78 Ko (10 à 15 Ko compressé) à 24 joueurs | vérifié |
| Moments bruts par joueur et par match | 5 à 17 avant tout seuil | vérifié |

Contenu moyen d'un match (échantillon de 40) : 12 entrées de roster, 109 éliminations, 45 médailles.
Les 40 portent des éliminations, des médailles, la vie et le bouclier, la chronologie du score et l'horloge.

Le temps Go n'est pas mesuré : aucune compilation n'a été lancée. Déduit : `json.Unmarshal` vers la structure
complète du document est 2 à 4 fois plus lent que Node, soit 0,2 à 0,4 s par match médian. Vérification : un
test de mesure dans l'item 0.1.

## 3. Signaux de D-1 : lisibles, et comment

Unité de temps : `t` est une image, à multiplier par `frameIntervalMs` (33 ms). Un joueur se désigne par son
xuid ; une piste (`tracks[]`) est une vie d'un joueur, avec `slot`, `team`, `xuid`. Les calques rangés par
`slot` se rattachent au joueur par la piste de même `slot` vivante à l'instant.

| Signal | Champs du document | Lecteur existant | Lisible |
|---|---|---|---|
| Médailles | `medals[]` : `t`, `ms`, `xuid`, `id`, `name` (`domain/replaydoc/medals.go:10`) | `service/replay_medal_labels.go` ; conversion `service/replayview/convert_document.go` | oui, vérifié (40 sur 40) |
| Éliminations | `eliminations[]` : `t`, `xuid` ou `place`, `victim`, `headshot`, `perfect` (`replaydoc/eliminations.go:14`) | `features/match-replay/model/eliminationMarks.ts:131` | oui, vérifié ; victime absente sur 6 matchs de l'échantillon |
| Vie et bouclier à l'instant | `tracks[].points[].sh` et `.hp` (`replaydoc/document.go:149-150`) | `lib/replay/playerState.ts:109-110` (dernière lecture tenue) ; `analysis/shieldcycle/shieldcycle.go:55` | oui, vérifié : bouclier lu pour 75 à 90 % des éliminations en 4 contre 4, 50 à 65 % à 24 joueurs |
| Rapport de force | pistes vivantes à l'image `t`, par `team`, avec `x`, `y`, `z` | `sync/replayartifacts/raster.go:163` (`pistesDeLArtefact`) | oui, vérifié |
| Séries proches du seuil | `eliminations[]` triées par joueur ; morts par `victim`, fin de piste (`endReason`) et `neutralDeaths[]` | `features/match-replay/model/killFeedLogic.ts:339` | oui, vérifié |
| Distance | positions du tueur et de la victime à `t` | `analysis/weapon_range.go:76` (`MeasuredKill`, lu depuis la base) | oui quand la victime est nommée, vérifié |
| Arme | `damage[].w` : arme du dernier tir de l'auteur dans les 2 s (`replaydoc/damage.go:10`) | `features/match-replay/model/playerInstantEstimates.ts:257` | estimation : 90 à 97 % des éliminations en 4 contre 4, vérifié |
| Objectifs | `flagCarries[].spans[]` (`state`, `t0`, `t1`, `xuid`), `zoneStates[].spans[]`, `bombArmings[]`, `skullCarries[]`, `objectives[]` (`replaydoc/objectives.go`) | `features/match-replay/model/objectiveMark.ts:125,141` ; `model/bombCountdown.ts:53` | drapeau : vérifié sur 2 artefacts ; zones, bombe, crâne : déduit (aucun dans les 7 artefacts ouverts) |
| Score par action | `scoreActions[]` : `t`, `xuid`, `name`, `points`, `target` (`replaydoc/score_actions.go:13`) | `features/match-replay/model/playerInstantScore.ts:54` | oui : présent sur 36 matchs sur 40, complet sur 34, vérifié |
| Moment du match | `scoreTimeline.teams[].total[]`, `targetScore`, `roundClock[]` (`left`, `limit`, `state`) | `features/match-replay/model/hillHoldLogic.ts:79` ; `analysis/leadshare/leader.go:65` | oui, vérifié (40 sur 40) |
| Équipement | `grappleLines[]` (`slot`, `t0`, `t1`), `equipmentEpisodes[]` (`slot`, `fam`, `t0`, `t1`) | `features/match-replay/layers/grappleLayer.ts:61` ; `model/equipmentFx.ts:50` | grappin : vérifié ; répulseur : déduit (`knockbacks[]`, `abilityImpulses[]` non ouverts) |
| Véhicules | `vehicles[].rides[]` (`xuid`, `t0`, `t1`), `vehicles[].destruction` (`by.xuid`, `killed[]`) (`replaydoc/vehicles.go:37,111`) | `service/replay_destruction_causes.go` | oui, vérifié (6 à 17 destructions par match à véhicules) |
| Densité d'action | éliminations, morts et médailles datées | voir § 4 | oui, vérifié |

Trois précisions.

- **Victime absente.** Sur 6 matchs de l'échantillon de 40, des éliminations n'ont ni `victim` ni
  `victimPlace` : 4 matchs en totalité, 2 en partie. Les 4 matchs sans aucune victime n'ont aucune action de
  score. (vérifié) La victime vient donc probablement des actions de score. (déduit ; à confirmer dans le
  décodeur) Sur ces matchs, distance et arme manquent. Le détecteur traite l'absence comme « non mesuré »,
  jamais comme zéro.
- **Arme exacte.** L'élimination ne porte pas d'arme. Le fil des morts du rejeu la tient de la base, pas du
  document (`features/match-replay/hooks/useReplayTimeline.ts:356`, vérifié). Proposition : s'en tenir à
  `damage[].w` pour la 8.3.0, et mesurer en 0.3 si le signal « arme » apporte quelque chose.
- **Vie non lue.** `sh` et `hp` sont absents de la plupart des points : la valeur se lit en remontant à la
  dernière lecture de la même vie, comme le fait le web. Un calque `vitals[]` plus dense existe dans
  l'artefact (vérifié), sans lecteur dans LevelUp (`internal/testutil/replay_non_servis_v160.go:30`). L'item
  0.1 peut comparer les deux sources.

## 4. Analyses à réutiliser

Skill `go-features` relu. Le détecteur est pur : il reçoit ses propres types, comme `analysis/tactical`. La
conversion depuis le document vit hors de `analysis/` (voir § 6).

| Besoin | Existant | Usage |
|---|---|---|
| Densité d'action | `narrative.ComputeMatchIntensityProfiles` (`analysis/narrative/intensity.go:43`), `NormalizeIntensityBuckets` (`:117`) | réutilisable tel quel : le nombre de tranches est un paramètre ; avec une tranche de 10 s, il donne la densité dans le temps (vérifié sur la signature ; l'effet sur les votes se mesure en 0.3) |
| Cadence par joueur | `narrative.ComputeCadenceProfiles` (`analysis/narrative/cadence.go:44`) | tranches de 60 s par joueur : trop large pour un moment, utile comme contrôle |
| Séries | `analysis.LongestRun` (`longest_run.go:17`), `ComputeMaxKillingSpree` (`max_killing_spree.go:33`) | plus longue série entre deux morts |
| Première élimination | `analysis.FirstBlood` (`first_blood.go:10`) | signal « ouverture du match » |
| Score dans le temps | `leadshare.ScoreAt`, `LeaderStates`, `Changes` (`analysis/leadshare/leader.go:49,65,103`) | score à une image, changements de meneur : sert « score serré » et « point décisif » |
| Retournement | `analysis.BuildScoreSnapshots`, `ComputeDominanceFlag` (`comeback.go:79,116`), `BuildObjectiveScoreSnapshots` (`comeback_objective.go:36`) | dit si le match est un retournement ; borne la fenêtre où un moment pèse plus |
| Prolongation | `analysis.ComputeOvertime` (`overtime.go:38`) | durée écoulée contre durée réglementaire ; l'horloge du document donne les deux |
| Bris de bouclier | `shieldcycle.Cycles` (`analysis/shieldcycle/shieldcycle.go:55`) | élimination juste après un bris subi |
| Portée | `coordination.APortee` (`analysis/coordination/vies_pres_ou_seul.go:150`) | prédicat « à portée » pour compter alliés et adversaires autour |
| Pistes | `tactical.Piste`, `tactical.PointPiste` (`analysis/tactical/tracks.go:77,84`) | types de piste déjà alimentés depuis l'artefact |
| Nombres sûrs | `analysis.SafeRatio`, `SanitizeFloat` (`math_safe.go`) | aucune note infinie ni indéfinie |

Écartés, avec le motif :

- `analysis/match_impact.go` (`ComputeMatchImpactFull`, `:81`) et les rôles de `narrative` : un verdict par
  match, sans instant. Ils ne placent pas un moment. (vérifié)
- `port/highlight_events.go` et `games/halo_infinite/film_highlight_events.go` : événements de la base ou du
  film. Le détecteur part du document rangé, qui porte déjà médailles et éliminations. (vérifié)
- `analysis/weapon_range.go` : agrège des distances lues en base. Seul son type `MeasuredKill` inspire la forme.

## 5. Démarche reprise de csstat

Seule la démarche est reprise, sans code. Ordre proposé pour le détecteur large (0.1) puis le détecteur (A.1) :

1. Une note par élimination : base, plus chaque signal retenu en 0.3 avec son poids nommé.
2. Regroupement par joueur : éliminations séparées de moins d'une fenêtre (6 s dans la mesure, à régler en 0.3).
3. Coupures nettes : mort du joueur, fin de manche (horloge arrêtée, `roundClock[].state`), fin de sa présence.
4. Moments d'objectif : capture, zone, bombe, crâne, notés par les points de l'action de score quand ils existent.
5. Bornes : marge avant et après selon le type, coupées à la mort du joueur.
6. Fusion des moments proches du même joueur ; chevauchement tranché par la meilleure note.
7. Tri par note, par joueur.

## 6. Rangement et calcul (D-7)

**Où ranger.** Un fichier par match, dans un sous-dossier du dossier des artefacts, par exemple
`highlights/{short8}.json.gz`, sur le modèle du fichier tactique (`rasters/`, méthode
`PathResolver.TacticalRasterPath`, `internal/domain/title/registry_tactical.go:44`). Pas à plat dans le dossier :
un nom en `.json.gz` y serait pris pour un artefact (`title.IsReplayArtifactFile`, `film_id.go:111`).
(prédicat vérifié ; collision déduite) La purge des artefacts doit aussi retirer ce fichier
(`replaybuild/artifact_purge.go`). (déduit : à relire en A.3)

**Quand calculer.** Les dérivations existent déjà pour cela : elles partent de « un artefact vient d'être
rangé », lisent le document une fois et le passent à chaque projection (`sync/replayartifacts/derivations.go`,
vérifié). Les temps forts deviennent une projection de plus, comme le fichier tactique
(`projeterRastersTactiques`, `raster.go:345`). Coût ajouté après une cuisson : la détection seule, 1 à 26 ms.

**Révision.** Le fichier porte en tête la révision du détecteur et la version de schéma de l'artefact. La
fraîcheur se lit sur les 2 premiers Ko, comme `replayartifact.SidecarRasterCourantRapide`
(`internal/replayartifact/sidecar_raster.go:56`, vérifié). Ne pas réutiliser `DerivationsRev`
(`replaybuild/derivations_index.go:66`) : la changer rejoue toutes les familles, dont celles qui écrivent en
base. (vérifié) Aucune révision n'est rangée en base : rien n'est écrit dans une base partagée.

**Taille.** Tous les joueurs : 2 à 15 Ko compressé par match, soit moins de 10 Mo pour les 1 457 matchs du
poste, contre 2 711 Mo d'artefacts. Joueurs sélectionnés seuls : environ 8 fois moins à 8 joueurs, pour le même
temps de calcul. (vérifié pour un match ; total déduit par multiplication) Le gain ne justifie pas un recalcul
à chaque changement de sélection.

## 7. Rattrapage au démarrage sans dépasser la mémoire

Le coût est la lecture de l'artefact, pas la détection. Règles proposées :

1. **Un document à la fois.** Lire, détecter, écrire, relâcher, puis passer au suivant. Pas de lot de 5 comme
   `lotDeDerivations` (`derivations_backlog.go:92`) : cinq gros artefacts lus ensemble dépasseraient 2 Go.
   (déduit de 489 Mo mesurés pour le plus gros)
2. **Pas de parallélisme.** Un seul travailleur. Le rattrapage complet du poste prend alors 2 à 10 minutes
   (1 457 × 0,1 à 0,4 s). (déduit ; mesuré en A.3) Deux travailleurs doubleraient la mémoire pour gagner
   quelques minutes, une seule fois par révision.
3. **Liste par dossier, pas par joueur.** Le fichier couvre tous les joueurs du film : il suffit de lister le
   dossier (`replayartifact.List`, `internal/replayartifact/gate.go:230`) et de comparer l'en-tête. Le plan
   écrit « joueur suivi par joueur suivi » : ce découpage n'apporte rien ici. (déduit ; écart à noter en A.3)
4. **Du plus récent au plus ancien**, pour servir d'abord les matchs regardés (ordre des autres rattrapages).
5. **Reprise sans état.** Un arrêt en cours ne perd rien : au redémarrage, les fichiers déjà à la bonne révision
   sont sautés. Même principe que `kickoff.Backfill` (`internal/sync/kickoff/backfill.go:56`), sans écriture.
6. **Céder la place.** Tâche de fond qui attend pendant une partie et pendant une synchronisation, comme
   `replayregen` (`waitTurn`, `internal/replayregen/service.go:352`).
7. **Journal.** Début, fin, compte et durée (`slog.InfoContext`) ; un artefact illisible est compté et sauté.

Mémoire attendue : environ 100 Mo pour un match médian, 500 Mo pour le plus gros, relâchés entre deux
documents. (mesuré sous Node ; ordre de grandeur déduit pour Go, à mesurer en A.3)

Réduction possible, seulement si la mesure de A.3 la réclame : désérialiser vers une structure réduite aux
champs lus. Les pistes font 75 % des octets et le détecteur en a besoin ; le gain serait donc faible. (déduit)

**Serveur hébergé.** La détection y tourne aussi (D-4). Son horizon de rattrapage est déjà plus court
(`BacklogHorizonHeberge = 64`, `sync/replayartifacts/backlog.go:76`, vérifié). Un document à la fois y tient la
même borne de mémoire.

## 8. Points ouverts

- Victime absente sur environ 1 match sur 7 : accepter des temps forts moins riches sur ces matchs, ou
  demander le champ au décodeur. Une demande au décodeur revient au user avant tout code (règle du plan).
- Répulseur, zones, bombe et crâne : champs lus dans les types, pas sur un artefact. Le détecteur large (0.1)
  doit inclure au moins un match de chaque mode pour le vérifier.
- Temps de lecture en Go et mémoire réelle : à mesurer en 0.1 ou A.3.
