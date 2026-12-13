// Package games — interfaces title-aware pour les services produit.
//
// Phase B du plan multi-titres : sépare en 2 interfaces (SRP) la lecture
// canonique services et l'exposition des libellés sémantiques.
//
//   - TitleDataAdapter : transforme le stockage propre du titre (DuckDB,
//     fetcher live, etc.) vers le canonique services consommé par les
//     services produit (career, home, match view…).
//
//   - TitleSemanticAdapter : expose les FieldMappingSet/AssetMappingSet/
//     OutcomeMappingSet chargés depuis les TOML versionnés Git.
//
// Les deux interfaces sont injectées séparément dans les services produit.
// Un service ne dépend que de ce dont il a besoin (data, semantic, ou les deux).
package games

import (
	"context"
	"errors"

	"levelup/go-api/internal/games/canonical"
	"levelup/go-api/internal/games/mappings"
)

// ErrCapabilityNotSupported est retournée par les méthodes Load* d'un
// TitleDataAdapter quand la capability requise est absente du titre.
//
// Comportement attendu côté caller : ne pas considérer comme une erreur
// inattendue, plutôt comme un signal de dégradation gracieuse (cf. plan §5.7).
var ErrCapabilityNotSupported = errors.New("capability not supported by title")

// ErrTitleNotResolved est retournée par le Resolver quand un slug est inconnu.
var ErrTitleNotResolved = errors.New("title slug not resolved")

// CapabilityKey identifie une capability produit (au sens HALO_INFINITE_CAPABILITY_MAP.md).
type CapabilityKey string

const (
	CapMatchHistory       CapabilityKey = "match.history"
	CapMatchDetailCore    CapabilityKey = "match.detail.core"
	CapMatchSkillSnapshot CapabilityKey = "match.skill.snapshot"
	CapCareerProgression  CapabilityKey = "career.progression"
	CapCareerRankCatalog  CapabilityKey = "career.rank_catalog" // rangs de carrière = catalogue table-backed avec icône par palier (Infinite ; absent pour h5, SR numérique)
	CapPveFirefight       CapabilityKey = "pve.firefight_stats"
	CapTimeseries         CapabilityKey = "analytics.timeseries"
	// CapAnalyticsCareerXPEstimate — série « XP de carrière (estimée) » par match sur
	// la page Timeseries (XP = multiplicateur d'éra × personal_score). Halo Infinite
	// uniquement (progression Career Rank fondée sur le Personal Score) ; ABSENTE pour
	// un titre à système d'XP distinct (Halo 5 = Spartan Rank). Lue via CapabilityMap
	// au service Timeseries (jamais de slug ==).
	CapAnalyticsCareerXPEstimate CapabilityKey = "analytics.career_xp_estimate"
	CapScoreboardExtra           CapabilityKey = "match.scoreboard.extra" // champs étendus du scoreboard
	CapCitationsEngine           CapabilityKey = "citations.engine"       // moteur de citations
	CapEngagement                CapabilityKey = "engagement.score"       // score + courbe + coefficients d'engagement
	CapBattlePass                CapabilityKey = "battlepass.progression" // progression battle pass / season pass
	CapChallenges                CapabilityKey = "challenges.surface"     // surface défis (hebdo/quotidiens)
	// Timeline d'événements de match (canonical MatchEvents). Halo 5 natif ;
	// Infinite reconstitué depuis highlight_events (cf. PLAN_CANONICAL_MATCH_EVENTS).
	CapMatchEventsTimeline  CapabilityKey = "match.events.timeline"   // timeline horodatée (kills/médailles/armes/spawns)
	CapMatchKillfeedPerKill CapabilityKey = "match.killfeed.per_kill" // arme PAR kill (Halo 5 natif ; Infinite degraded RE film)
	CapMatchEventsSpatial   CapabilityKey = "match.events.spatial"    // positions monde x,y,z (Halo 5 ; Infinite not_exposed)
	// Commendations NATIVES par match (Halo 5 natif : carnage
	// ProgressiveCommendationDeltas → match_commendations, AXE B prod-gate).
	// DISTINCTE de citations.engine (moteur de citations DÉRIVÉ d'Infinite) :
	// affichage NATIF tel quel, pas de reconstruction par tier/composite.
	CapCommendationsNative CapabilityKey = "commendations.native"

	// CapWeaponAccuracy — précision PAR ARME : tirs au but / tirs tirés par arme.
	// Dérivée des compteurs ShotsFired/ShotsLanded (Halo 5 natif, events
	// weapon_drop → table weapon_accuracy, somme par (xuid, weapon_id)) OU d'une
	// précision directe par arme si un titre la fournit telle quelle.
	//
	// Infinite : supported depuis le 2026-12-07. Le taux est lu du bilan par arme du film
	// (`shared.match_weapon_accuracy`, cf. CapFilmWeaponAccuracy), pour les seuls joueurs dont les
	// données suffisent, et chaque arme porte l'indication « approximatif » quand une règle ajustée ou
	// un repli du décodeur entre dans son compte. Mesure finale (plan de précision de la Fiesta, 6.3) :
	// les armes à arme dominante (>= 80 % des tirs, >= 12 joueurs) tiennent à 1,5 point de l'API au plus
	// (MA40 1,3 ; BR75 1,2 ; Sidekick 1,5 ; Bandit 1,4 ; S7 1,3) ; le Needler (5,0) et la variante du
	// Bandit lue surtout en 1.11 (12,7) restent approximatifs. Le retrait du 2026-09-01 (numérateur du
	// film non fiable, ordre MA40/Sidekick inversé) est levé par cette mesure, pas par une opinion.
	CapWeaponAccuracy CapabilityKey = "match.weapon.accuracy"

	// CapPlaylistCategoryStrip — le libellé de playlist du titre porte un préfixe
	// de CATÉGORIE matchmaking à retirer pour l'affichage (ex. Halo Infinite :
	// "Arène delta : Héritage" → "Delta : Héritage"). Déclarée pour les titres dont
	// les noms de playlist officiels sont ainsi préfixés ; ABSENTE pour un titre dont
	// le nom officiel n'a pas de préfixe (ex. Halo 5 : "Super Fiesta Fête" doit rester
	// entier — le strip Infinite le tronquerait en "Fête"). Lue via CapabilityMap au
	// site de résolution du libellé (jamais de slug ==).
	CapPlaylistCategoryStrip CapabilityKey = "playlist.label.strip_category"

	// CapMatchObjectiveStats — stats objectifs PAR JOUEUR PAR MATCH des modes à
	// objectif (CTF/Zones (Strongholds+KOTH)/Oddball), extraites nativement du
	// payload GetMatchStats (Players[].PlayerTeamStats[0].Stats.<BlocMode>) et
	// stockées dans shared.match_objective_stats. Halo Infinite : supported.
	// Halo 5 : not_exposed (le carnage n'agrège pas ces objectifs ; promotion
	// degraded par agrégation d'impulses = chantier ultérieur distinct). Gouverne
	// le chemin de DONNÉES serveur (JOIN _latest au scoreboard/synthesis/squad) ;
	// la porte d'AFFICHAGE UI passe par la capability title-level `objective_stats`
	// (registry.go, useCapability). Cf. PLAN_V72_OBJECTIVE_STATS.md.
	CapMatchObjectiveStats CapabilityKey = "match.objective.stats"

	// CapFilmKillSource — le titre expose un FILM Theater dont le décodeur sait
	// extraire, PAR MORT, les deux vérités : le crédit du kill-feed et la SOURCE
	// DU DÉGÂT FATAL (lue dans le dead-state de la victime). Gouverne le
	// collecteur `internal/sync` qui remplit `shared.match_kill_events`.
	//
	// Halo Infinite : supported (décodeur `games/halo_infinite/film/internal/facts/killsource`).
	// Halo 5 : ABSENTE — son format de film est différent ET ses mécaniques de
	// kill sont natives dans le carnage (CapNativeKillMechanics), donc il n'a
	// aucun besoin d'un décodeur de film pour la même information.
	//
	// ⚠ Clé FINE et pas fourre-tout : les tirs par arme (`match_weapon_shots`) et
	// la précision par arme sont des familles de données DISTINCTES, chacune avec
	// ses réserves de publication. Un titre peut avoir l'une sans les autres —
	// c'est l'arbitrage §4.3 du plan de branchement. Ne JAMAIS élargir cette clé
	// pour couvrir « tout ce qui vient du film ».
	//
	// Nommage : le plan proposait `film_kill_source` ; la convention du
	// vocabulaire est le point (`match.objective.stats`, `playlist.label.…`),
	// d'où `film.kill_source`. Même clé, écriture du dépôt.
	CapFilmKillSource CapabilityKey = "film.kill_source"

	// CapFilmWeaponShots — la VENTILATION DES TIRS PAR ARME décodée du film
	// (`shared.match_weapon_shots`, grain joueur × arme × match). Deuxième famille
	// de données du film, distincte du kill enrichi : elle sort de la MÊME passe de
	// décodage mais répond à une autre question, et elle a ses propres réserves.
	//
	// Halo Infinite : supported (producteur `sync/killcollector/shots.go`, k = 1,
	// 84 % des joueurs en mode standard ; Fiesta et BTB NON livrables).
	// Halo 5 : ABSENTE — pas de décodeur de film, et ses compteurs de tirs sont
	// natifs (cf. CapWeaponAccuracy, events weapon_drop).
	//
	// ⚠ CETTE CLÉ GOUVERNE LE STOCKAGE, PAS UNE PUBLICATION. La table STOCKE des
	// COMPTES ; elle ne publie aucun TAUX. Le taux par arme est la famille
	// `match.weapon.accuracy`, et pour Infinite il n'est pas publiable (voir sa
	// documentation : il inverse l'ordre MA40/Sidekick). Un titre peut donc avoir
	// celle-ci sans celle-là — c'est exactement pourquoi ce sont deux clés.
	CapFilmWeaponShots CapabilityKey = "film.weapon_shots"

	// CapFilmKillPositions — les COORDONNÉES MONDE tueur/victime par kill, décodées du
	// MÊME film que le kill enrichi (`shared.kill_positions`, grain kill, jointes par
	// (match_id, killer_xuid, time_ms)). Troisième famille de données du film, distincte
	// du kill enrichi ET des tirs par arme : elle sort de la MÊME passe de décodage
	// (`sync/killcollector`, G.2bis) mais répond à une troisième question (OÙ, pas QUI
	// ni QUOI), et elle a ses propres réserves — plancher de couverture mesuré 75,8 %
	// (36 artefacts, 1 994 couples), tolérance 120 ms, positions absentes JAMAIS
	// approchées (règle de prudence, cf. games/halo_infinite/film/replay/killpos.go).
	//
	// Halo Infinite : supported (décodeur du film + catalogue de bornes de
	// déquantification par carte, 79 cartes). Halo 5 : ABSENTE — ses positions sont
	// NATIVES dans le carnage (KillerWorldLocation/VictimWorldLocation, cf.
	// `match.events.spatial` = supported, `games/halo_5/ingest/positions.go`) : il n'a
	// aucun besoin d'un décodeur de film pour la même donnée.
	//
	// ⚠ Clé FINE, même doctrine que `film.kill_source`/`film.weapon_shots` : ne pas
	// l'élargir pour couvrir un autre axe du film. ⚠ CETTE CLÉ GOUVERNE LA CAPTURE
	// (l'écriture), PAS LA LECTURE : la lecture canonique (`match.events.spatial`) reste
	// `not_exposed` pour Infinite tant qu'aucun consommateur ne lit `kill_positions`
	// pour ce titre (G.3, hors périmètre G.2bis) — les deux clés répondent à des
	// questions différentes, comme `film.weapon_shots` (stockage) et
	// `match.weapon.accuracy` (publication) le font déjà.
	CapFilmKillPositions CapabilityKey = "film.kill_positions"

	// CapFilmUsageSummary — le titre produit, PAR MATCH et PAR JOUEUR, le RÉSUMÉ D'USAGE
	// dérivé de l'artefact de rejeu (tractions de grappin, épisodes de camouflage et de
	// surbouclier, poses d'équipement, objets lâchés, prises de socle d'arme et de bonus),
	// persisté EN BASE au sync (décision utilisateur du 2026-09-04, voie sidecar abandonnée)
	// pour qu'une page d'agrégat (Sessions) le lise sans ouvrir les artefacts (1,8 Mo pièce).
	//
	// Halo Infinite : supported (dérivé de l'artefact qui vient d'être écrit, même étape
	// post-sync que replaybuild — jamais de second décodage de film). Halo 5 : ABSENTE —
	// pas de décodeur de film, donc aucun artefact, donc rien à résumer. Un titre qui ne
	// la déclare pas ne produit AUCUNE ligne, et c'est un silence propre, pas une
	// dégradation.
	//
	// ⚠ Clé FINE, même doctrine que les trois `film.*` ci-dessus : elle gouverne la
	// PRODUCTION du résumé, pas ce qu'une page en affiche. Ne pas l'élargir pour couvrir
	// un autre dérivé du film.
	CapFilmUsageSummary CapabilityKey = "film.usage_summary"

	// CapFilmBombStats — le titre produit, PAR MATCH et PAR JOUEUR, LES CINQ STATISTIQUES
	// D'OBJECTIF DE L'ASSAUT reconstruites du film (`bomb_detonations`, `bomb_arms`,
	// `bomb_grabs`, `time_as_bomb_carrier_seconds`, `bomb_carriers_killed`), persistées dans
	// `shared.match_bomb_stats` (append-only + vue `_latest`).
	//
	// POURQUOI UNE CLÉ NEUVE PLUTÔT QUE `match.objective.stats`. Cette dernière gouverne le
	// JOIN sur `match_objective_stats`, table alimentée par le SYNC API — et l'API 343 ne
	// publie AUCUNE statistique d'objectif pour l'Assaut (la famille `BombStats` du moteur est
	// de la télémétrie Bond, jamais répliquée : mesure du 2026-09-04, cause unique du silence
	// des deux côtés). Ces chiffres-là viennent du DÉCODEUR DE FILM, et la convention du dépôt
	// préfixe `film.*` tout ce qui en vient.
	//
	// Halo Infinite : supported (dérivé de l'artefact qui vient d'être cuit, même étape
	// post-sync que `film.usage_summary` — jamais de second décodage). Halo 5 : ABSENTE — pas
	// de décodeur de film, donc aucun artefact, donc rien à reconstruire. Un titre qui ne la
	// déclare pas ne produit AUCUNE ligne et n'expose AUCUNE colonne : silence propre.
	//
	// ⚠ Clé FINE, même doctrine que les quatre `film.*` ci-dessus : elle gouverne la PRODUCTION
	// et l'EXPOSITION de ces cinq statistiques, rien d'autre du mode Assaut. Ne pas l'élargir.
	CapFilmBombStats CapabilityKey = "film.bomb_stats"

	// CapFilmFlagGrabsNet — le titre produit, PAR MATCH et PAR JOUEUR, LES PRISES DE DRAPEAU
	// BRUTES ET NETTES lues du calque de drapeau de l'artefact, persistées dans
	// `shared.match_flag_grabs_net` (append-only + vue `_latest`).
	//
	// CE QUE « NETTE » VEUT DIRE : le compteur officiel `flag_grabs` compte chaque ramassage,
	// donc aussi le JONGLAGE — un porteur qui lance le drapeau devant lui pour courir plus
	// vite et le reprend une seconde plus tard gagne une prise à chaque aller-retour. Les
	// prises nettes replient ces allers-retours (`objectives.NetFlagGrabs`) ; la mesure
	// du 2026-09-13 chiffre l'écart à 40 % du compteur officiel.
	//
	// POURQUOI UNE CLÉ NEUVE PLUTÔT QUE `match.objective.stats`. Même raison que
	// `film.bomb_stats` ci-dessus : cette dernière gouverne le JOIN sur
	// `match_objective_stats`, table alimentée par le SYNC API. La grandeur nette, elle, ne
	// peut PAS venir de l'API — celle-ci ne publie qu'un total, sans la chronologie de
	// portage qui seule permet de reconnaître un jonglage. Elle vient du film, et la
	// convention du dépôt préfixe `film.*` tout ce qui en vient.
	//
	// ⚠ LA CAPABILITY NE SUFFIT PAS : le titre doit AUSSI déclarer sa fenêtre de jonglage
	// (`regulation.toml`, `[flag_grabs_net] flag_juggle_window_s`). Les deux disent deux
	// choses différentes — « je sais lire ce calque » et « voici ma règle » —, et l'absence
	// de l'une ou l'autre donne le même silence propre : aucune ligne, grandeur non mesurée.
	//
	// Halo Infinite : supported. Halo 5 : ABSENTE — pas de décodeur de film, donc aucun
	// artefact, donc aucun calque de drapeau à lire.
	//
	// ⚠ Clé FINE, même doctrine que les cinq `film.*` ci-dessus : elle gouverne la PRODUCTION
	// et l'EXPOSITION de cette grandeur, rien d'autre du mode CTF. Ne pas l'élargir.
	CapFilmFlagGrabsNet CapabilityKey = "film.flag_grabs_net"

	// CapFilmWeaponTiers — le titre produit, PAR MATCH et PAR JOUEUR, LES PRISES DE SOCLE
	// VENTILEES PAR NIVEAU D'ARME (base / terrain / puissance / non classé / bonus), lues de
	// l'artefact rangé et persistées dans `shared.match_pad_pickups_by_tier` (append-only +
	// vue `_latest`).
	//
	// CE QUE « NIVEAU » VEUT DIRE, et d'où il vient : la nature de l'EMPLACEMENT que le
	// fichier de carte pose (râtelier ou socle de puissance, référence `map_weapon_pads.json`
	// croisée au socle du match à moins d'un mètre), plus l'équipement de DÉPART du film pour
	// le niveau « base ». JAMAIS le nom ni le rôle de l'arme : mesure du 2026-09-14 — 70
	// socles sur 669 portent une arme de rôle « lourd » sur un râtelier, toutes nominales.
	//
	// POURQUOI UNE CLÉ NEUVE PLUTÔT QUE `film.usage_summary`. Cette dernière gouverne le
	// résumé d'usage, qui compte les prises PAR ARME et a donc perdu l'identité du socle. Le
	// niveau ne s'en déduit pas : il lui faut la position du socle et la référence de la
	// carte. La grandeur est produite par une passe DISTINCTE, sur le même artefact, et
	// s'arme donc séparément.
	//
	// ⚠ LA CAPABILITY NE SUFFIT PAS : le titre doit AUSSI déclarer les modes à départs
	// aléatoires (`regulation.toml`, `[weapon_tiers] random_start_mode_tokens`). Les deux
	// disent deux choses différentes — « je sais lire ces socles » et « voici mes modes sans
	// arme de base » —, mais ici l'absence de la seconde n'éteint RIEN : elle fait seulement
	// que plus aucun mode n'est tenu pour aléatoire. C'est la différence avec
	// `film.flag_grabs_net`, dont la fenêtre est indispensable au calcul.
	//
	// Halo Infinite : supported. Halo 5 : ABSENTE — pas de décodeur de film, donc aucun
	// artefact, donc aucun socle à croiser.
	//
	// ⚠ Clé FINE, même doctrine que les six `film.*` ci-dessus : elle gouverne la PRODUCTION
	// et l'EXPOSITION de cette ventilation, rien d'autre des socles. Ne pas l'élargir.
	CapFilmWeaponTiers CapabilityKey = "film.weapon_tiers"

	// CapFilmVehicleUsage — le titre produit, PAR MATCH, par camp, par joueur et par famille de
	// vehicule, LA RESSOURCE VEHICULES DE L'EMPRISE (prises, temps a bord, frags de classe engin
	// apparies aux episodes), lue du calque vehicules de l'artefact range et persistee dans
	// `shared.match_vehicle_takes` (append-only + vue `_latest`).
	//
	// POURQUOI UNE CLE NEUVE. `film.replay_artifact` gouverne l'artefact lui-meme, pas ce que
	// chaque derive en tire ; `film.usage_summary` compte les prises PAR ARME et n'a ni occupation
	// ni episodes. Les prises de vehicule viennent de `vehicles[].rides[]`, une lecture distincte
	// du meme artefact, et elle s'arme donc separement.
	//
	// Halo Infinite : supported. Halo 5 : ABSENTE — pas de decodeur de film, donc aucun artefact,
	// donc aucun calque vehicules : la ressource n'existe pas (D10 de l'onglet).
	//
	// ⚠ Clé FINE, même doctrine que les sept `film.*` ci-dessus : elle gouverne la PRODUCTION et
	// l'EXPOSITION de cette ressource, rien d'autre des vehicules. Ne pas l'élargir.
	CapFilmVehicleUsage CapabilityKey = "film.vehicle_usage"

	// CapFilmLeadShare — le titre produit, PAR MATCH, la MAINMISE : la part de la durée jouée
	// pendant laquelle chaque camp est seul en tête du score, et le nombre de retournements. Lue
	// de la courbe de score de l'artefact rangé (`scoreTimeline.teams[].total`), calculée par
	// `analysis/leadshare` et persistée dans `shared.match_lead_share` (append-only + vue
	// `_latest`).
	//
	// POURQUOI UNE CLÉ NEUVE. `film.replay_artifact` gouverne l'artefact lui-même ; la Mainmise est
	// une projection distincte de son calque de score, qui s'arme séparément.
	//
	// Halo Infinite : supported. Halo 5 : ABSENTE — pas de décodeur de film, donc aucun artefact,
	// donc aucune courbe de score : la mesure n'existe pas.
	//
	// ⚠ Clé FINE, même doctrine que les `film.*` ci-dessus : elle gouverne la PRODUCTION et
	// l'EXPOSITION de cette mesure, rien d'autre du score. Ne pas l'élargir.
	CapFilmLeadShare CapabilityKey = "film.lead_share"

	// CapFilmRoleTimeline — le titre produit, PAR MATCH, LES RÔLES MVP ET LVP DANS LE TEMPS : le
	// titulaire de chaque rôle par tranche de 30 s de la partie jouée, et le temps passé par chaque
	// joueur dans chaque rôle. Lus des compteurs de joueur de l artefact rangé
	// (`scoreTimeline.players[]`) et du tableau final, calculés par `analysis/roletimeline` et
	// persistés dans `shared.match_role_timeline` (append-only + vue `_latest`).
	//
	// Halo Infinite : supported. Halo 5 : ABSENTE, pas de décodeur de film.
	//
	// ⚠ Clé FINE, même doctrine que les `film.*` ci-dessus : elle gouverne la PRODUCTION et
	// l EXPOSITION de cette mesure. Ne pas l élargir.
	CapFilmRoleTimeline CapabilityKey = "film.role_timeline"

	// CapFilmWeaponAccuracy — le titre produit, PAR MATCH, JOUEUR ET ARME, LA PRECISION PAR ARME lue
	// du film : tirs, touches (fractionnaires) et part approximative de chacun, tires du bilan
	// `shotStats[].weapons[]` de l artefact range et persistes dans `shared.match_weapon_accuracy`
	// (append-only + vue `_latest`). Gouverne la PRODUCTION (etape post-sync `replayartifacts`, rattrapage
	// CLI `levelup backfill-weapon-accuracy`) ; l EXPOSITION de la precision par arme est
	// `match.weapon.accuracy` (donnees) et `weapon_accuracy` (title-level, porte d affichage).
	//
	// Halo Infinite : supported. Halo 5 : ABSENTE, pas de decodeur de film (sa precision par arme est
	// native : `weapon_accuracy`, `match.weapon.accuracy`).
	//
	// ⚠ Cle FINE, meme doctrine que les `film.*` ci-dessus. Distincte de `film.weapon_shots`, qui
	// gouverne le STOCKAGE des tirs bruts du decodage (autre table, autre producteur, aucune touche).
	CapFilmWeaponAccuracy CapabilityKey = "film.weapon_accuracy"

	// CapFilmWeaponHeadHits — le titre porte, par ligne de précision par arme, LES TOUCHES A LA TETE (colonne
	// `head_hits` de `shared.match_weapon_accuracy`, catégorie `Headshot` des touches du rejeu) : elle gouverne
	// la production de la colonne et l EXPOSITION de la part des têtes (états `known` / `unknown` / `no_head`
	// du bloc « Précision »). Sans elle, le bloc est servi sans tête (état `unavailable`).
	//
	// Halo Infinite : supported. Halo 5 : ABSENTE, ses touches n ont aucune catégorie.
	//
	// Pendant title-level : `weapon_head_hits` (title.CapWeaponHeadHits), seul visible du web par le
	// bootstrap ; leur égalité est verrouillée par TestWeaponHeadHitsCoarseFineMirror.
	//
	// ⚠ Clé FINE, même doctrine que `film.weapon_accuracy` dont elle est une colonne : ne pas l élargir.
	CapFilmWeaponHeadHits CapabilityKey = "film.weapon_head_hits"

	// CapFilmReplayArtifact — le titre produit L'ARTEFACT DE REJEU 2D lui-même
	// (`data/cache/replays/{slug}/{match}.json`) : trame de positions, kill-feed recalé,
	// score, roster, calques d'objectif. C'est la SOURCE dont les quatre dérivés du film
	// (`film.usage_summary`, `film.bomb_stats`, la timeline d'objectif et les positions
	// keyframe servies à la Match View) sont les projections.
	//
	// Halo Infinite : supported (décodeur `games/halo_infinite/film/internal/grammar` + `replaybuild`). Halo 5 :
	// not_exposed — autre format de film, aucun décodeur, donc aucun artefact possible.
	//
	// ⚠ ELLE GOUVERNE LA PRODUCTION, ET L'AFFICHAGE SUIT (décision utilisateur du
	// 2026-09-05) : sans la
	// clé, l'étape post-sync `sync/replayartifacts` ne met RIEN en file et ne cuit RIEN, et
	// les deux loaders du film de la Match View (`/objective-events`, `/positions`) ne sont
	// pas câblés — les routes rendent alors un 503 `capability_not_supported` au lieu d'un
	// 200 `[]` qui laissait croire à un match sans données. La PORTE D'AFFICHAGE de la page
	// de rejeu, elle, est la capability title-level `replay` (domain/title/registry.go) :
	// même règle que `match.objective.stats` (données) / `objective_stats` (UI).
	//
	// ⚠ Clé FINE, même doctrine que les cinq `film.*` ci-dessus : elle gouverne l'ARTEFACT,
	// pas ce que tel ou tel dérivé en tire — chacun garde la sienne. Ne pas l'élargir.
	CapFilmReplayArtifact CapabilityKey = "film.replay_artifact"

	// CapFilmSpawnForecast — le titre sait PREVOIR OU UN JOUEUR REAPPARAIT : le modele de choix du
	// point de reapparition (`analysis/tactical`, poids versionnes sous `reference/`) et les lectures
	// qui s'en servent. Il se mesure sur les artefacts de rejeu (`film.replay_artifact`) mais
	// s'arme a part : un titre peut avoir un artefact sans que la prevision soit mesuree pour lui.
	//
	// Halo Infinite : supported. Halo 5 : ABSENTE — aucun artefact, donc aucune mesure.
	//
	// Clé FINE, même doctrine que les `film.*` ci-dessus : elle gouverne le modèle et ses lectures,
	// rien d'autre de l'artefact. Ne pas l'élargir.
	CapFilmSpawnForecast CapabilityKey = "film.spawn_forecast"

	// CapFilmReplay3D — le titre sait fabriquer un REJEU 3D : la carte et les pièces du match se construisent
	// depuis l installation locale du jeu (réglage « Rejeu 3D », bureau seulement), et la scène 3D se sert.
	// Elle gouverne la préparation et le service des fichiers 3D, pas le rejeu 2D (`film.replay_artifact`).
	//
	// Halo Infinite : supported. Halo 5 : ABSENTE — format de film différent, aucune scène 3D.
	//
	// Clé FINE, même doctrine que les `film.*` ci-dessus : ne pas l élargir.
	CapFilmReplay3D CapabilityKey = "film.replay_3d"

	// CapMapForgeCallouts — le titre sait lire les ZONES NOMMÉES (callouts) d'une carte Forge
	// dans la variante de la carte (`.mvar` de l'asset UGC), et les range au catalogue GÉNÉRÉ
	// des zones (`reference/generated/map_callouts.json`, PathResolver.MapCalloutsOverlayPath).
	//
	// ELLE GOUVERNE LA PRODUCTION de ce catalogue, sur ses deux chemins : le rattrapage au
	// fetch de film (`sync/replayartifacts`) et la commande `levelup backfill-map-callouts`.
	// La LECTURE ne la consulte pas : un titre qui ne produit rien n'a simplement pas de
	// catalogue généré, et le service sert ce qui existe.
	//
	// Halo Infinite : supported. Halo 5 : ABSENTE — ses cartes n'ont pas de variante `.mvar`
	// dans ce format ; rien n'est produit, silence propre.
	//
	// ⚠ Clé FINE, distincte de `film.replay_artifact` : les zones ne viennent pas du film mais
	// de la carte, et elles servent aussi l'onglet Tactique. Ne pas l'élargir.
	CapMapForgeCallouts CapabilityKey = "map.forge_callouts"

	// CapHighlights : les temps forts d'un match (épisodes saillants repérés par le détecteur).
	// Halo Infinite : supported. Halo 5 : ABSENTE, aucun détecteur branché sur son format.
	//
	// Clé FINE : elle gouverne la production des temps forts, rien d'autre. Ne pas l'élargir.
	CapHighlights CapabilityKey = "highlights"
)

// CapabilityMap décrit l'état des capabilities produit d'un adapter à un instant T.
type CapabilityMap map[CapabilityKey]CapabilityStatus

// CapabilityStatus reflète la sémantique de HALO_INFINITE_CAPABILITY_MAP.md.
type CapabilityStatus string

const (
	CapSupported  CapabilityStatus = "supported"
	CapDegraded   CapabilityStatus = "degraded"
	CapNotExposed CapabilityStatus = "not_exposed"
)

// Has retourne vrai si la capability est supportée ou dégradée (mais utilisable).
func (cm CapabilityMap) Has(k CapabilityKey) bool {
	switch cm[k] {
	case CapSupported, CapDegraded:
		return true
	}
	return false
}

// TitleDataAdapter expose la lecture canonique services pour un titre donné.
//
// Toutes les méthodes Load* :
//   - retournent un schéma canonique stable (cf. internal/games/canonical/) ;
//   - retournent ErrCapabilityNotSupported si la capability requise est absente ;
//   - n'ont aucune dépendance à un endpoint provider natif, à du SQL externe
//     ou à un nom de colonne titre-spécifique.
type TitleDataAdapter interface {
	TitleSlug() string
	Capabilities() CapabilityMap

	LoadPlayerStats(ctx context.Context, xuid string, scope canonical.StatsScope) (*canonical.PlayerStats, error)
	LoadCareerSnapshot(ctx context.Context, xuid string, opts canonical.CareerOptions) (*canonical.CareerSnapshot, error)
	LoadEncounters(ctx context.Context, xuid string) ([]canonical.EncounterRow, error)
	// LoadLUSRHistory : historique des checkpoints de rating LUSR/CSR (Phase 2
	// HIGH-C). ErrCapabilityNotSupported si le titre ne porte pas de rating LUSR.
	LoadLUSRHistory(ctx context.Context, xuid string) ([]canonical.LUSRCheckpoint, error)
	// LoadTargetRecentMatches : profil de combat récent d'un joueur cible (Explorer,
	// Phase 2 HIGH-B). ErrCapabilityNotSupported si pas de substrat match local.
	LoadTargetRecentMatches(ctx context.Context, xuid string, limit int) ([]canonical.RecentMatchRow, error)
	// LoadParticipantStats : agrégat des stats d'un joueur sur un set de matchs
	// (Explorer sample, Phase 2 HIGH-B). nil si set vide ; ErrCapabilityNotSupported
	// si pas de substrat participant.
	LoadParticipantStats(ctx context.Context, xuid string, matchIDs []string) (*canonical.PlayerMatchSetStats, error)
	// LoadPlayerIntersection : matchs communs + kills croisés entre 2 joueurs
	// (Explorer, Phase 2 HIGH-B). Échec sur les matchs communs = fatal ; échec sur
	// les kills croisés = dégradation gracieuse (CrossKills vide). ErrCapabilityNotSupported
	// si le titre n'a pas de substrat match partagé.
	LoadPlayerIntersection(ctx context.Context, selfXUID, otherXUID string) (*canonical.PlayerIntersection, error)
	LoadTimeseries(ctx context.Context, xuid string, query canonical.TimeseriesQuery) (*canonical.MetricSeries, error)

	// Phase B+ : scoreboard étendu + événements + amis (CapScoreboardExtra).
	// Retournent ErrCapabilityNotSupported si la capability est absente.
	LoadMatchScoreboard(ctx context.Context, matchID string) ([]canonical.MatchParticipant, error)
	LoadHighlightEvents(ctx context.Context, matchID string) ([]canonical.HighlightEvent, error)
	LoadFriendsXUIDs(ctx context.Context, xuid string) ([]string, error)

	// LoadMatchEvents : timeline d'événements BRUTE et complète d'un match
	// (CapMatchEventsTimeline). Surface SÉPARÉE chargée on-demand.
	// ErrCapabilityNotSupported si le titre ne sert pas d'events.
	// Cf. PLAN_CANONICAL_MATCH_EVENTS.
	LoadMatchEvents(ctx context.Context, matchID string, opts canonical.MatchEventOptions) (*canonical.MatchEventTimeline, error)
}

// TitleSemanticAdapter expose les libellés et la présentation pour un titre.
//
// Ranks() retourne le catalog des rangs de carrière localisés. Peut retourner
// un catalog vide (Len() == 0) si la table career_rank_translations n'a pas
// encore été peuplée — les services consommateurs doivent alors dégrader
// proprement (ex: afficher uniquement le rank_id).
//
// Assets() / Outcomes() peuvent retourner nil si les TOML correspondants ne
// sont pas définis pour le titre. Les callers doivent dégrader gracieusement.
type TitleSemanticAdapter interface {
	TitleSlug() string
	SchemaVersion() int
	Fields() *mappings.FieldMappingSet
	Ranks() *mappings.RankCatalog
	Assets() *mappings.AssetMappingSet
	Outcomes() *mappings.OutcomeMappingSet
}

// TitleAssetURLAdapter expose la composition d'URLs d'assets statiques
// title-spécifiques.
//
// Phase 6 du plan de finition multi-titres : couche 3 (cf. SRP 4-couches du
// BACKLOG static FS migration). Convertit un identifiant métier (mapName,
// medalID, tier) en URL relative, en encapsulant les conventions de naming
// propres au titre (encodage espaces map names, format CSR rank, etc.).
//
// Délègue la composition path à `internal/assets/static/` (couche 2 pure).
// Les callers (home, home_repo, citation_snippets, frontend) reçoivent cet
// adapter via le Resolver et n'ont aucune connaissance du format path/encoding.
//
// Les méthodes retournent "" quand l'identifiant est invalide (UUID, vide,
// non reconnu) — les callers doivent dégrader gracieusement (cache-aside,
// fallback nil, etc.).
type TitleAssetURLAdapter interface {
	TitleSlug() string

	// MapImageURL retourne l'URL de l'image d'une map à partir de son nom métier.
	// Retourne "" si mapName est vide, est un UUID ou n'est pas reconnu.
	MapImageURL(mapName string) string

	// CSRRankImageURL retourne l'URL du badge d'un rang CSR (tier + sub-tier).
	// Cas spécial : pour Onyx, utiliser CSRRankImageURLOnyx (pas de sub-tier).
	CSRRankImageURL(tier string, subTier int) string

	// CSRRankImageURLOnyx retourne l'URL du badge Onyx (sans sub-tier).
	CSRRankImageURLOnyx() string

	// WeaponImageURL retourne l'URL de l'icône d'une arme à partir de son
	// identifiant natif (weapon_id du titre). Retourne "" si l'arme n'a pas
	// d'icône : le produit doit alors se replier sur le libellé, jamais sur
	// l'icône d'une autre arme.
	//
	// L'identifiant, et pas le nom : un nom d'arme est un LIBELLÉ, il diverge
	// entre les tables qui le portent (« Mk51 Sidekick » vs « Mk50 Sidekick »)
	// et une résolution keyée dessus casse en silence à la première correction
	// de traduction. Chaque titre décide de la sous-clé pertinente pour lui.
	WeaponImageURL(weaponID int64) string

	// WeaponImageIsTinted dit si l'icône de cette arme est un MASQUE — un dessin
	// porté par l'alpha, sans couleur propre — que le produit doit teinter, ou
	// une image finie à afficher telle quelle.
	//
	// Le produit ne peut pas le deviner : afficher un masque tel quel le rend
	// invisible sur fond clair, et teinter une image finie l'aplatit en
	// silhouette. Seul l'adapter du titre sait ce qu'il sert.
	WeaponImageIsTinted(weaponID int64) bool

	// KillSourceIcon retourne l'icône de la SOURCE DE DÉGÂT d'une mort, à partir de
	// l'identifiant d'effet que le décodeur de film du titre publie
	// (`match_kill_events.source_tag`). Second retour faux = ce titre n'a pas d'image
	// pour cette source : le kill feed affiche alors le libellé seul.
	//
	// Pourquoi une méthode distincte de WeaponImageURL : une mort ne porte PAS de
	// `weapon_id`. Elle porte un identifiant d'effet, dont la traduction en arme est une
	// table propre au titre (Halo Infinite : `film/killicon`, adossée à `damagetag`).
	// Faire passer l'un pour l'autre poserait l'icône d'un homonyme d'identifiant.
	//
	// Contrat NON NÉGOCIABLE de cette méthode : elle ne rend une image que si la source
	// est identifiée SANS AMBIGUÏTÉ. Une source qui désigne plusieurs armes possibles
	// rend faux. Une icône fausse sur un kill est indétectable à l'œil.
	KillSourceIcon(sourceTag uint32) (canonical.KillSourceIcon, bool)

	// SplatterIcon retourne le pictogramme d'une mort par ÉCRASEMENT (véhicule), dont la
	// source de dégât ne nomme aucune arme : c'est la catégorie de dégât qui l'établit, et
	// l'appelant ne l'appelle que sur ces morts-là. Second retour faux = ce titre n'a pas de
	// pictogramme dédié.
	SplatterIcon() (canonical.KillSourceIcon, bool)

	// MatchWebURL retourne l'URL de la page publique d'un match sur le portail
	// officiel du titre (ex: Waypoint pour Halo Infinite). "" si le titre n'a pas
	// de page de détail publique (dégradation : pas de lien externe).
	MatchWebURL(matchID string) string

	// PlayerMatchWebURL retourne l'URL de la page publique d'un match POUR un
	// joueur donné sur le portail officiel. "" si le titre n'a pas de page publique
	// ou si le gamertag est vide.
	PlayerMatchWebURL(gamertag, matchID string) string
}

// Resolver injecte les adapters d'un titre courant aux services produit.
//
// Il est construit au boot du serveur et exposé via la DI. Un service produit
// reçoit Resolver et appelle Data(slug), Semantic(slug), AssetURL(slug) ou
// Catalog(slug) selon son besoin.
//
// Il n'a aucune connaissance des slugs supportés en dur : c'est le constructeur
// (api/server.go) qui peuple le resolver via Register*().
type Resolver interface {
	Data(titleSlug string) (TitleDataAdapter, error)
	Semantic(titleSlug string) (TitleSemanticAdapter, error)
	AssetURL(titleSlug string) (TitleAssetURLAdapter, error)
	Catalog(titleSlug string) (TitleCatalogAdapter, error)
	DefaultSlug() string
}
