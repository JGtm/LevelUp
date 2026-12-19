/**
 * MatchReplayLink — l'icône « Rejeu » d'une ligne de tableau de matchs, et le lien
 * interne vers la page de rejeu 2D du match.
 *
 * UN SEUL composant pour les deux tableaux (Explorer et Synergies escouade) : deux
 * copies divergeraient sur la route ou sur la règle d'affichage, et une ligne qui
 * pointe vers un rejeu inexistant se lit comme une panne.
 *
 * DEUX PORTES (règle du 2026-09-05, registre L5) :
 *   1. LE TITRE — capability `replay` : un titre sans décodeur de film n'a pas de page de
 *      rejeu (ses routes /replay* rendent 503). Rien n'est rendu, nulle part.
 *   2. LE MATCH — `available` (`has_replay`) : l'artefact existe-t-il pour CE match ? La
 *      route répond 404 sans lui — c'est le sens du champ servi par l'API, résolu en un
 *      seul listing de dossier par requête (jamais un accès disque par ligne).
 *
 * REPÈRE « REJEU 3D » : quand le match s'ouvre aussi en 3D (`available3D`, `has_replay_3d` : rejeu 2D présent ET
 * rejeu 3D prêt dans la scène 3D du bureau, règle unique côté serveur), l'icône porte une petite pastille
 * ambre « 3D » dans la même cellule et devient un bouton qui ouvre un menu « Rejeu 2D / Rejeu 3D »
 * (`ReplayViewMenu`) : la 3D est lourde, le choix se fait à chaque ouverture. Sans 3D, l'icône reste un lien direct
 * vers la 2D. Le serveur ne sert le champ qu'au bureau avec « Rejeu 3D » actif : ailleurs, rien ne change.
 *
 * La porte 1 est ici parce que ce composant est LE point unique de l'icône (Explorer, Synergies
 * escouade, carte de match, tuile « Rejeu » de l'onglet Tactique) : les tableaux masquent EN PLUS
 * leur colonne, pour ne pas laisser un en-tête sans contenu possible.
 *
 * Variante « bouton » de la page match : features/match-view/MatchHeader.replayLink.tsx
 * (même route, présentation différente : bouton avec libellé, pas une cellule).
 */
import { Link } from '@tanstack/react-router'

import { tokenCssVar } from '@/lib/accessibility'
import { useCapability } from '@/lib/capabilities/capabilities'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest } from '@/lib/i18n/generated/common'
import { themedIconSrc } from '@/lib/themedIcon'
import { useTitleSlug } from '@/lib/title-routing'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSettingsDraftStore } from '@/stores/settingsDraftStore'

import { ReplayViewMenu, type ReplayInstantSearch } from './ReplayViewMenu'

/**
 * Présentation du lien. Les DEUX portes, la route et l'icône sont communes : seule
 * change l'enveloppe. Un composant séparé par présentation ferait diverger la règle
 * d'affichage (CLAUDE.md n°6).
 *   - `icon`   : cellule de tableau, boîte de 20x16 px sans cadre (Explorer, Synergies).
 *   - `button` : bouton cadré de 28 px, pour une tuile de match où l'icône nue passait
 *                inaperçue (retour utilisateur 2026-09-09).
 *   - `large`  : bouton SANS bordure de 32 px de zone cliquable (padding transparent), icône de
 *                14 px de haut alignée sur une ligne de texte — la tuile « Rejeu » de la zone
 *                choisie (onglet Tactique), qui lui réserve sa colonne.
 */
type ReplayLinkVariant = 'icon' | 'button' | 'large'

/** Enveloppe du lien et taille de l'icône, par présentation. */
const VARIANT_CLASS: Record<ReplayLinkVariant, { link: string; link3D: string; img: string; img3D: string; badge: string }> = {
  icon: {
    // align-middle : posée sur la ligne de base du texte de la cellule, la boîte de 16 px se
    // décalait du centre vertical de la ligne.
    link: 'group inline-flex h-4 w-5 shrink-0 items-center justify-center align-middle text-muted-foreground hover:text-foreground transition-colors',
    // Repère 3D : la boîte s'élargit de la pastille, l'icône garde sa taille.
    link3D: 'group inline-flex h-4 shrink-0 items-center justify-center gap-0.5 align-middle text-muted-foreground hover:text-foreground transition-colors',
    img: 'h-full w-full shrink-0 object-contain opacity-60 group-hover:opacity-100 transition-opacity',
    // Boîte élargie : l'icône garde sa largeur de 20 px au lieu de remplir une cellule devenue automatique.
    img3D: 'h-full w-5 shrink-0 object-contain opacity-60 group-hover:opacity-100 transition-opacity',
    badge: 'rounded-sm px-[3px] text-[8px] font-bold leading-[10px]',
  },
  button: {
    link: 'group inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-md border border-border bg-transparent text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
    link3D: 'group inline-flex h-7 min-w-7 shrink-0 items-center justify-center gap-1 rounded-md border border-border bg-transparent px-1 text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
    img: 'h-3.5 w-[18px] shrink-0 object-contain opacity-80 group-hover:opacity-100 transition-opacity',
    img3D: 'h-3.5 w-[18px] shrink-0 object-contain opacity-80 group-hover:opacity-100 transition-opacity',
    badge: 'rounded-sm px-1 text-[9px] font-bold leading-3',
  },
  large: {
    link: 'group inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-transparent transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
    link3D: 'group inline-flex h-8 min-w-8 shrink-0 items-center justify-center gap-1 rounded-md bg-transparent px-1 transition-colors hover:bg-accent hover:text-accent-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring',
    img: 'h-3.5 w-auto shrink-0 object-contain',
    img3D: 'h-3.5 w-auto shrink-0 object-contain',
    badge: 'rounded-sm px-1 text-[10px] font-bold leading-3',
  },
}

interface MatchReplayLinkProps {
  /** `has_replay` de la ligne : un artefact de rejeu existe pour ce match. */
  available: boolean
  matchId: string
  playerSlug: string
  /** aria-label + tooltip, fourni par l'i18n de la feature appelante (FR/EN). Sans effet quand `available3D` : le bouton du menu a son texte commun. */
  label: string
  /**
   * `has_replay_3d` de la ligne : le match s'ouvre en 3D (rejeu 2D présent et rejeu 3D prêt dans la scène du
   * bureau). Absent/faux (hébergé, « Rejeu 3D » inactif, rejeu 3D pas prêt) : le lien reste celui de la 2D.
   */
  available3D?: boolean
  /** Présentation (défaut `icon` : la cellule de tableau, cas d'origine). */
  variant?: ReplayLinkVariant
  /**
   * L'instant où ouvrir le rejeu et son horloge (`?t=<ms>&clock=match|film`) : la route du rejeu le
   * convertit une fois le document chargé. Absent : le rejeu s'ouvre au début. `t` est une CHAÎNE
   * dans le schéma de la route, pas un nombre : `FullSearchSchema` fusionne tous les schémas de
   * recherche du dépôt, et un champ numérique y casserait des lecteurs qui supposent chaque valeur
   * déjà une chaîne (`new URLSearchParams(location.search)`).
   *
   * `clock: 'moment'` et `follow` : le lien d'un temps fort. Le rejeu s'ouvre exactement au début du moment (sans le
   * recul des liens tactiques) et sa caméra suit le joueur `follow` (xuid, une chaîne : cf. la route du rejeu).
   */
  search?: ReplayInstantSearch
}

export function MatchReplayLink({
  available,
  matchId,
  playerSlug,
  label,
  available3D = false,
  variant = 'icon',
  search,
}: MatchReplayLinkProps) {
  const titleSlug = useTitleSlug()
  const titreARejeu = useCapability('replay')
  // Thème LOCAL déjà tranché par le store (`dark` | `light`) : l'icône est un raster à
  // deux variantes, elle ne peut pas se teinter en `currentColor`.
  const theme = useSettingsDraftStore((s) => s.localUiPrefs.theme)
  const locale = useAppShellStore((s) => s.locale)
  if (!titreARejeu || !available) return null
  const en3D = available3D
  const classes = VARIANT_CLASS[variant]
  // Boîte de taille FIXE, et non un flex qui négocie sa taille avec la cellule : une image dans un flex au sein d'une
  // cellule à largeur automatique est dimensionnée différemment selon le moteur (invisible sous Firefox, correcte
  // sous Chrome — constaté 2026-07-26 sur la colonne Waypoint voisine). Avec le repère 3D, la boîte garde sa hauteur
  // et s'élargit de la pastille.
  const content = (
    <>
      <img
        src={themedIconSrc('replay', theme)}
        alt=""
        aria-hidden
        // width/height HTML : taille intrinsèque pour le moteur ; object-contain :
        // l'icône n'est pas carrée, le `fill` par défaut la déformerait.
        width={20}
        height={16}
        className={en3D ? classes.img3D : classes.img}
      />
      {en3D && (
        <span
          aria-hidden
          data-replay-3d-badge
          className={classes.badge}
          style={{ backgroundColor: tokenCssVar('replay-3d'), color: tokenCssVar('replay-3d-text') }}
        >
          {formatMessage(commonManifest, 'common.replay3d.badge', locale)}
        </span>
      )}
    </>
  )
  if (en3D) {
    return (
      <ReplayViewMenu
        playerSlug={playerSlug}
        matchId={matchId}
        search={search}
        locale={locale}
        triggerClassName={classes.link3D}
      >
        {content}
      </ReplayViewMenu>
    )
  }
  return (
    <Link
      to="/{-$lang}/t/$titleSlug/players/$playerSlug/matches/$matchId/replay"
      params={{ titleSlug, playerSlug, matchId }}
      {...(search ? { search } : {})}
      onClick={(e) => e.stopPropagation()}
      aria-label={label}
      title={label}
      className={classes.link}
    >
      {content}
    </Link>
  )
}
