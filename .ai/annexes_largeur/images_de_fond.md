# Images de fond — taille d'origine des sources (E.0)

Relevé du 2026-12-02. « Dépôt » : fichier mesuré dans `apps/web/public/` (en-tête binaire PNG ou WebP lu par un
script). « Témoins » : taille reprise de `temoins_avant.md` (source distante ou servie par le serveur Go, absente
du dépôt).

| N° | Usage | Source | Taille d'origine | Origine de la mesure |
|---|---|---|---|---|
| 1 | `features/home/HomeHeroBanner.tsx` (deux calques du fondu enchaîné) | `public/titles/halo_infinite/*` (7 fichiers : `Infinite.png`, `LoneWolves.png`, `echoes-within-header.webp`, `HINF-S2_Fracture_Entrenched.png`, `Halo-infinite-dlc-reach.png`, `halo-infinite-dlc-combined-arms.png`, `infinite_fractures_tenrai.png`) et `public/titles/halo_5/wallpaper_halo_5_guardians_01.webp` | 1 600 × 450 pour les 8 | Dépôt |
| 2 | `features/home/HomeSpartanIdentityBanner.tsx` (bannière du joueur) | `banner_image_url` publiée par Halo | 1 048 × 196 (deux bannières mesurées) | Témoins |
| 3 | `features/explorer/ExplorerTargetIdentityBanner.tsx` (bannière du joueur cible) | idem | 1 048 × 196 | Témoins |
| 4 | `features/match-view/MatchHeader.backdrop.tsx` | `map_hero_url` (grande image de la carte) ; repli `map_image_url` (miniature) | 1 516 × 852 pour la grande image ; miniature non mesurée, plus étroite que la moitié du cadre d'après le plan | Témoins |
| 5 | `features/home/HomeBattlePassPanel.tsx` | `background_image_url` ou `image_url` du passe | 986 × 248 | Témoins |
| 6 | `features/palmares/SeasonPassPage.tsx` (cartes des passes, zoom de survol conservé) | idem | non mesurée (page vide pour le joueur de mesure) ; mêmes images que 5 | Témoins |
| 7 | `features/palmares/SeasonPassPage.tsx` (image principale du passe) | `background_image_url` | non mesurée, même source que 5 (986 × 248 attendue) | Témoins |
| 8 | `features/home/HomeAscensionWidget.tsx` | `public/auntie-dot.webp` | 398 × 296 | Dépôt (confirme les témoins) |
| 9 | `features/home/HomePrestigeSection.tsx` | `/static/prestige-assets/prestige-bg.webp` (servi par le serveur, absent de `public/`) | 1 920 × 411 | Témoins |
| 10 | `features/home/HomeSpartanIdentityBanner.tsx` (plaque Halo 5) | `public/titles/halo_5/spartan/nameplates/*.webp` | 1 296 × 272 pour les 308 fichiers | Dépôt |
| 11 | `features/explorer/ExplorerTargetIdentityBanner.tsx` (plaque Halo 5, bandeau avec identité) | idem | 1 296 × 272 | Dépôt |
| 12 | `features/explorer/ExplorerTargetIdentityBanner.tsx` (plaque Halo 5, branche sans identité) | idem | 1 296 × 272 | Dépôt |

Les usages 10 à 12 partagent un seul composant (`features/spartan-customizer/NameplateFond.tsx`), qui porte la
taille d'origine des plaques une seule fois.

## Remarques

- Les huit images d'en-tête de l'Accueil sont toutes à 1 600 × 450 : au-delà de 1 600 px de largeur de cadre, les
  côtés se remplissent de flou ; en deçà, l'image est rognée.
- Les plaques Halo 5 sont toutes à 1 296 × 272 (308 fichiers mesurés).
- Les bannières de joueur (1 048 × 196) dans un cadre de 218 à 220 px de haut sont agrandies de 111 à 112 % : sous
  la limite de 115 %, l'affichage reste celui d'aujourd'hui.
