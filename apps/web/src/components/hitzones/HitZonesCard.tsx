/**
 * HitZonesCard — la carte « Zones touchées » : la silhouette du Spartan, ses libellés, la part « sans zone »,
 * la zone épinglée et la légende des paliers. Deux variantes : la carte pleine (Synthèse) et la carte compacte
 * du match (figure de 170 px sans libellés, cinq zones listées dessous).
 *
 * Contrôlée par la page : elle lui passe les zones de la ligne choisie, la liste des armes et l'arme choisie
 * (`''` = « Toutes armes »). Le choix d'une arme (liste ou ligne du bloc « Précision ») change `selectedKey` ;
 * la carte retire alors l'épingle et rejoue un fondu court. Un titre sans zones (`unavailable`) n'a pas de carte.
 */
import { useState } from 'react'

import { SectionCard } from '@/components/ui/section-card'
import { Select } from '@/components/ui/select'
import { titleWithInfo } from '@/components/ui/title-with-info'
import { zoneRampColor } from '@/lib/accessibility/zoneRamp'
import type { Locale } from '@/lib/i18n/locale'
import { useAppShellStore } from '@/stores/appShellStore'

import {
  compactContext,
  formatCount,
  hitZoneNone,
  hitZoneNoneTip,
  hitZoneRows,
  hitZoneTip,
  hitZonesContext,
  formatPct,
  nextPin,
  stepLabels,
  zonesAreKnown,
} from './hitZones.logic'
import { HIT_ZONES_TEXT, type HitZonesText } from './hitZones.text'
import type { PrecisionZones } from './hitZones.types'
import { SpartanFigure } from './SpartanFigure'
import { HIT_ZONE_GROUPS, type HitZoneGroup } from './spartanShape'
import { useZonePaint, type ZonePaint } from './useZonePaint'

/** Clé de « Toutes armes » dans la liste et dans `selectedKey`. */
export const ALL_WEAPONS_KEY = ''

/** Retrait d'une entrée de liste : des espaces insécables, seuls gardés dans une `<option>`. */
const OPTION_INDENT = '\u00a0\u00a0\u00a0'

export interface HitZonesWeaponOption {
  key: string
  label: string
  /** Entrée en retrait dans la liste : une arme sous son rôle. */
  indent?: boolean
}

export interface HitZonesCardProps {
  zones: PrecisionZones
  /** Les armes du bloc ; « Toutes armes » est ajoutée en tête par la carte. */
  weapons: readonly HitZonesWeaponOption[]
  selectedKey: string
  /** Absent : la carte n'a pas de liste « Arme » (variante compacte). */
  onSelectWeapon?: (key: string) => void
  compact?: boolean
  /** Variante compacte : joueur nommé dans le contexte (« <joueur> · <arme> »). */
  playerName?: string
}

interface CardState {
  key: string
  swapped: boolean
  pin: HitZoneGroup | null
}

export function HitZonesCard(props: HitZonesCardProps) {
  if (props.zones.state === 'unavailable') return null
  return <HitZonesCardBody {...props} />
}

/** Changer d'arme retire l'épingle et passe du fondu décalé à l'apparition courte (état dérivé pendant le rendu). */
function useCardState(selectedKey: string) {
  const [state, setState] = useState<CardState>({ key: selectedKey, swapped: false, pin: null })
  const current = state.key === selectedKey ? state : { key: selectedKey, swapped: true, pin: null }
  if (current !== state) setState(current)
  const toggle = (key: HitZoneGroup) => setState({ ...current, pin: nextPin(current.pin, key) })
  return { current, toggle }
}

interface TrailingProps {
  t: HitZonesText
  options: readonly HitZonesWeaponOption[]
  selectedKey: string
  onSelectWeapon?: (key: string) => void
  compact: boolean
  context: string
}

/** Fin du titre : liste « Arme » (carte pleine) et contexte de la carte. */
function CardTrailing({ t, options, selectedKey, onSelectWeapon, compact, context }: TrailingProps) {
  return (
    <span className="flex min-w-0 flex-1 flex-wrap items-center gap-2">
      {!compact && onSelectWeapon && (
        // Le cadre donne à la liste la largeur de son contenu (`Select` prend sinon toute la ligne).
        <span className="flex min-w-0 max-w-full items-center">
          <Select
            aria-label={t.weaponList}
            value={selectedKey}
            className="w-auto font-normal"
            onChange={(e) => onSelectWeapon(e.target.value)}
          >
            {options.map((o) => (
              <option key={o.key} value={o.key}>
                {o.indent ? `${OPTION_INDENT}${o.label}` : o.label}
              </option>
            ))}
          </Select>
        </span>
      )}
      <span className="ms-auto text-[13px] font-normal text-muted-foreground" data-testid="hit-zones-context">
        {context}
      </span>
    </span>
  )
}

interface ZoneRowsProps {
  t: HitZonesText
  locale: Locale
  rows: ReturnType<typeof hitZoneRows>
}

/** Variante compacte : les cinq zones listées sous la figure. */
function CompactZoneList({ t, locale, rows }: ZoneRowsProps) {
  return (
    <ul className="mt-2 grid grid-cols-2 gap-x-3.5 gap-y-0.5 text-[13px] @max-[35rem]/page:grid-cols-4" data-testid="hit-zones-list">
      {HIT_ZONE_GROUPS.map((key) => {
        const row = rows?.find((r) => r.key === key)
        return (
          <li key={key} className="flex justify-between gap-1.5 text-muted-foreground" data-zone-li={key} title={hitZoneTip(key, rows, locale)}>
            <span>{t.zones[key]}</span>
            <b className="font-semibold tabular-nums text-foreground">{row ? formatPct(row.share, locale) : ''}</b>
          </li>
        )
      })}
    </ul>
  )
}

interface LegendProps {
  t: HitZonesText
  locale: Locale
  palette: ZonePaint['palette']
  theme: ZonePaint['theme']
}

/** Carte pleine : légende des paliers de la rampe. */
function RampLegend({ t, locale, palette, theme }: LegendProps) {
  return (
    <div
      className="flex flex-wrap items-center justify-center gap-x-[18px] gap-y-1.5 border-t border-border pt-2.5 text-[13px] text-muted-foreground"
      data-testid="hit-zones-legend"
    >
      <span>{t.rampLabel}</span>
      <span className="inline-flex flex-wrap items-center justify-center gap-x-2.5 gap-y-1">
        {stepLabels(locale).map((label, step) => (
          <span key={label} className="inline-flex items-center gap-1" data-step={step}>
            <i
              aria-hidden="true"
              className="inline-block size-3 rounded-[3px]"
              style={{ backgroundColor: zoneRampColor(palette, theme, step as 0 | 1 | 2 | 3 | 4) }}
            />
            {label}
          </span>
        ))}
      </span>
    </div>
  )
}

interface NotesProps {
  t: HitZonesText
  locale: Locale
  known: boolean
  none: ReturnType<typeof hitZoneNone>
}

/** Messages sous la figure : zones inconnues, part « sans zone ». */
function CardNotes({ t, locale, known, none }: NotesProps) {
  return (
    <>
      {!known && (
        <p
          className="mx-auto mt-2 max-w-[34ch] rounded-lg border border-dashed border-border px-3 py-2.5 text-center text-sm text-muted-foreground"
          data-testid="hit-zones-unknown"
        >
          {t.unknownMessage}
        </p>
      )}
      {none && (
        <p className="mt-1.5 text-center text-[13px] text-muted-foreground" title={hitZoneNoneTip(none, locale)} data-testid="hit-zones-none">
          {t.noneLabel} <b className="font-semibold text-foreground">{formatPct(none.share, locale)}</b> ({formatCount(none.hits, locale)})
        </p>
      )}
    </>
  )
}

function HitZonesCardBody({
  zones,
  weapons,
  selectedKey,
  onSelectWeapon,
  compact = false,
  playerName,
}: HitZonesCardProps) {
  const locale = useAppShellStore((s) => s.locale)
  const { palette, theme } = useZonePaint()
  const t = HIT_ZONES_TEXT[locale]
  const { current, toggle } = useCardState(selectedKey)

  const rows = hitZoneRows(zones)
  const none = hitZoneNone(zones)
  const known = zonesAreKnown(zones)
  const options: HitZonesWeaponOption[] = [{ key: ALL_WEAPONS_KEY, label: t.allWeapons }, ...weapons]
  const weaponLabel = options.find((o) => o.key === selectedKey)?.label ?? t.allWeapons

  const context = compact && playerName ? compactContext(playerName, weaponLabel) : hitZonesContext(zones, locale)
  const trailing = <CardTrailing t={t} options={options} selectedKey={selectedKey} onSelectWeapon={onSelectWeapon} compact={compact} context={context} />

  return (
    <SectionCard title={t.title} label={t.title} titleAdornment={titleWithInfo(t.info, { trailing })}>
      <div
        className="flex flex-1 flex-col px-4 pb-3 pt-3"
        data-testid="hit-zones-card"
        data-compact={compact ? '' : undefined}
        data-known={known ? '' : undefined}
      >
        {/* La figure et ses textes au milieu de la hauteur que le bloc voisin donne à la carte. */}
        <div className="flex flex-1 flex-col justify-center" data-testid="hit-zones-center">
          <SpartanFigure
            rows={rows}
            locale={locale}
            compact={compact}
            pinned={current.pin}
            onToggle={toggle}
            animation={current.swapped ? 'swap' : 'enter'}
            contentKey={selectedKey}
            ariaLabel={t.figureAria(weaponLabel)}
          />
          <CardNotes t={t} locale={locale} known={known} none={none} />
          {known && compact && <CompactZoneList t={t} locale={locale} rows={rows} />}
          {/* Carte compacte : la ligne ne prend de place que zone épinglée (la liste des cinq zones dit déjà les parts). */}
          <p
            className={`whitespace-pre-line text-center text-[13px] ${compact ? (current.pin ? 'mt-1.5' : '') : 'mt-1.5 min-h-6'}`}
            aria-live="polite"
            data-testid="hit-zones-pinned"
          >
            {current.pin ? hitZoneTip(current.pin, rows, locale) : ''}
          </p>
        </div>
        {known && !compact && <RampLegend t={t} locale={locale} palette={palette} theme={theme} />}
      </div>
    </SectionCard>
  )
}
