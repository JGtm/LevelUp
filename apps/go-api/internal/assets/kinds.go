package assets

// Kind identifie le type d'asset Halo.
// Chaque Kind correspond à une source de données et un schéma de persistance distincts.
type Kind string

const (
	// KindMedalImage est l'image d'une médaille (PNG).
	// Source : https://gamecms-hacs.svc.halowaypoint.com/hi/Progression/file/medals/{titleID}/{medalID}.png
	// Fallback spritesheet : /hi/Progression/file/medals/sprites/{titleID}.png
	KindMedalImage Kind = "medal-image"

	// KindMapImage est l'image d'une map (PNG).
	// Source locale prioritaire (static/maps/) puis GameCMS ou DiscoveryUGC.
	KindMapImage Kind = "map-image"

	// KindChallengeBadge est l'image d'insigne d'un défi (PNG).
	// Source : https://gamecms-hacs.svc.halowaypoint.com/hi/waypoint/file/images/{stem}.png
	KindChallengeBadge Kind = "challenge-badge"

	// KindBPTrackImage est l'image de couverture d'un track Battle Pass (PNG).
	// Source : GameCMS, chemin fourni dans la définition du track.
	KindBPTrackImage Kind = "bp-track-image"

	// KindBPBackground est l'image de fond d'un track Battle Pass (PNG).
	// Source : GameCMS, chemin fourni dans la définition du track.
	KindBPBackground Kind = "bp-background"

	// KindSpartanEmblem est l'image d'emblème du bloc identitaire Spartan.
	// Source : GameCMS / Waypoint selon le chemin stocké en BDD.
	KindSpartanEmblem Kind = "spartan-emblem"

	// KindSpartanBanner est la bannière/nameplate du bloc identitaire Spartan.
	// Source : GameCMS / Waypoint selon le chemin stocké en BDD.
	KindSpartanBanner Kind = "spartan-banner"

	// KindSpartanBackdrop est l'image de fond du bloc identitaire Spartan.
	// Source : GameCMS / Waypoint selon le chemin stocké en BDD.
	KindSpartanBackdrop Kind = "spartan-backdrop"

	// KindCareerRankImage est le visuel du rang carrière courant.
	// Source : GameCMS, chemin fourni par metadata.career_ranks.
	KindCareerRankImage Kind = "career-rank-image"

	// KindMedalMetadata est la liste JSON des métadonnées de médailles.
	// Source : https://gamecms-hacs.svc.halowaypoint.com/hi/Progression/file/Metadata/Metadata.json
	KindMedalMetadata Kind = "medal-meta"

	// KindChallengeDefinition est la définition JSON d'un défi.
	// Source : https://gamecms-hacs.svc.halowaypoint.com/hi/Progression/file/{challengePath}
	KindChallengeDefinition Kind = "challenge-def"

	// KindRewardTrackDefinition est la définition JSON d'un Reward Track (BP).
	// Source : https://gamecms-hacs.svc.halowaypoint.com/hi/Progression/file/{trackPath}
	KindRewardTrackDefinition Kind = "track-def"

	// KindBPItemDefinition est la définition JSON d'un item inventaire Battle Pass.
	// Source : https://gamecms-hacs.svc.halowaypoint.com/hi/Progression/file/{InventoryItemPath}
	// Persisté dans battlepass_item_definitions + battlepass_item_translations (metadata.duckdb).
	KindBPItemDefinition Kind = "bp-item-def"

	// KindAssetTranslation est la traduction JSON d'un asset (map, playlist, game variant…).
	// Source : DiscoveryUGC API.
	KindAssetTranslation Kind = "asset-translation"

	// KindAchievementImage est l'icône d'un achievement Xbox (PNG).
	// Source : URL image retournée par l'API Xbox Achievements v2.
	KindAchievementImage Kind = "achievement-image"

	// KindMapHero est la grande image de présentation d'une carte (JPEG, 1600 px au plus), cachée
	// par version de carte. Source : Discovery UGC (hero, à défaut screenshot), réduite et encodée par
	// le serveur ; jamais téléchargée à chaque affichage.
	KindMapHero Kind = "map-hero"

	// KindMapThumb est la vignette d'une carte pour les tableaux (JPEG, 320 px), une par carte toutes
	// versions confondues. Source : l'image locale curée (map_images_registry), à défaut la miniature
	// Discovery UGC.
	KindMapThumb Kind = "map-thumb"
)

// allKinds liste tous les kinds valides (pour validation).
var allKinds = map[Kind]struct{}{
	KindMedalImage:            {},
	KindMapImage:              {},
	KindChallengeBadge:        {},
	KindBPTrackImage:          {},
	KindBPBackground:          {},
	KindSpartanEmblem:         {},
	KindSpartanBanner:         {},
	KindSpartanBackdrop:       {},
	KindCareerRankImage:       {},
	KindMedalMetadata:         {},
	KindChallengeDefinition:   {},
	KindRewardTrackDefinition: {},
	KindBPItemDefinition:      {},
	KindAssetTranslation:      {},
	KindAchievementImage:      {},
	KindMapHero:               {},
	KindMapThumb:              {},
}

// Valid retourne true si k est un Kind connu.
func (k Kind) Valid() bool {
	_, ok := allKinds[k]
	return ok
}

// IsBinary retourne true si ce Kind correspond à des bytes binaires (image).
func (k Kind) IsBinary() bool {
	switch k {
	case KindMedalImage,
		KindMapImage,
		KindChallengeBadge,
		KindBPTrackImage,
		KindBPBackground,
		KindSpartanEmblem,
		KindSpartanBanner,
		KindSpartanBackdrop,
		KindCareerRankImage,
		KindAchievementImage,
		KindMapHero,
		KindMapThumb:
		return true
	}
	return false
}
