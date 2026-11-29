package games

// CapMapDerivedImages — le titre publie les images de ses cartes dans Discovery UGC, et LevelUp en
// sert deux dérivés : la grande image de présentation (en-tête de la fiche du match) et la vignette
// des tableaux qui listent des cartes.
//
// ELLE GOUVERNE trois choses : le renseignement des champs `map_hero_url` (en-tête) et
// `map_thumb_url` (lignes), et l'obtention des octets par le fetcher des variantes de carte
// (`assets.NewDiscoveryMapVariantFetcher`, via la fermeture de `api/map_images_wire.go`). Un titre
// sans la clé ne reçoit aucun champ et ne déclenche aucun appel sortant : le web retombe sur la
// miniature `map_image_url`, puis sur un fond uni.
//
// Halo Infinite : supported. Halo 5 : ABSENTE — ses cartes ne sont pas publiées dans Discovery UGC.
//
// Attention : clé FINE, distincte de `match.detail.core` : elle ne gouverne que ces deux images. Ne pas
// l'élargir.
const CapMapDerivedImages CapabilityKey = "map.derived_images"
