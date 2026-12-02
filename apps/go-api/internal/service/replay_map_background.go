package service

// replay_map_background.go — LE FOND DE CARTE DU REJEU 2D.
//
// CE QUE CE FICHIER RÉSOUT. L'artefact de rejeu porte des trajectoires en mètres monde ; les
// 21 fonds de carte figés portent, chacun, le calage qui pose leur image dans CE MÊME repère
// (`replay.MapBackground`). Il ne manquait que le maillon du milieu : quelle carte a été
// jouée. Le film ne la nomme pas, donc le document non plus — la base la nomme.
//
// LA CHAÎNE, ET ELLE N'EST DÉCLARÉE QU'UNE FOIS :
//
//	match -> map_id + nom(s) de carte (registre partagé)   ReplayMapNameRepo
//	map_id -> image + calage (map_backgrounds/{map_id})    la clé des cartes FORGE
//	nom de carte -> clé de fond publiée                    replay.MapBackgroundIndex
//
// POURQUOI DEUX CLÉS. Une carte Forge communautaire vit sur un CANEVAS (8 installés)
// partagé par des dizaines de cartes : le module ne peut pas keyer son fond, seul son
// map_id (asset UGC, présent sur chaque match) la désigne. Une carte native, elle, reste
// keyée par son dossier installé. L'essai map_id se fait D'ABORD : un fond sous cette clé
// n'existe que pour la carte exacte du match.
//
// POURQUOI UN INDEX DE NOMS ET PLUS LE CATALOGUE DE BORNES. L'essai map_id échoue dès que la
// carte a été REPUBLIÉE sous un nouvel asset depuis la cuisson de son fond — mesuré le
// 2026-08-27 : Salvation, Dynasty, Shogun, Houseki, Starboard et Shiro, jouées sous un map_id
// mort, s'affichaient sans fond alors que leur image existe. Le repli historique passait par
// `map_quant_bounds.json`, qui envoie un nom de carte Forge vers son CANEVAS — un module qui
// n'a jamais de fond publié, donc un cul-de-sac par construction. L'index de fonds
// (`replay.MapBackgroundIndex`) lit à la place les identités que la cuisson a DÉJÀ écrites dans
// chaque sidecar. Mesuré sur les 123 map_id du registre : l'index résout tout ce que le
// catalogue de bornes résolvait (zéro divergence, zéro carte résolue par lui seul) et 9 map_id
// de plus. Le repli par bornes est donc retiré : deux chemins pour le même lien, dont un mort,
// sont deux vérités qui divergeront.
//
// OFFLINE PUR : ces étapes lisent des fichiers versionnés et une table. Rien n'ouvre le
// jeu, rien ne va sur le réseau.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"levelup/go-api/internal/domain/replaydoc"
	"levelup/go-api/internal/domain/title"
	"levelup/go-api/internal/mapfondsidecar"
	"levelup/go-api/internal/port"
	"levelup/go-api/internal/service/replayview"

	"github.com/JGtm/halo-infinite-film-decoder/replay"
)

// mimeImagePNG / mimeImageWebP : les deux seuls types MIME qu'un fond de carte peut
// prendre (plan fonds WebP, D1-D6). Constantes plutôt que littéraux : le même type revient
// côté production ET côté tests (mimeImagePNG y prouve le format historique).
const (
	mimeImagePNG  = "image/png"
	mimeImageWebP = "image/webp"
)

// mimeParExtensionDeFond associe l'extension du fichier image de fond (telle que portée par
// le sidecar, champ Image) à son type MIME. LISTE BLANCHE (plan fonds WebP, étape 2) : toute
// autre extension est refusée par readBackgroundImage, jamais devinée ni servie telle quelle.
var mimeParExtensionDeFond = map[string]string{
	".png":  mimeImagePNG,
	".webp": mimeImageWebP,
}

// MapBackground retourne le calage du fond de carte du match, dans sa forme SERVIE : le
// sidecar est lu tel qu'il est ecrit sur disque (`games/halo_infinite/film/replay`) puis projete sur le
// contrat public (`domain/replaydoc`), comme le document lui-meme.
func (s *replayService) MapBackground(ctx context.Context, matchID string) (*replaydoc.MapBackground, error) {
	key, err := s.resolveBackgroundKey(ctx, matchID)
	if err != nil {
		return nil, err
	}
	served, err := s.servedMapBackground(ctx, key)
	if err != nil {
		return nil, err
	}
	// L'image « Vue 3D » ne s'annonce que par match : la route de l'image qui la sert l'est aussi.
	served.Vue3DImage = s.vue3dImageName(ctx, key, calageDeFond{MetersPerPixel: served.Calibration.MetersPerPixel,
		OriginX: served.Calibration.OriginX, OriginY: served.Calibration.OriginY,
		WidthPx: served.Calibration.WidthPx, HeightPx: served.Calibration.HeightPx})
	return served, nil
}

// MapBackgroundImage retourne les octets du fond de carte du match, et le type MIME sous
// lequel les servir (PNG ou WebP — le format est une propriété de la donnée, pas du code,
// D3 du plan fonds WebP).
//
// L'image n'est servie QUE si son sidecar est lisible : une image sans calage ne se superpose
// à rien, et la publier laisserait croire à un fond posé au bon endroit.
func (s *replayService) MapBackgroundImage(ctx context.Context, matchID string) ([]byte, string, error) {
	key, err := s.resolveBackgroundKey(ctx, matchID)
	if err != nil {
		return nil, "", err
	}
	return s.readBackgroundImage(ctx, key)
}

// MapBackgroundForMap retourne le calage du fond d'une CARTE, désignée par son map_id.
//
// MÊME FOND, AUTRE CLÉ D'ENTRÉE. La grille de l'onglet Tactique liste des cartes, pas des
// matchs : elle n'a aucun match_id sous la main. Tout ce qui suit la résolution des
// identités est partagé avec le chemin par match — la cascade de clés comme la lecture du
// sidecar — pour qu'il n'existe jamais deux réponses à « où est le fond de cette carte ».
func (s *replayService) MapBackgroundForMap(ctx context.Context, mapID string) (*replaydoc.MapBackground, error) {
	key, err := s.resolveBackgroundKeyForMap(ctx, mapID)
	if err != nil {
		return nil, err
	}
	return s.servedMapBackground(ctx, key)
}

// MapBackgroundImageForMap retourne les octets du fond d'une CARTE, et son type MIME.
//
// Comme sa jumelle par match, l'image n'est servie QUE si son sidecar de calage est
// lisible : une image sans calage ne se superpose à rien.
func (s *replayService) MapBackgroundImageForMap(ctx context.Context, mapID string) ([]byte, string, error) {
	key, err := s.resolveBackgroundKeyForMap(ctx, mapID)
	if err != nil {
		return nil, "", err
	}
	return s.readBackgroundImage(ctx, key)
}

// readBackgroundImage lit l'image d'une clé de fond, après avoir exigé son calage, et rend
// son type MIME déduit de son extension.
//
// LE NOM DE FICHIER VIENT DU SIDECAR (champ Image, D3 du plan fonds WebP) et non plus d'une
// extension supposée : le format devient une propriété de la donnée. C'est un contenu de
// FICHIER, donc modifiable — même garde de sûreté que sur la clé (cleDeFondSure) : nom de
// fichier simple (aucun `/`, `\`, pas de remontée par filepath.Base) ET extension en liste
// blanche (mimeParExtensionDeFond). Tout autre cas est une donnée corrompue, jamais une
// panique ni une erreur avalée en silence.
func (s *replayService) readBackgroundImage(ctx context.Context, key string) ([]byte, string, error) {
	path, mime, err := s.backgroundImageFile(ctx, key)
	if err != nil {
		return nil, "", err
	}
	return lisFichierImage(path, mime, key)
}

// lisFichierImage lit l'image d'une clé de fond : une absence de fichier est l'absence du fond.
func lisFichierImage(path, mime, key string) ([]byte, string, error) {
	blob, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, "", port.ErrMapBackgroundNotAvailable
	}
	if err != nil {
		return nil, "", fmt.Errorf("lecture image de fond %s: %w", key, err)
	}
	return blob, mime, nil
}

// backgroundImageFile rend le chemin de l'image d'une clé de fond et son type MIME, après avoir
// exigé son calage (cf. readBackgroundImage).
func (s *replayService) backgroundImageFile(ctx context.Context, key string) (string, string, error) {
	bg, err := s.loadMapBackground(ctx, key)
	if err != nil {
		return "", "", err
	}
	return s.imageFileOf(ctx, key, bg)
}

// imageFileOf valide le nom de fichier image porté par un sidecar déjà lu et rend son chemin et son
// type MIME. Seul point qui passe d'un sidecar à un fichier image : l'image SERVIE et le masque de
// la zone jouable (replay_vehicle_scenery.go, qui garde le calage du même sidecar) le partagent.
func (s *replayService) imageFileOf(ctx context.Context, key string, bg *replay.MapBackground) (string, string, error) {
	return s.imageFileNamed(ctx, key, bg.Image)
}

// imageFileNamed valide un nom de fichier image lu dans un sidecar (l'image du fond ou son image
// plan) et rend son chemin et son type MIME : un nom simple, d'extension en liste blanche.
func (s *replayService) imageFileNamed(ctx context.Context, key, image string) (string, string, error) {
	nom := filepath.Base(image)
	mime, connue := mimeParExtensionDeFond[strings.ToLower(filepath.Ext(nom))]
	if nom != image || !connue {
		slog.ErrorContext(ctx, "fond de carte : nom de fichier image refusé",
			"image", image, "cle", key, "titleSlug", s.titleSlug)
		return "", "", port.ErrMapBackgroundNotAvailable
	}
	return title.NewPathResolver(s.repoRoot).MapBackgroundImageFilePath(s.titleSlug, nom), mime, nil
}

// resolveBackgroundKey traduit le match en clé de fond.
func (s *replayService) resolveBackgroundKey(ctx context.Context, matchID string) (string, error) {
	if s.maps == nil {
		return "", port.ErrMapBackgroundNotAvailable
	}
	keys, err := s.maps.MapKeysForMatch(ctx, matchID)
	return s.resolveBackgroundKeyDepuis(ctx, keys, err, "match_id", matchID)
}

// resolveBackgroundKeyForMap traduit une CARTE (map_id) en clé de fond.
func (s *replayService) resolveBackgroundKeyForMap(ctx context.Context, mapID string) (string, error) {
	if s.maps == nil {
		return "", port.ErrMapBackgroundNotAvailable
	}
	keys, err := s.maps.MapKeysForMap(ctx, mapID)
	return s.resolveBackgroundKeyDepuis(ctx, keys, err, "map_id", mapID)
}

// resolveBackgroundKeyDepuis choisit la clé de fond à partir des identités de carte : le
// map_id quand un fond existe sous cette clé (cartes Forge encore publiées sous leur asset
// du jour), sinon la clé que l'index des fonds attache à l'une des identités candidates
// (cartes natives, et cartes republiées depuis la cuisson de leur fond).
//
// LA CASCADE N'EXISTE QU'ICI. Les deux entrées (par match, par carte) ne diffèrent que par
// la LIGNE qui les alimente ; en recopier une donnerait deux fonds possibles pour la même
// carte selon la page qui la demande.
func (s *replayService) resolveBackgroundKeyDepuis(
	ctx context.Context, keys port.MatchMapKeys, err error, refCle, ref string,
) (string, error) {
	if err != nil || (keys.MapID == "" && len(keys.Names) == 0) {
		// Journalisé, jamais avalé : une carte qu'on ne sait pas nommer est une donnée
		// manquante, et c'est elle qu'on ira chercher si un fond manque à l'écran.
		slog.DebugContext(ctx, "rejeu 2D : carte non résolue — pas de fond",
			"err", err, refCle, ref, "titleSlug", s.titleSlug)
		return "", port.ErrMapBackgroundNotAvailable
	}
	// DEFENSE EN PROFONDEUR (revue R1, G1). Le handler valide deja le map_id, mais cette
	// fonction est le DERNIER point avant `PathResolver` et `os.Stat` : une cle porteuse
	// d'un separateur ou d'un `..` sortirait du repertoire des fonds une fois concatenee.
	// Le service ne fait confiance a aucun appelant — un futur chemin (CLI, tache de fond)
	// pourrait ne pas passer par le handler. Une cle VIDE reste legitime : une carte native
	// n'a pas d'asset UGC, elle n'est designee que par ses noms.
	if keys.MapID != "" && !cleDeFondSure(keys.MapID) {
		slog.WarnContext(ctx, "fond de carte : cle refusee (chemin)",
			"cle", keys.MapID, refCle, ref, "titleSlug", s.titleSlug)
		return "", port.ErrMapBackgroundNotAvailable
	}
	// 1. La cle map_id — celle des cartes Forge. La PRESENCE du sidecar decide : un fond
	// sous cette cle designe la carte exacte, jamais son canevas.
	if keys.MapID != "" {
		p := title.NewPathResolver(s.repoRoot).MapBackgroundMetaPath(s.titleSlug, keys.MapID)
		if _, statErr := os.Stat(p); statErr == nil {
			return keys.MapID, nil
		}
	}
	// 2. Le repli par NOM — l'index des identités que la cuisson a écrites dans les sidecars.
	// Il rattrape les cartes republiées sous un nouvel asset (le map_id de l'étape 1 est mort)
	// et les cartes natives, dont le fond est keyé par module installé.
	dir := title.NewPathResolver(s.repoRoot).MapBackgroundDir(s.titleSlug)
	idx, err := replay.MapBackgroundIndexFor(ctx, dir)
	if err != nil {
		slog.WarnContext(ctx, "rejeu 2D : index des fonds indisponible — pas de fond",
			"err", err, "path", dir, "titleSlug", s.titleSlug)
		return "", port.ErrMapBackgroundNotAvailable
	}
	for _, name := range keys.Names {
		cle, ok := idx.Lookup(name)
		if !ok {
			continue
		}
		// Meme garde sur la cle rendue par l'index : elle vient du contenu des sidecars,
		// donc d'un fichier, mais un fichier se remplace. Une seule regle pour les deux
		// branches — c'est la CLE qui doit etre sure, quelle que soit sa provenance.
		if !cleDeFondSure(cle) {
			slog.WarnContext(ctx, "fond de carte : cle d'index refusee (chemin)",
				"cle", cle, "nom", name, "titleSlug", s.titleSlug)
			continue
		}
		return cle, nil
	}
	slog.DebugContext(ctx, "rejeu 2D : aucun fond pour les identités de carte candidates",
		refCle, ref, "map_id", keys.MapID, "candidats", keys.Names, "titleSlug", s.titleSlug)
	return "", port.ErrMapBackgroundNotAvailable
}

// cleDeFondSure dit si une cle de fond peut etre concatenee a un repertoire sans en sortir.
//
// UN SEUL NIVEAU, AUCUN SEPARATEUR, AUCUN `..`. La cle devient un NOM DE FICHIER
// (`<cle>.json`, `<cle>.png`) : tout ce qui pourrait la faire remonter ou descendre dans
// l'arborescence est refuse — `/`, `\`, `..`, et une cle vide. Le test de traversee
// (`replay_map_background_traversee_test.go`) verifie que toute cle acceptee produit un
// chemin qui reste sous `MapBackgroundDir`.
func cleDeFondSure(cle string) bool {
	if cle == "" || cle == "." || cle == ".." {
		return false
	}
	if strings.ContainsAny(cle, `/\`) {
		return false
	}
	return !strings.Contains(cle, "..")
}

// servedMapBackground rend le calage d'une clé de fond dans sa forme SERVIE : le sidecar complet
// (calage du décodeur et plan des murs, `internal/mapfondsidecar`) projeté une fois sur le contrat
// public. Un plan illisible est journalisé et laissé de côté : le calage et l'image restent servis.
func (s *replayService) servedMapBackground(ctx context.Context, key string) (*replaydoc.MapBackground, error) {
	path := title.NewPathResolver(s.repoRoot).MapBackgroundMetaPath(s.titleSlug, key)
	full, err := mapfondsidecar.Load(path)
	if err == nil {
		return replayview.MapBackgroundOf(full), nil
	}
	// Le sidecar complet ne se lit pas : le calage seul dit si c'est lui (fond absent ou
	// illisible, journalisé et refusé par loadMapBackground) ou le plan.
	bg, errCalage := s.loadMapBackground(ctx, key)
	if errCalage != nil {
		return nil, errCalage
	}
	slog.WarnContext(ctx, "rejeu 2D : plan des murs illisible — fond servi sans plan",
		"err", err, "cle", key, "path", path, "titleSlug", s.titleSlug)
	return replayview.MapBackgroundOf(&mapfondsidecar.MapBackground{MapBackground: *bg}), nil
}

// loadMapBackground lit le sidecar de calage d'une clé de fond (module installé ou map_id).
func (s *replayService) loadMapBackground(ctx context.Context, key string) (*replay.MapBackground, error) {
	path := title.NewPathResolver(s.repoRoot).MapBackgroundMetaPath(s.titleSlug, key)
	bg, err := replay.LoadMapBackground(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// Cas NORMAL : toutes les cartes n'ont pas un fond cuit. Le client dégrade sur
			// le sol structurel — ce n'est pas une panne, ce n'est pas un warn.
			slog.DebugContext(ctx, "rejeu 2D : pas de fond figé pour cette clé",
				"cle", key, "titleSlug", s.titleSlug)
		} else {
			slog.WarnContext(ctx, "rejeu 2D : fond de carte illisible",
				"err", err, "cle", key, "path", path, "titleSlug", s.titleSlug)
		}
		return nil, port.ErrMapBackgroundNotAvailable
	}
	return bg, nil
}
