// Package service — replay_service.go : sert l'artefact de rejeu 2D pré-construit d'un
// match (data/cache/replays/{title}/{matchId}.json.gz). Aucune logique de décodage ici —
// l'assemblage lourd est fait hors ligne par cmd/replay-build ; ce service lit l'artefact.
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/games"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/replayartifact"
	"levelup/go-api/internal/replaybuild"
	"levelup/go-api/internal/service/replayview"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// replayService lit l'artefact de rejeu d'un titre donné via le PathResolver.
//
// DEUX RACINES (lot B-C7 du backlog 2026-09-26). repoRoot porte les DONNÉES VERSIONNÉES :
// fonds de carte, catalogues de référence, mappings, libellés, zones, règles de tiers.
// artifactsDir porte les ARTEFACTS : les rejeux construits. Hors démo, c'est le dossier
// d'artefacts du dépôt ; en démo, celui des rejeux FIGÉS de la démo
// (title.DemoLayout.ReplayArtifactsDir), seul servi.
//
// demoIndexPath (démo seulement) : l'index des rejeux figés, dont la correspondance des
// identités MASQUE les joueurs réels dans le document servi (décision D-1 : l'artefact n'est
// jamais modifié). Vide hors démo.
type replayService struct {
	titleSlug     string
	repoRoot      string
	artifactsDir  string
	demoIndexPath string
	// maps nomme la carte d'un match (fond de carte). Nil = pas de fond servi, jamais
	// d'erreur : le rejeu reste lisible sur son sol structurel.
	maps port.ReplayMapNameRepo
	// labels : le catalogue de libellés du rejeu du titre (noms et clés des armes, familles de châssis
	// qualifiées). Nil, ou un titre sans rejeu : le document se sert sans ces libellés, jamais avec ceux
	// d'un autre titre.
	labels port.ReplayLabelSource
	// killIcons traduit la source de dégât d'une destruction de véhicule en weapon_key
	// (replay_destruction_causes.go). Nil = le titre n'en fournit pas : aucune clé posée.
	killIcons port.KillSourceIconResolver
	// caps : les capabilities du titre (replay_spawn_forecast.go). Nil = aucune : la prevision de
	// reapparition se refuse en ErrCapabilityNotSupported.
	caps games.CapabilityMap
	// medalNames et medalDefs : le référentiel des médailles du titre (replay_medal_labels.go). L'un des deux
	// nul = aucune table de médailles.
	medalNames port.MedalNameLookup
	medalDefs  port.MedalDefinitionsRepository
	// vue3d : le service range et sert l'image « Vue 3D » locale des cartes (replay_map_background_vue3d.go) ; faux hors du bureau.
	// L'image publiée avec le fond se sert sans cette option.
	vue3d bool
}

// NewReplayService construit le service de rejeu pour un titre (résolu depuis le joueur).
//
// `maps` est la SEULE dépendance base du service — elle nomme la carte du match, ce que
// l'artefact ne sait pas faire. Nil est un cas servi : pas de fond de carte, le rejeu garde
// son sol structurel. `labels` est la source des catalogues de libellés du titre ; nil est un cas
// servi aussi (armes et châssis sans libellé du titre). Des paramètres plutôt que des `With*` : un
// service à deux formes de construction finit toujours par n'en avoir qu'une de testée.
//
// Données versionnées ET artefacts du même dépôt (cas hors démo, CLI, tests).
//
// `opts` : les capacités facultatives du titre ([ReplayOption]) ; sans option, le service sert le
// document sans ce que le titre résout à la requête par elles.
func NewReplayService(titleSlug, repoRoot string, maps port.ReplayMapNameRepo, labels port.ReplayLabelSource,
	opts ...ReplayOption) port.ReplayService {
	return applyReplayOptions(&replayService{titleSlug: titleSlug, repoRoot: repoRoot,
		artifactsDir: title.NewPathResolver(repoRoot).ReplayArtifactsDir(titleSlug), maps: maps, labels: labels}, opts)
}

// NewDemoReplayService construit le service de la DÉMO : données versionnées du dépôt,
// artefacts et index des rejeux figés de la disposition démo, identités masquées.
func NewDemoReplayService(titleSlug, repoRoot string, layout title.DemoLayout, maps port.ReplayMapNameRepo,
	labels port.ReplayLabelSource, opts ...ReplayOption) port.ReplayService {
	return applyReplayOptions(&replayService{titleSlug: titleSlug, repoRoot: repoRoot,
		artifactsDir: layout.ReplayArtifactsDir(titleSlug), demoIndexPath: layout.ReplayIndexPath(titleSlug), maps: maps,
		labels: labels}, opts)
}

// modeNonGere dit si le registre classe ce match dans un mode que le rejeu ne gere pas
// (Firefight) : son artefact, s'il traine dans le cache, n'est ni annonce ni servi.
//
// FAIL-OPEN ET JOURNALISE : sans capacite (`maps` nil ou sans [port.ReplayModeGate]) ou sur
// registre illisible, on ne retire rien — une panne de lecture ne doit pas effacer les rejeux
// des modes geres.
func (s *replayService) modeNonGere(ctx context.Context, matchID string) bool {
	gate, ok := s.maps.(port.ReplayModeGate)
	if !ok {
		return false
	}
	nonGere, err := gate.ModeNonGere(ctx, matchID)
	if err != nil {
		slog.WarnContext(ctx, "rejeu 2D : mode du match illisible — non filtre",
			"err", err, "match_id", matchID, "titleSlug", s.titleSlug)
		return false
	}
	return nonGere
}

// artifactPath rend le chemin de l'artefact d'un match dans le dossier servi.
func (s *replayService) artifactPath(matchID string) string {
	return filepath.Join(s.artifactsDir, title.ReplayArtifactFileName(matchID))
}

// IsAvailable dit si l'artefact existe, par un os.Stat — JAMAIS par une lecture : la
// Match View interroge cette présence à chaque affichage de match, et charger 2 Mo de
// trajectoires pour répondre « oui » serait payer le rejeu sans le montrer.
//
// Tout échec vaut « pas de rejeu » (répertoire absent, droits, chemin non résolu) :
// l'absence de lien est la dégradation sûre, une erreur 500 sur la page match ne l'est pas.
func (s *replayService) IsAvailable(ctx context.Context, matchID string) bool {
	f, err := replayartifact.Locate(s.artifactPath(matchID))
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			// Un artefact présent mais illisible n'est pas un cas normal : il ne doit pas
			// se confondre en silence avec « ce match n'a pas de rejeu ».
			slog.WarnContext(ctx, "rejeu 2D : artefact non consultable",
				"err", err, "match_id", matchID, "titleSlug", s.titleSlug)
		}
		return false
	}
	return !f.Info.IsDir() && !s.modeNonGere(ctx, matchID)
}

// AvailableSet liste les matchs du titre qui ont un artefact, par UN SEUL listing du
// dossier d'artefacts — jamais un os.Stat par match. C'est la forme qu'interrogent les
// TABLEAUX de matchs (Explorer, escouade) : ils affichent des centaines de lignes, et un
// appel disque par ligne coûterait la page entière pour une icône.
//
// Le dossier absent est nominal (titre sans rejeu construit) : ensemble vide, pas
// d'erreur. Une lecture qui échoue pour une autre raison est journalisée ET remontée —
// l'appelant dégrade sur l'ensemble vide (aucune icône), jamais sur un 500.
func (s *replayService) AvailableSet(ctx context.Context) (port.ReplayAvailability, error) {
	dir := s.artifactsDir
	entries, err := replayartifact.List(dir)
	if errors.Is(err, os.ErrNotExist) {
		return port.ReplayAvailability{}, nil
	}
	if err != nil {
		slog.ErrorContext(ctx, "rejeu 2D : dossier d'artefacts illisible",
			"err", err, "dir", dir, "titleSlug", s.titleSlug)
		return port.ReplayAvailability{}, fmt.Errorf("listing artefacts rejeu %s: %w", s.titleSlug, err)
	}
	set := make(port.ReplayAvailability, len(entries))
	for _, e := range entries {
		set[e.Short] = struct{}{} // on ne compte QUE des artefacts (replayartifact.List)
	}
	s.retirerModesNonGeres(ctx, set)
	return set, nil
}

// retirerModesNonGeres retire de l'ensemble les matchs d'un mode non gere (cf. modeNonGere :
// meme fail-open journalise). Une seule lecture du registre, et seulement s'il y a des
// artefacts a filtrer.
func (s *replayService) retirerModesNonGeres(ctx context.Context, set port.ReplayAvailability) {
	if len(set) == 0 {
		return
	}
	gate, ok := s.maps.(port.ReplayModeGate)
	if !ok {
		return
	}
	nonGeres, err := gate.ModesNonGeresShortIDs(ctx)
	if err != nil {
		slog.WarnContext(ctx, "rejeu 2D : modes non geres illisibles — liste non filtree",
			"err", err, "titleSlug", s.titleSlug)
		return
	}
	for short := range nonGeres {
		delete(set, short)
	}
}

// GetReplay lit et désérialise l'artefact du match. Retourne port.ErrReplayNotAvailable
// si aucun artefact n'existe (404 côté handler), une erreur enveloppée sinon.
//
// TROIS RÉSOLUTIONS SE POSENT ICI, à la requête, et pour la même raison : elles viennent
// d'un catalogue du TITRE, que l'artefact (décodé des seuls chunks du film) ne connaît pas.
//   - le calque d'objectifs statiques (MapObjectives), qui dépend de la carte et du mode ;
//   - les EMPLACEMENTS DE SOCLE de la carte (MapWeaponPads), croisés avec les socles du
//     match : le fichier de carte les pose, seul le film dit lesquels sont allumés (cf.
//     replay_map_weapon_pads.go) ;
//   - ce que le TITRE sait de chaque arme (WeaponLabel.Key et .Tint) : la clé qui ouvre la
//     banque de sons du client, et la nature de la décharge qui teinte son éclair de
//     bouche (cf. replay_weapon_labels.go) ;
//   - le SPRITE de chaque famille de châssis de véhicule (VehicleLabels) : l'artefact publie
//     la famille, le service compose son URL sous /static (cf. replay_vehicle_labels.go) ;
//   - le REGISTRE DES ARMES DE VÉHICULE (VehicleWeapons) employées par les tirs : forme, teinte,
//     son et montage de chacune (cf. replay_vehicle_weapons.go, schéma 69).
//   - le DÉCOR DE CARTE (VehicleScenery) : les vies posées par la carte hors de sa zone jouable
//     (cf. replay_vehicle_scenery.go, lot M7).
//   - le LIBELLÉ, la description, l'image et la rareté de chaque MÉDAILLE du document (MedalLabels), posés sur le
//     document servi (cf. replay_medal_labels.go).
//
// L'absence de l'une ou de l'autre n'est jamais une erreur — le rejeu se sert entier sans.
//
// LE TYPE DE RETOUR EST LE DOCUMENT SERVI, pas le document stocké : l'artefact est lu dans sa
// forme de FICHIER (`games/halo_infinite/film/replay`), enrichi des trois résolutions ci-dessus, puis PROJETÉ
// sur la forme de FIL (`domain/replaydoc`) — c'est la seule frontière où les deux se croisent
// (cf. internal/service/replayview).
func (s *replayService) GetReplay(ctx context.Context, matchID string) (port.ServedReplay, error) {
	// UN MODE NON GERE N'A PAS DE REJEU, MEME SI UN ARTEFACT TRAINE dans le cache : meme reponse
	// que l'absence d'artefact (404 replay_not_available), jamais un 500.
	if s.modeNonGere(ctx, matchID) {
		return port.ServedReplay{}, port.ErrReplayNotAvailable
	}
	raw, err := replayartifact.ReadBytes(s.artifactPath(matchID))
	if errors.Is(err, os.ErrNotExist) {
		return port.ServedReplay{}, port.ErrReplayNotAvailable
	}
	if err != nil {
		return port.ServedReplay{}, fmt.Errorf("lecture artefact rejeu %s: %w", matchID, err)
	}
	var doc replay.ReplayDocument
	if err := json.Unmarshal(raw, &doc); err != nil {
		return port.ServedReplay{}, fmt.Errorf("désérialisation artefact rejeu %s: %w", matchID, err)
	}
	s.resolveStored(ctx, matchID, &doc)
	served := replayview.FromArtifact(doc)
	// LE LIBELLÉ ET LE VISUEL DES MÉDAILLES, même règle et même raison : le référentiel du titre est lu à la
	// requête, et le champ n'existe que dans le document SERVI (cf. replay_medal_labels.go).
	s.resolveMedalLabels(ctx, &served)
	// LES BRIS ET LES RECHARGES DE BOUCLIER, calculés sur le document STOCKÉ (les pistes) avec la définition
	// unique de `analysis/shieldcycle`, servis par xuid (cf. replay_shield_cycles.go).
	served.ShieldCycles = shieldCyclesOf(&doc)
	// LES IMAGES OU LE FILM LIT UNE MORT (`vitals[].dead`), par joueur : le canal entier n'est pas servi (cf. replay_dead_reads.go).
	served.DeadReads = deadReadsOf(&doc)
	// LA FRAÎCHEUR DE CADENCE se décide ici, sur le pas du document lu, et voyage avec lui : le masque de
	// démo ne touche pas au pas.
	stale := !replaybuild.CadenceUpToDate(served.FrameIntervalMS)
	if s.demoIndexPath != "" {
		// DÉMO : les joueurs réels sont masqués dans le document SERVI (cf. replay_demo_mask.go).
		masked, err := maskDemoReplay(ctx, s.demoIndexPath, served)
		if err != nil {
			return port.ServedReplay{}, err
		}
		return port.ServedReplay{ReplayDocument: masked, CadenceStale: stale}, nil
	}
	return port.ServedReplay{ReplayDocument: served, CadenceStale: stale}, nil
}

// resolveStored pose sur le document STOCKÉ ce que le titre résout à la requête (calques de carte, réglages de
// niveau d'arme, libellés, registres des véhicules), dans l'ordre où chaque étape lit ce que les précédentes posent.
// Le document 2D de la page et le document complet de la scène 3D passent tous deux par elle : la scène lit les
// mêmes clés d'arme (réticule, éclair de bouche, son) que la page.
func (s *replayService) resolveStored(ctx context.Context, matchID string, doc *replay.ReplayDocument) {
	// LES CLÉS DE CARTE, UNE SEULE FOIS : deux calques statiques les partagent, et la base
	// ne doit pas être interrogée deux fois pour la même réponse.
	keys := s.matchMapKeys(ctx, matchID)
	doc.MapObjectives = s.mapObjectivesForKeys(ctx, matchID, keys)
	doc.MapWeaponPads = s.mapWeaponPadsForKeys(ctx, matchID, keys, doc.WeaponPads)
	// LES REGLAGES DE NIVEAU D ARME, meme regime et meme raison : ils dependent du MODE, que
	// l artefact ne nomme pas (cf. replay_weapon_tiers.go).
	doc.WeaponTiers = s.weaponTiersForKeys(ctx, matchID, keys)
	// La CLÉ CANONIQUE et la TEINTE de chaque arme, même règle et même raison : elles se
	// résolvent d'un catalogue du titre, donc ici et pas dans l'artefact (cf.
	// replay_weapon_labels.go).
	s.resolveWeaponLabels(ctx, doc)
	// LE NOM DE CHAQUE CAPACITÉ, relu dans le manifeste courant pour qu'un nom corrigé se voie
	// aussi sur les rejeux déjà générés (cf. replay_ability_labels.go).
	s.resolveAbilityLabels(ctx, doc)
	// LE SPRITE DE CHAQUE FAMILLE DE CHASSIS, même règle et même raison : une URL d'asset
	// statique dépend du titre, et ne se fige donc pas dans l'artefact (cf.
	// replay_vehicle_labels.go).
	s.resolveVehicleLabels(ctx, doc)
	// LA CLÉ D'ARME DE LA CAUSE DE CHAQUE DESTRUCTION DE VÉHICULE, même règle et même raison
	// (cf. replay_destruction_causes.go).
	s.resolveDestructionCauses(ctx, doc)
	// LE REGISTRE DES ARMES DE VÉHICULE, même règle et même raison : une résolution du titre qui
	// s'améliore (cf. replay_vehicle_weapons.go).
	s.resolveVehicleWeapons(ctx, doc)
	// LE DECOR DE CARTE, meme regle et meme raison : la zone jouable est une reference de CARTE,
	// que l artefact ne connait pas (cf. replay_vehicle_scenery.go, lot M7).
	s.resolveVehicleScenery(ctx, doc, matchID, keys)
	// LE GARDE-RAIL DES NIVEAUX D'ARMES : il a besoin des clés canoniques que les deux
	// résolutions ci-dessus viennent de poser, donc il passe en dernier (cf.
	// replay_weapon_tier_check.go). Silencieux quand tout va bien.
	s.checkWeaponTierJoin(ctx, matchID, doc)
}
