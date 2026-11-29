/**
 * ReplayCardKit — LES CELLULES D'ÉQUIPEMENT d'une fiche de joueur : l'arme en main, la seconde arme, la grenade, l'équipement
 * et l'objectif porté. Cinq cellules à LARGEUR FIXE (`COTES_KIT`), toujours rendues : une donnée absente laisse sa
 * cellule vide plutôt que de décaler les fiches voisines, ce qui aligne les fiches entre elles.
 *
 * LES LECTURES SONT CELLES DE LA FICHE ET DU BLOC « À L'INSTANT » : les armes ordonnées (`equippedWeapons`), les grenades
 * (`rowInventory`, qui départage l'axe des grenades et l'inventaire aux images-clés), la capacité (`abilityAt`, ses
 * charges) et l'objectif porté. CHAQUE CELLULE PÂLIT AVEC L'ÂGE DE SA LECTURE et le dit en infobulle : l'inventaire ne
 * se lit qu'aux images-clés, une toutes les ~20 s. Rien n'est écrit sur une cellule qui n'ait sa place : les
 * munitions, le stock par type, l'arme rangée et la provenance des lectures passent par l'infobulle.
 *
 * L'ÉQUIPEMENT ACTIF PREND LA CELLULE DE L'ÉQUIPEMENT : le surbouclier (icône dorée) et le camouflage (icône
 * pointillée) y remplacent la capacité le temps de l'épisode ; leur nom est en infobulle. L'objectif porté est une
 * icône dans sa cellule, jamais un filigrane. L'échange d'arme glisse la vignette entrante de la largeur de sa
 * cellule ; la grenade lancée naît de la même façon qu'un badge (0,55 vers 1, 0,18 s).
 */
import type { CSSProperties, ReactNode } from 'react'

import { WeaponIcon } from '@/components/ui/WeaponIcon'
import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'

import { ReplayObjectiveGlyph } from './ReplayObjectiveGlyph'
import { abilityChargesAt, type AbilityChargeDisplay } from '../model/abilityChargeLogic'
import { carriedUsesAt } from '../model/carriedUsesLogic'
import { COTES_KIT } from '../model/cardGabarit'
import type { ActiveEquipment } from '../model/equipmentFx'
import { drawnSwapAt, type EquippedReading } from '../model/equippedLogic'
import { GRENADE_THROW_HOLD_MS, grenadeThrowActive } from '../model/grenadeFx'
import { handCellHint } from '../model/handCellHint'
import { grenadeBoxHint, selectedGrenadeFrom } from '../model/inventoryReading'
import type { ObjectiveMarkKind } from '../model/objectiveMark'
import { readingAgeTitle } from '../model/playerNowReadings'
import { rowInventory, type RowInventory } from '../model/rosterRowReadings'
import { MIRROR_STYLE, weaponFullIcon } from '../model/weaponFullIcon'
import { catalogText, type CatalogLabel } from '../i18n/catalogLabel'
import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import { formatSeconds, frameToMs, freshness, msToFrames, READING_FADE } from '../../../lib/replay/replayLogic'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import { abilityAt, LOADOUT_SRC_BIRTH } from '../../../lib/replay/slotReadings'

/** Durée de l'animation d'échange — celle de la feuille de style, calée sur la rémanence des lancers. */
export const SWAP_ANIM_MS = 340

type ReplayText = (typeof REPLAY_TEXT)[ReplayLocale]

/** Ce que partagent les cellules : le document, l'image, la langue, l'estompage de lecture. */
export interface KitBase {
  doc: ReplayDocumentReady
  frame: number
  locale: ReplayLocale
  /** Âge, en images, auquel une lecture d'inventaire est au plancher d'opacité (`useCardScene`). */
  readingFull: number
}

/** Une cellule : sa classe de largeur, son estompage, son infobulle. */
function Cell({ cls, title, opacity, children }: {
  cls: string
  title?: string
  opacity?: number
  children?: ReactNode
}) {
  return (
    <span className={`rc-k ${cls}`} style={opacity === undefined ? undefined : { opacity }} title={title}>
      {children}
    </span>
  )
}

/** La vignette d'une arme : l'icône extraite quand le document en pointe une, le libellé sinon (jamais l'icône d'une voisine). */
function WeaponThumb({ doc, id, locale, w, h, swap }: {
  doc: ReplayDocumentReady
  id: string
  locale: ReplayLocale
  w: number
  h: number
  /** L'échange en cours : son avancement et sa durée en images ; la vignette entrante glisse de la largeur de sa cellule. */
  swap?: { age: number; span: number }
}) {
  const lbl = doc.weaponLabels?.[id]
  const name = catalogText(lbl, locale)
  const icon = lbl?.img ? weaponFullIcon(lbl.img) : null
  const style: CSSProperties & { '--replay-dx'?: string } = { width: w, height: h }
  if (swap) {
    // Délai négatif = avancement réel : l'animation reprend où elle en était malgré les re-rendus.
    style.animationDelay = `${(-(Math.min(swap.age, swap.span) / swap.span) * (SWAP_ANIM_MS / 1000)).toFixed(3)}s`
    style['--replay-dx'] = `${w}px`
  }
  return (
    <span
      className={`inline-flex items-center justify-start overflow-hidden ${swap ? 'replay-wswap-l' : ''}`}
      style={style}
    >
      {icon ? (
        <WeaponIcon
          imageUrl={icon.url}
          tinted={lbl?.tinted}
          label={name ?? id}
          width={w}
          height={h}
          className="text-foreground"
          style={icon.mirrored ? MIRROR_STYLE : undefined}
        />
      ) : (
        <span className="truncate text-3xs font-semibold text-foreground">{name ?? id}</span>
      )}
    </span>
  )
}

/** L'infobulle de l'arme en main : l'arme rangée nommée, les munitions et les marques de la main, la provenance et l'âge. */
function handTitle(t: ReplayText, base: KitBase, slot: number, equipped: EquippedReading): string {
  const { doc, frame, locale } = base
  const stowed = equipped.weapons[1]
  const stowedName = stowed ? (catalogText(doc.weaponLabels?.[stowed.id], locale) ?? stowed.id) : null
  return [
    stowedName === null ? null : equipped.drawn !== null ? t.weaponStowedFmt(stowedName) : stowedName,
    handCellHint(t, doc, slot, frame, equipped),
    equipped.src === LOADOUT_SRC_BIRTH ? t.loadoutBirth : null,
    readingAgeTitle(t.loadoutAge, t.loadoutAhead, equipped.age, doc),
  ]
    .filter((p): p is string => !!p)
    .join(' · ')
}

/**
 * L'arme EN MAIN (la première de la lecture ordonnée) et l'arme RANGÉE (la seconde, discrète). Sans loadout lu : les
 * deux cellules restent, vides. La vignette entrante d'un échange glisse (`drawnSwapAt`).
 */
function WeaponCells({ base, slot, equipped }: { base: KitBase; slot: number; equipped: EquippedReading | null }) {
  const { doc, frame, locale, readingFull } = base
  const t = REPLAY_TEXT[locale]
  const hand = equipped?.weapons[0]
  const stowed = equipped?.weapons[1]
  if (!equipped || !hand) return (<><Cell cls="rc-k--w1" /><Cell cls="rc-k--w2" /></>)
  const span = Math.max(1, msToFrames(SWAP_ANIM_MS, doc))
  const swapAge = drawnSwapAt(doc, slot, frame, span)
  const fade = freshness(equipped.age, readingFull, READING_FADE)
  return (
    <>
      <Cell cls="rc-k--w1" opacity={fade} title={handTitle(t, base, slot, equipped)}>
        <WeaponThumb
          doc={doc}
          id={hand.id}
          locale={locale}
          w={COTES_KIT.mainW}
          h={COTES_KIT.mainIconH}
          swap={swapAge === null ? undefined : { age: swapAge, span }}
        />
      </Cell>
      <Cell cls="rc-k--w2" opacity={fade}>
        {stowed && <WeaponThumb doc={doc} id={stowed.id} locale={locale} w={COTES_KIT.secondeW} h={COTES_KIT.secondeIconH} />}
      </Cell>
    </>
  )
}

/** L'infobulle de la grenade : le type désigné et d'où vient la désignation, puis le stock par type et l'âge de la lecture. */
function grenadeTitle(t: ReplayText, doc: ReplayDocumentReady, inv: RowInventory, thrown: string | null): string | undefined {
  const { box, grenades } = inv
  if (!box) return thrown ?? undefined
  const selected = selectedGrenadeFrom(box.g, box.gs)
  const sel = typeof selected === 'object' && selected !== null ? selected : null
  const chosen = sel ? (grenades.find((g) => g.rank === sel.rank) ?? null) : null
  return [
    thrown,
    chosen && sel ? `${chosen.name} — ${sel.read ? t.grenadeSelectedRead : t.grenadeSelected}` : null,
    selected === 'indeterminate' ? t.grenadeSelUnknown : null,
    grenadeBoxHint(t, box, grenades, doc),
  ]
    .filter((p): p is string => !!p)
    .join(' · ')
}

/**
 * La GRENADE : la vignette du type qui partira et son stock ; plusieurs types sans sélecteur lu, le total porté sans
 * vignette (on ne devine pas lequel partira). Aucune grenade lue : cellule vide, sans infobulle. Un lancer récent
 * (`grenadeThrowActive`) fait naître l'icône ; la clé porte l'image du lancer, l'animation ne repart pas à chaque image.
 */
function GrenadeCell({ base, inv, filmIndex }: { base: KitBase; inv: RowInventory; filmIndex: number | null }) {
  const { doc, frame, locale, readingFull } = base
  const t = REPLAY_TEXT[locale]
  const { grenade, box } = inv
  const hold = Math.max(1, msToFrames(GRENADE_THROW_HOLD_MS, doc))
  const thrown = filmIndex !== null ? grenadeThrowActive(doc, filmIndex, frame, hold) : null
  const thrownTitle = thrown ? `${t.grenadeThrown} — ${catalogText(doc.grenadeLabels[thrown.rank], locale) ?? thrown.rank}` : null
  if (!grenade || !box) return <Cell cls="rc-k--gr" title={thrownTitle ?? undefined} />
  const icon = grenade.selected?.icon
  return (
    <Cell cls="rc-k--gr" opacity={freshness(box.age, readingFull, READING_FADE)} title={grenadeTitle(t, doc, inv, thrownTitle)}>
      <span
        key={thrown ? `gic-${frame - thrown.age}` : 'gr'}
        className={`inline-flex items-center gap-px text-foreground ${thrown ? 'replay-gpop' : ''}`}
      >
        {icon && (
          <WeaponIcon imageUrl={icon.url} tinted={icon.tinted} label={grenade.selected?.name ?? ''} width={COTES_KIT.iconPx} height={COTES_KIT.iconPx} />
        )}
        <small>{grenade.count}</small>
      </span>
    </Cell>
  )
}

/** Le surbouclier (un bouclier plein) et le camouflage (un œil en pointillés) : leurs icônes, à l'encre courante. */
function ActiveGlyph({ kind }: { kind: 'overshield' | 'camo' }) {
  return (
    <svg width={COTES_KIT.iconPx} height={COTES_KIT.iconPx} viewBox="0 0 16 16" aria-hidden="true" focusable="false">
      {kind === 'overshield' ? (
        <path fill="currentColor" d="M8 1.5l5.5 2v4c0 3.4-2.4 5.8-5.5 7-3.1-1.2-5.5-3.6-5.5-7v-4z" />
      ) : (
        <path d="M1.5 8s2.5-4 6.5-4 6.5 4 6.5 4-2.5 4-6.5 4S1.5 8 1.5 8z" fill="none" stroke="currentColor" strokeWidth="1.5" strokeDasharray="2 1.6" />
      )}
    </svg>
  )
}

/** Un rang LU mais NON IDENTIFIÉ : un glyphe neutre en pointillés — « il y avait quelque chose ici, on ne sait pas quoi ». */
function AbilityUnknownMark({ label }: { label: string }) {
  return (
    <span role="img" aria-label={label} title={label} className="inline-flex items-center text-muted-foreground opacity-70">
      <svg width={COTES_KIT.iconPx} height={COTES_KIT.iconPx} viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="1.2" strokeDasharray="2.4 1.8" aria-hidden="true">
        <rect x="2.4" y="2.4" width="11.2" height="11.2" rx="2.4" />
      </svg>
    </span>
  )
}

/** Ce que dit l'infobulle des charges : le compte et l'âge de SA lecture, ou d'où vient l'affirmation « plein ». */
function chargeTitle(charge: AbilityChargeDisplay, doc: ReplayDocumentReady, t: ReplayText): string {
  if (charge.kind === 'full') return t.abilityChargesFullHint
  return `${t.abilityChargesCount(charge.charges)} · ${t.abilityChargesAge} ${formatSeconds(frameToMs(charge.age, doc))}`
}

/** Le nom de la capacité et sa vignette de HUD ; un rang hors table garde son NUMÉRO dans le texte. `null` : rien n'a été lu. */
function abilityLabel(doc: ReplayDocumentReady, rank: number, t: ReplayText, locale: ReplayLocale) {
  const lbl: CatalogLabel | undefined = doc.abilityLabels?.[String(rank)]
  const name = catalogText(lbl, locale)
  return name
    ? { text: name, known: true, img: lbl?.img, tinted: lbl?.tinted }
    : { text: t.abilityUnidentified(rank), known: false, img: undefined, tinted: undefined }
}

/**
 * L'ÉQUIPEMENT : l'état actif (surbouclier, camouflage) quand il y en a un, sinon la capacité portée avec ses
 * charges — le compte à côté de l'icône, ou « plein » / rien en infobulle (`abilityChargesAt`, `carriedUsesAt`). Aucune
 * lecture dans la vie en cours : rien n'est rendu, jamais la capacité d'une vie précédente du slot.
 */
function EquipmentCell({ base, slot, active }: { base: KitBase; slot: number; active: ActiveEquipment | null }) {
  const { doc, frame, locale, readingFull } = base
  const t = REPLAY_TEXT[locale]
  const state = active?.overshield ? 'overshield' : active?.camo ? 'camo' : null
  if (state) {
    return (
      <Cell cls={`rc-k--eq rc-k--on ${state === 'camo' ? 'rc-k--camo' : ''}`} title={t.equipmentActive[state]}>
        <span key={state} className="rc-pop inline-flex"><ActiveGlyph kind={state} /></span>
      </Cell>
    )
  }
  const read = abilityAt(doc, slot, frame)
  if (!read) return <Cell cls="rc-k--eq" />
  const ability = abilityLabel(doc, read.rank, t, locale)
  const charge = abilityChargesAt(doc, slot, frame, read.rank) ?? carriedUsesAt(doc, slot, frame, read.rank)
  const ms = formatSeconds(frameToMs(Math.abs(read.age), doc))
  const when = read.age < 0 ? `${t.abilityAhead} ${ms}` : `${t.abilityAge} ${ms}`
  const title = [`${t.abilityLabel} — ${ability.text} · ${when}`, charge ? chargeTitle(charge, doc, t) : null]
    .filter(Boolean)
    .join(' · ')
  return (
    <Cell cls="rc-k--eq" opacity={freshness(read.age, readingFull, READING_FADE)} title={title}>
      {ability.img ? (
        <WeaponIcon imageUrl={ability.img} tinted={ability.tinted} label={ability.text} width={COTES_KIT.iconPx} height={COTES_KIT.iconPx} />
      ) : ability.known ? (
        <span className="truncate text-3xs">{ability.text}</span>
      ) : (
        <AbilityUnknownMark label={ability.text} />
      )}
      {charge?.kind === 'count' && <small>{charge.charges}</small>}
    </Cell>
  )
}

/** L'OBJECTIF PORTÉ : l'icône à l'encre `legendary`, dans sa cellule — pas de filigrane. Elle naît à la prise. */
function ObjectiveCell({ kind, t }: { kind: ObjectiveMarkKind | null; t: ReplayText }) {
  if (!kind) return <Cell cls="rc-k--ob" />
  return (
    <Cell cls="rc-k--ob" title={t.objectiveCarry[kind]}>
      <span key={kind} className="rc-pop inline-flex" style={{ color: tokenCssVar('legendary') }}>
        <ReplayObjectiveGlyph kind={kind} sizePx={COTES_KIT.objectifIconPx} />
      </span>
    </Cell>
  )
}

/**
 * ReplayCardKit — les cinq cellules d'équipement d'un joueur. Un joueur sans vie (mort, ou jamais apparu) n'affirme
 * plus rien : les cinq cellules restent, vides.
 */
export function ReplayCardKit({ base, slot, equipped, filmIndex, equipment, objective }: {
  base: KitBase
  /** Le slot de la vie courante ; `undefined` : aucune vie, cellules vides. */
  slot: number | undefined
  equipped: EquippedReading | null
  filmIndex: number | null
  equipment: ActiveEquipment | null
  objective: ObjectiveMarkKind | null
}) {
  const t = REPLAY_TEXT[base.locale]
  if (slot === undefined) {
    return (
      <div className="rc-kit">
        <Cell cls="rc-k--w1" /><Cell cls="rc-k--w2" /><Cell cls="rc-k--gr" /><Cell cls="rc-k--eq" /><Cell cls="rc-k--ob" />
      </div>
    )
  }
  const inv = rowInventory(base.doc, base.locale, slot, base.frame)
  return (
    <div className="rc-kit">
      <WeaponCells base={base} slot={slot} equipped={equipped} />
      <GrenadeCell base={base} inv={inv} filmIndex={filmIndex} />
      <EquipmentCell base={base} slot={slot} active={equipment} />
      <ObjectiveCell kind={objective} t={t} />
    </div>
  )
}
