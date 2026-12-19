/**
 * useReplayGroundWeapons — LE CÂBLAGE DU CALQUE DES ARMES AU SOL, en un seul point.
 *
 * MÊME PARTI QUE `useReplayWeaponPads` ET `useReplayFlagCarries`, et pour la même raison :
 * `ReplayCanvas.tsx` porte un SEUIL DE TAILLE (`max-lines` eslint, R5) qui ne
 * remonte pas. Un calque de plus s'y branche par un import, un appel et une ligne de peinture —
 * tout le reste (cuisson des vignettes, mémoïsation, tracé, survol) vit ici.
 *
 * LES VIGNETTES SONT LES MÊMES QUE CELLES DES SOCLES, ET C'EST LA DONNÉE QUI LE DIT :
 * `groundWeapons[].w` est le MÊME identifiant de famille que `weaponPads[].weapon` et
 * `loadouts[].w`, donc la même clé dans `weaponLabels` — MODULO SA FORME (cf.
 * `weaponLabelKeyOf`, lot 6.5 du 2026-09-10 : les artefacts cuits l'écrivent en minuscules
 * sans préfixe ici, en majuscules préfixées côté socles et côté `weaponLabels` — un défaut de
 * jointure, pas un manque). La résolution passe par `padIconRefFor`/`padNameFor` — les
 * fonctions PURES qui portent déjà la règle (silhouette pleine plutôt que contour, miroir des
 * atlas, masques de HUD des power-ups, ET DÉSORMAIS la normalisation de clé). Elles sont
 * RÉUTILISÉES et non recopiées : une seconde règle de résolution divergerait au premier
 * ajustement, et l'écran montrerait la même arme de deux façons selon qu'elle est sur son
 * socle ou par terre.
 *
 * DEUXIÈME COPIE DE LA CUISSON (CLAUDE.md n°6) : l'effet ci-dessous a le même corps que celui
 * de `useReplayWeaponPads` — charger, teindre deux fois (corps et liseré), repeindre. Il en
 * diverge par ses ENCRES, qui sont le sujet de chaque calque. À la TROISIÈME copie, centraliser
 * et poser le garde-rail.
 *
 * LE SURVOL EXISTE DEPUIS LE LOT 6.5 (2026-09-10) — la réserve du 2026-08-30 ci-dessous est
 * DATÉE et LEVÉE, elle reste par exigence CLAUDE.md n°9 (doc inversée) : « PAS DE SURVOL, ET
 * C'EST DÉLIBÉRÉ (périmètre du lot du 2026-08-30) : le calque affiche, il n'interroge pas. »
 * C'était vrai jusqu'à ce lot ; ce n'est plus le cas. L'infobulle lit `dropper`/`picker` — DÉJÀ
 * publiés, déjà servis à chaque rejeu — via `nameOfSlot`, LA MÊME résolution frame-aware que
 * les poses d'équipement (`ownerNameOf` de `ReplayCanvasTips`). UNE LIGNE, jamais deux (cf.
 * `ReplayGroundWeaponTip.tsx`) : « <arme> · lâchée par X · reprise par Y ».
 *
 * LE FILTRE « ARMES SPÉCIALES SEULEMENT » (item B du même lot) retire les objets AVANT le
 * tracé ET le survol — une arme filtrée ne se peint pas et ne se survole pas, exactement comme
 * si le film ne la publiait pas. Le rôle vient de `weaponLabels[key].role`, posé À LA REQUÊTE
 * (jamais une table d'armes en dur côté web) ; un rôle ABSENT n'est jamais spécial
 * (`isSpecialWeaponRole`).
 */
import { useCallback, useEffect, useMemo, useRef, useState, type PointerEvent, type RefObject } from 'react'

import { useTitleSlug } from '@/lib/title-routing'
import type { ReplayGroundWeapon } from '@/lib/api/types'

import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import { tintedIconCanvas } from './replayDraw'
import { withLoadedImage } from './loadedImage'
import {
  drawGroundWeaponsLayer,
  groundWeaponAt,
  type GroundWeaponIcon,
  type GroundWeaponView,
} from './groundWeaponsLayer'
import { visibleGroundWeapons } from '../model/startingWeaponsOnGround'
import { groundWeaponAmmoAt, groundWeaponAmmoLine } from '../model/groundWeaponAmmo'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import type { XY } from '../../../lib/replay/replayLogic'
import { padIconRefFor, padNameFor, weaponRoleOf, isSpecialWeaponRole } from './useReplayWeaponPads'
import { canvasSizeFactor } from '../export/exportLayoutStore'

/** Ce qui est survolé : l'arme, où poser l'infobulle, et les DEUX lignes déjà composées. */
export interface GroundWeaponHover {
  item: ReplayGroundWeapon
  at: XY
  /** Le nom de l'arme, résolu comme celui d'un socle (bilingue, ou son identifiant à défaut). */
  weaponName: string
  /** « apparue », « lâchée par X », ou « lâchée par un joueur non nommé » — jamais les deux. */
  originLine: string
  /** « reprise par Y » (ou « ... non nommé ») ; `null` tant qu'aucun ramassage n'est mesuré. */
  pickupLine: string | null
  /**
   * Les munitions de l'arme au sol, déjà composées — ou `null`, qui reste le cas le plus
   * fréquent (arme `spawned` sans lecture sur l'objet, lâcheur non mesuré, arme hors du relevé,
   * arme à jauge, lecture trop vieille).
   *
   * DEUX NATURES DE LECTURE, ET LA LIGNE DIT LAQUELLE (`groundWeaponAmmo.ts`) :
   *
   * - EXACTE (`kind: 'exact'`, lot 6.10) — le chargeur et la réserve lus SUR L'OBJET, dans son
   *   record de création, à l'instant même du lâcher. Elle s'affiche SANS « ≈ » et SANS âge :
   *   il n'y a rien à dater, et l'orner d'une approximation ferait passer une mesure pour une
   *   estimation.
   * - DATÉE (`kind: 'dated'`, lot 6.6) — la dernière lecture d'inventaire du LÂCHEUR, prise aux
   *   images-clés, en retard de 9,0 s en médiane. Elle ne s'affiche JAMAIS sans son « ≈ » ni
   *   sans son âge : le chiffre n'est pas celui du lâcher, et la fenêtre d'écart est exactement
   *   celle pendant laquelle le porteur a tiré.
   *
   * LES TROIS STRINGS PORTENT CETTE FRONTIÈRE et vivent ensemble : `groundWeaponAmmoExactFmt`
   * d'un côté, `groundWeaponAmmoFmt` / `groundWeaponAmmoResFmt` de l'autre (`i18nContract.ts`).
   * `groundWeaponAmmoLine` choisit sur la NATURE de la lecture, jamais sur le goût de
   * l'appelant.
   */
  ammoLine: string | null
}

export interface GroundWeaponsInput {
  doc: ReplayDocumentReady
  /** Le cadrage PARTAGÉ du canvas : tous les calques projettent la même scène. */
  view: GroundWeaponView
  /** Faux quand le calque est éteint : rien n'est dessiné, rien ne se survole. */
  enabled: boolean
  /**
   * Le filtre « armes spéciales seulement » (item B, lot 6.5) : ne garde que les objets dont
   * `weaponLabels[key].role` vaut sniper/power/special. Un rôle absent est exclu quand ce
   * drapeau est vrai — jamais deviné spécial — et reste visible quand il est faux.
   */
  specialOnly: boolean
  /** Réaffiche les armes de départ lâchées (`model/startingWeaponsOnGround.ts`) ; faux = masquées. */
  includeStarting: boolean
  /**
   * Les deux encres : le CORPS à l'encre du marquage, le LISERÉ à l'encre NEUTRE.
   *
   * LE LISERÉ N'EST NI NOIR NI COLORÉ PAR NATURE. Noir, il se confondrait avec les contours des
   * cartes en niveaux de gris (retour utilisateur du 2026-08-28 sur les socles) ; teint d'une
   * couleur d'enjeu — l'or d'un power-up, l'orange d'une arme de puissance — il ferait lire une
   * arme abandonnée comme un socle. L'encre du « aucun camp » dit exactement ce qu'est l'objet.
   */
  ink: { fill: string; outline: string }
  /** Repeindre la scène : les vignettes arrivent après coup (chargement asynchrone). */
  redraw: () => void
  /** L'image courante, telle que la boucle de lecture la tient (pour le SURVOL uniquement). */
  frameRef: RefObject<number>
  /**
   * Le nom du joueur qui occupait un slot à une image donnée — LA MÊME résolution frame-aware
   * que celle des poses d'équipement (`useSlotIdentity.nameOfSlot`). `null` = slot libre ou
   * vie sans propriétaire connu : l'infobulle dit alors « joueur non nommé », jamais un nom
   * deviné.
   */
  nameOfSlot: (slot: number, frame: number) => string | null
  locale: ReplayLocale
  /**
   * SEUL ET MASQUER (panneau de joueur) : faux quand l'arme est retirée de la carte — elle appartient à
   * celui qui l'a lâchée et à celui qui l'a reprise. Une arme sans lâcheur ni ramasseur lu reste. Absent
   * = tout se dessine. Le filtre n'agit que sur le TRACÉ et le SURVOL, jamais sur la disponibilité.
   */
  shown?: (w: ReplayGroundWeapon) => boolean
}

export interface GroundWeapons {
  /** Le film porte-t-il des armes au sol (après le filtre « spéciales », AVANT celui des armes de départ) ? Une bascule qui ne commande rien ne
   *  s'affiche pas. */
  available: boolean
  /**
   * LE NOM DU CALQUE, porté par le calque et non par la table de liaison du canvas
   * (2026-09-06, revue R1 constat C2) : c'est ce qui rend impossible de peindre ce geste
   * sous l'identité d'un autre calque.
   */
  id: 'armes-au-sol'
  /** Trace le calque à l'image demandée ; ne fait rien quand il est éteint. */
  paint: (ctx: CanvasRenderingContext2D, frame: number, k: number) => void
  hover: GroundWeaponHover | null
  onPointerMove: (event: PointerEvent<HTMLCanvasElement>) => void
  onPointerLeave: () => void
}

/**
 * groundWeaponOriginLine — LA PREMIÈRE LIGNE DE L'INFOBULLE : ce que l'origine mesurée permet
 * de dire, et rien de plus (cf. l'en-tête pour la mesure qui la justifie).
 */
function groundWeaponOriginLine(
  item: ReplayGroundWeapon,
  nameOfSlot: (slot: number, frame: number) => string | null,
  t: (typeof REPLAY_TEXT)['fr'],
): string {
  if (item.origin === 'spawned') return t.groundWeaponSpawned
  const name = nameOfSlot(item.dropper, item.t0)
  return name ? t.groundWeaponDroppedByFmt(name) : t.groundWeaponDropperUnknown
}

/**
 * groundWeaponAmmoFragment — LE TROISIÈME FRAGMENT : ce qu'il restait dans l'arme.
 *
 * IL PASSE PAR LE MODÈLE PUR (`groundWeaponAmmo.ts`), qui porte à la fois le CHOIX de la source
 * (exacte lue sur l'objet, sinon la lecture d'inventaire datée du lâcheur) et la phrase : la
 * règle « une valeur datée ne se montre jamais sans son âge » ne peut pas se perdre en route si
 * les deux ne se séparent jamais.
 */
function groundWeaponAmmoFragment(
  doc: ReplayDocumentReady,
  item: ReplayGroundWeapon,
  t: (typeof REPLAY_TEXT)['fr'],
): string | null {
  const reading = groundWeaponAmmoAt(doc, item)
  return reading ? groundWeaponAmmoLine(t, reading) : null
}

/** groundWeaponPickupLine — LA SECONDE LIGNE, ou `null` tant qu'aucune reprise n'est mesurée. */
function groundWeaponPickupLine(
  item: ReplayGroundWeapon,
  nameOfSlot: (slot: number, frame: number) => string | null,
  t: (typeof REPLAY_TEXT)['fr'],
): string | null {
  if (item.picker < 0) return null
  const name = nameOfSlot(item.picker, item.t1)
  return name ? t.groundWeaponPickedByFmt(name) : t.groundWeaponPickerUnknown
}

export function useReplayGroundWeapons({
  doc,
  view,
  enabled,
  specialOnly,
  includeStarting,
  ink,
  redraw,
  frameRef,
  nameOfSlot,
  locale,
  shown,
}: GroundWeaponsInput): GroundWeapons {
  const labels = doc.weaponLabels
  const titleSlug = useTitleSlug()
  const t = REPLAY_TEXT[locale]

  // UNE VARIABLE NOMMÉE N'EST PAS UN STYLE, C'EST LE CONTOURNEMENT D'UN PIÈGE TYPESCRIPT :
  // `doc.groundWeapons` porte le type D'INTERSECTION que `ReplayDocument` compose (le schéma
  // généré, `origin: string`, ET `ReplayGroundWeapon`, `origin: 'dropped' | 'spawned'` — cf.
  // `ReplayDocumentDeltaLayers`). Assigner cette intersection à une variable EXPLICITEMENT
  // typée fixe la surcharge de `.filter()` que TypeScript choisit ; appeler `.filter()`
  // directement sur `doc.groundWeapons` la fait résoudre sur le schéma généré et perd le
  // membre `'dropped' | 'spawned'` au profit d'un `string` que `drawGroundWeaponsLayer` et
  // `groundWeaponAt` refusent ensuite.
  const allGroundWeapons: readonly ReplayGroundWeapon[] = doc.groundWeapons

  // LE FILTRE RETIRE LES OBJETS AVANT TOUT LE RESTE (tracé, survol, cuisson) : une arme
  // écartée ici se comporte exactement comme si le film ne la publiait pas.
  // DISPONIBILITÉ AVANT LE FILTRE DES ARMES DE DÉPART : un film dont tout le sol est fait d'armes
  // de départ garde son calque et l'option qui permet justement de les réafficher.
  const candidates = useMemo<readonly ReplayGroundWeapon[]>(
    () => (specialOnly ? allGroundWeapons.filter((item) => isSpecialWeaponRole(weaponRoleOf(item.w, labels))) : allGroundWeapons),
    [allGroundWeapons, specialOnly, labels],
  )
  const items = useMemo(
    () => visibleGroundWeapons(candidates, doc.loadouts, includeStarting),
    [candidates, doc.loadouts, includeStarting],
  )

  // CE QUI SE DESSINE ET SE SURVOLE : les vignettes se chargent pour tout `items`, un filtre qui bascule ne
  // les recharge pas.
  const drawn = useMemo(() => (shown ? items.filter(shown) : items), [items, shown])

  // UNE TABLE PAR RÉFÉRENCE, pas un état : la remplir ne doit pas re-rendre la page (la boucle
  // de dessin la lit pendant qu'elle peint). Même règle que les vignettes de socle et de
  // grenade — le repeint passe par `redraw`, jamais par un `setState`.
  const iconsRef = useRef<Map<string, GroundWeaponIcon>>(new Map())

  useEffect(() => {
    // Une table NEUVE à chaque cuisson : garder l'ancienne servirait des vignettes teintes au
    // thème précédent le temps que les images se rechargent.
    const map = new Map<string, GroundWeaponIcon>()
    iconsRef.current = map
    const seen = new Set<string>()
    for (const item of items) {
      if (seen.has(item.w)) continue
      const ref = padIconRefFor(item.w, labels, titleSlug)
      if (!ref) continue
      seen.add(item.w)
      const { url, tinted, mirrored } = ref
      const weapon = item.w
      withLoadedImage(url, (im) => {
        map.set(weapon, {
          // Une image FINIE garde ses couleurs (`tinted` faux) sauf si le miroir l'oblige à
          // repasser par le canvas hors écran — exactement la règle des socles.
          fill: tinted || mirrored ? tintedIconCanvas(im, ink.fill, { mirrored, tinted }) : im,
          // Le LISERÉ ne demande que la SILHOUETTE : `source-in` la rend de n'importe quelle
          // image à alpha, image finie comprise.
          outline: tintedIconCanvas(im, ink.outline, { mirrored }),
        })
        redraw()
      })
    }
  }, [items, labels, titleSlug, ink.fill, ink.outline, redraw])

  const paint = useCallback(
    (ctx: CanvasRenderingContext2D, frame: number, k: number) => {
      if (!enabled || drawn.length === 0) return
      drawGroundWeaponsLayer(ctx, drawn, view, { frame, k }, {
        iconOf: (weapon) => iconsRef.current.get(weapon) ?? null,
      })
    },
    [enabled, drawn, view],
  )

  const [hover, setHover] = useState<GroundWeaponHover | null>(null)

  const onPointerMove = useCallback(
    (event: PointerEvent<HTMLCanvasElement>) => {
      if (!enabled || drawn.length === 0 || view.width === 0) {
        setHover((prev) => (prev === null ? prev : null))
        return
      }
      const rect = event.currentTarget.getBoundingClientRect()
      // Le contexte dessine en pixels CSS ; le rapport ne vaut 1 que si la mise en page ne
      // remet pas le canevas à l'échelle — on le calcule plutôt que de le supposer (même
      // amorce que le survol des socles, des poses et des drapeaux).
      const kx = rect.width > 0 ? view.width / rect.width : 1
      const ky = rect.height > 0 ? view.height / rect.height : 1
      const at = { x: (event.clientX - rect.left) * kx, y: (event.clientY - rect.top) * ky }
      const found = groundWeaponAt(drawn, view, frameRef.current, canvasSizeFactor(), at)
      setHover((prev) => {
        if (!found) return prev === null ? prev : null
        const next: GroundWeaponHover = {
          item: found,
          at,
          weaponName: padNameFor(found.w, labels, t, locale, doc.abilityLabels),
          originLine: groundWeaponOriginLine(found, nameOfSlot, t),
          pickupLine: groundWeaponPickupLine(found, nameOfSlot, t),
          ammoLine: groundWeaponAmmoFragment(doc, found, t),
        }
        if (
          prev &&
          prev.item === next.item &&
          prev.at.x === at.x &&
          prev.at.y === at.y &&
          prev.originLine === next.originLine &&
          prev.pickupLine === next.pickupLine &&
          prev.ammoLine === next.ammoLine
        ) {
          return prev
        }
        return next
      })
    },
    [enabled, drawn, view, frameRef, labels, t, locale, nameOfSlot, doc],
  )

  const onPointerLeave = useCallback(() => {
    setHover((prev) => (prev === null ? prev : null))
  }, [])

  return { id: 'armes-au-sol', available: candidates.length > 0, paint, hover, onPointerMove, onPointerLeave }
}
