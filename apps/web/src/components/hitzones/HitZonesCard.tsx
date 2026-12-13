/**
 * HitZonesCard — la carte « Zones touchées » : la silhouette du Spartan, ses libellés, la part « sans zone »,
 * la zone épinglée et la légende des paliers. Deux variantes : la carte pleine (Synthèse) et la carte compacte
 * du match (figure de 170 px sans libellés, sept zones listées dessous).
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
import { HIT_ZONES_TEXT } from './hitZones.text'
import type { PrecisionZones } from './hitZones.types'
import { SpartanFigure } from './SpartanFigure'
import { HIT_ZONE_KEYS, type HitZoneKey } from './spartanShape'
import { useZonePaint } from './useZonePaint'

/** Clé de « Toutes armes » dans la liste et dans `selectedKey`. */
export const ALL_WEAPONS_KEY = ''

export interface HitZonesWeaponOption {
  key: string
  label: string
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
  pin: HitZoneKey | null
}

export function HitZonesCard(props: HitZonesCardProps) {
  if (props.zones.state === 'unavailable') return null
  return <HitZonesCardBody {...props} />
}

function HitZonesCardBody({ zones, weapons, selectedKey, onSelectWeapon, compact = false, playerName }: HitZonesCardProps) {
  const locale = useAppShellStore((s) => s.locale)
  const { palette, theme } = useZonePaint()
  const t = HIT_ZONES_TEXT[locale]
  // Changer d'arme retire l'épingle et passe du fondu décalé à l'apparition courte (état dérivé pendant le rendu).
  const [state, setState] = useState<CardState>({ key: selectedKey, swapped: false, pin: null })
  const current = state.key === selectedKey ? state : { key: selectedKey, swapped: true, pin: null }
  if (current !== state) setState(current)

  const rows = hitZoneRows(zones)
  const none = hitZoneNone(zones)
  const known = zonesAreKnown(zones)
  const options: HitZonesWeaponOption[] = [{ key: ALL_WEAPONS_KEY, label: t.allWeapons }, ...weapons]
  const weaponLabel = options.find((o) => o.key === selectedKey)?.label ?? t.allWeapons
  const toggle = (key: HitZoneKey) => setState({ ...current, pin: nextPin(current.pin, key) })

  const context = compact && playerName ? compactContext(playerName, weaponLabel) : hitZonesContext(zones, locale)
  const trailing = (
    <span className="flex min-w-0 flex-1 flex-wrap items-center gap-2">
      {!compact && onSelectWeapon && (
        <Select
          aria-label={t.weaponList}
          value={selectedKey}
          className="h-9 w-auto font-normal"
          onChange={(e) => onSelectWeapon(e.target.value)}
        >
          {options.map((o) => (
            <option key={o.key} value={o.key}>
              {o.label}
            </option>
          ))}
        </Select>
      )}
      <span className="ms-auto text-[13px] font-normal text-muted-foreground" data-testid="hit-zones-context">
        {context}
      </span>
    </span>
  )

  return (
    <SectionCard title={t.title} label={t.title} titleAdornment={titleWithInfo(t.info, { trailing })}>
      <div
        className="flex flex-1 flex-col px-4 pb-3 pt-3"
        data-testid="hit-zones-card"
        data-compact={compact ? '' : undefined}
        data-known={known ? '' : undefined}
      >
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
        {known && compact && (
          <ul className="mt-2 grid grid-cols-2 gap-x-3.5 gap-y-0.5 text-[13px] @max-[35rem]/page:grid-cols-4" data-testid="hit-zones-list">
            {HIT_ZONE_KEYS.map((key) => {
              const row = rows?.find((r) => r.key === key)
              return (
                <li key={key} className="flex justify-between gap-1.5 text-muted-foreground" data-zone-li={key} title={hitZoneTip(key, rows, locale)}>
                  <span>{t.zones[key]}</span>
                  <b className="font-semibold tabular-nums text-foreground">{row ? formatPct(row.share, locale) : ''}</b>
                </li>
              )
            })}
          </ul>
        )}
        {!compact && (
          <>
            <p className="mt-0.5 text-center text-xs text-muted-foreground">{t.frontCaption}</p>
            <p className="mt-1.5 min-h-6 whitespace-pre-line text-center text-[13px]" aria-live="polite" data-testid="hit-zones-pinned">
              {current.pin ? hitZoneTip(current.pin, rows, locale) : ''}
            </p>
          </>
        )}
        {known && !compact && (
          <div
            className="mt-auto flex flex-wrap items-center justify-center gap-x-[18px] gap-y-1.5 border-t border-border pt-2.5 text-[13px] text-muted-foreground"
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
        )}
      </div>
    </SectionCard>
  )
}
