/**
 * SpartanFigure — la silhouette du Spartan de face, cinq zones teintées par la rampe des paliers de part
 * des touches (`zoneRamp.ts`). Tracés et ancres : `spartanShape.ts`, recopiés de la maquette validée.
 * Les deux bras forment une zone, les deux jambes aussi : même teinte, même infobulle, une seule épingle.
 *
 * Rendu seul : parts, textes et épingle viennent de la carte. Chaque zone est un bouton au clavier (Tab,
 * Entrée, Espace) ; son infobulle est l'enfant `<title>` de son groupe de tracés, que la couche d'infobulles de
 * l'application affiche. Les libellés (trois à filet, deux posés sur la zone) suivent la zone qu'ils nomment.
 * Sans lecture (`rows` nul) : zones au fond de carte, contour gris en pointillé, valeurs « — ».
 */
import { useId, useRef, type CSSProperties, type KeyboardEvent } from 'react'

import { tokenCssVar } from '@/lib/accessibility'
import { ZONE_VISOR_STOPS, zoneRampColor, zoneRampInk } from '@/lib/accessibility/zoneRamp'
import type { Locale } from '@/lib/i18n/locale'

import { hitZoneTip, hitZoneValue, type HitZoneRow } from './hitZones.logic'
import { HIT_ZONES_TEXT } from './hitZones.text'
import {
  FIGURE_AXIS_X,
  FIGURE_MARGIN,
  HIT_ZONE_GROUPS,
  LB,
  LEADER_X,
  ONZ,
  ORDER,
  SHAPE,
  VIEW_BOX,
  VIEW_SIZE,
  VISOR,
  ZONE_GROUP_MEMBERS,
  type HitZoneGroup,
} from './spartanShape'
import { useZonePaint } from './useZonePaint'

/** Décalage entre deux zones à l'apparition, en millisecondes. */
const STAGGER_MS = 45

export type FigureAnimation = 'enter' | 'swap'

export interface SpartanFigureProps {
  /** Les cinq zones lues, ou `null` quand elles sont inconnues. */
  rows: readonly HitZoneRow[] | null
  locale: Locale
  /** Variante du match : cadre de 170 px, sans libellés. */
  compact?: boolean
  /** Zone épinglée (clic) : son contour prend la couleur du texte. */
  pinned: HitZoneGroup | null
  onToggle: (key: HitZoneGroup) => void
  /** `enter` : apparition décalée des zones ; `swap` : fondu court au changement d'arme. */
  animation: FigureAnimation
  ariaLabel: string
  /** Clé du contenu (l'arme choisie) : la figure se remonte quand elle change, ce qui rejoue l'animation. */
  contentKey: string
}

/** Contour d'une zone : trait net de la couleur de la carte, pointillé gris sans lecture, couleur du texte si épinglée. */
function strokeClass(unknown: boolean, active: boolean): string {
  const dashed = unknown ? 'fill-card [stroke-dasharray:5_4]' : ''
  if (active) return `${dashed} stroke-foreground [stroke-width:2.4]`
  return unknown ? `${dashed} stroke-[var(--zone-unknown)] [stroke-width:1.5]` : 'stroke-card [stroke-width:2]'
}

function onActivate(event: KeyboardEvent, action: () => void): void {
  if (event.key !== 'Enter' && event.key !== ' ') return
  event.preventDefault()
  action()
}

type PathRefs = { current: Partial<Record<HitZoneGroup, SVGGElement | null>> }

interface ZonePathsProps {
  rows: readonly HitZoneRow[] | null
  locale: Locale
  pinned: HitZoneGroup | null
  onToggle: (key: HitZoneGroup) => void
  animation: FigureAnimation
  paths: PathRefs
  gradientId: string
}

/** Les cinq zones (un bouton par zone, ses tracés dedans : contour et teinte s'héritent du groupe) et la visière. */
function ZonePaths({ rows, locale, pinned, onToggle, animation, paths, gradientId }: ZonePathsProps) {
  const { palette, theme } = useZonePaint()
  const unknown = rows === null
  const zoneAnim = animation === 'enter' ? 'animate-zone-in' : 'animate-zone-swap'
  return (
    <>
      {ORDER.map((key, i) => {
        const row = rows?.find((r) => r.key === key)
        const tip = hitZoneTip(key, rows, locale)
        const active = pinned === key
        return (
          <g
            key={key}
            ref={(el) => {
              paths.current[key] = el
            }}
            role="button"
            tabIndex={0}
            aria-label={tip}
            aria-pressed={active}
            data-zone={key}
            data-share={row ? row.share.toFixed(4) : undefined}
            data-step={row ? row.step : undefined}
            data-pinned={active ? '' : undefined}
            className={`cursor-pointer outline-none transition-[fill] duration-300 [stroke-linejoin:round] [transform-box:fill-box] origin-center hover:stroke-foreground hover:[stroke-width:2.4] focus-visible:stroke-foreground focus-visible:[stroke-width:2.4] motion-reduce:animate-none motion-reduce:transition-none ${zoneAnim} ${strokeClass(unknown, active)}`}
            style={{
              animationDelay: animation === 'enter' ? `${i * STAGGER_MS}ms` : undefined,
              fill: row ? zoneRampColor(palette, theme, row.step) : undefined,
            }}
            onClick={() => onToggle(key)}
            onKeyDown={(e) => onActivate(e, () => onToggle(key))}
          >
            <title>{tip}</title>
            {ZONE_GROUP_MEMBERS[key].map((part) => (
              <path key={part} d={SHAPE[part]} data-zone-part={part} />
            ))}
          </g>
        )
      })}
      <path
        d={VISOR}
        data-visor=""
        className={`pointer-events-none ${unknown ? 'fill-none stroke-[var(--zone-unknown)] [stroke-dasharray:3_3]' : 'opacity-[.86]'}`}
        style={unknown ? undefined : { fill: `url(#${gradientId})` }}
      />
    </>
  )
}

interface LabelsProps {
  rows: readonly HitZoneRow[] | null
  locale: Locale
  margin: number
  pick: (key: HitZoneGroup) => void
}

/** Les trois libellés à filet, posés hors de la silhouette. */
function LeaderLabels({ rows, locale, margin, pick }: LabelsProps) {
  const t = HIT_ZONES_TEXT[locale]
  const unknown = rows === null
  return (
    <>
      {HIT_ZONE_GROUPS.filter((key) => LB[key]).map((key) => {
        const label = LB[key]!
        const right = label.s === 'R'
        const lx = right ? LEADER_X.R : LEADER_X.L
        const tx = right ? LEADER_X.R + 4 : LEADER_X.L - 4
        const ax = label.a[0] + margin
        const tip = hitZoneTip(key, rows, locale)
        return (
          <g key={key} data-zone-label={key} data-label-kind="leader" className="cursor-pointer" onClick={() => pick(key)}>
            <title>{tip}</title>
            <path d={`M${lx},${label.y + 1} L${ax},${label.a[1]}`} className="fill-none stroke-muted-foreground [stroke-width:1]" />
            <circle cx={ax} cy={label.a[1]} r={2.6} className={unknown ? 'fill-[var(--zone-unknown)]' : 'fill-foreground'} />
            <text x={tx} y={label.y - 4} textAnchor={right ? 'start' : 'end'} className="fill-muted-foreground text-[11.5px]">
              {t.zones[key]}
            </text>
            <text
              x={tx}
              y={label.y + 13}
              textAnchor={right ? 'start' : 'end'}
              className={`text-base font-bold ${unknown ? 'fill-muted-foreground' : 'fill-foreground'}`}
            >
              {hitZoneValue(key, rows, locale)}
            </text>
          </g>
        )
      })}
    </>
  )
}

/** Les deux libellés posés sur la zone qu'ils nomment, encre choisie selon le palier. */
function OnZoneLabels({ rows, locale, margin, pick }: LabelsProps) {
  const { palette, theme } = useZonePaint()
  const t = HIT_ZONES_TEXT[locale]
  return (
    <>
      {HIT_ZONE_GROUPS.filter((key) => ONZ[key]).map((key) => {
        const ys = ONZ[key]!
        const row = rows?.find((r) => r.key === key)
        const ink = row ? zoneRampInk(palette, theme, row.step) : undefined
        const x = FIGURE_AXIS_X + margin
        const value = hitZoneValue(key, rows, locale)
        return (
          <g key={key} data-zone-label={key} data-label-kind="on-zone" className="cursor-pointer text-[10px] font-medium" onClick={() => pick(key)}>
            <title>{hitZoneTip(key, rows, locale)}</title>
            {ys.length === 2 ? (
              <>
                <text x={x} y={ys[0]} textAnchor="middle" className="fill-muted-foreground" style={ink ? { fill: ink } : undefined}>
                  {t.zones[key]}
                </text>
                <text x={x} y={ys[1]} textAnchor="middle" className="fill-muted-foreground text-sm font-bold" style={ink ? { fill: ink } : undefined}>
                  {value}
                </text>
              </>
            ) : (
              <text x={x} y={ys[0]} textAnchor="middle" className="fill-muted-foreground" style={ink ? { fill: ink } : undefined}>
                {t.zones[key]} <tspan className="text-sm font-bold">{value}</tspan>
              </text>
            )}
          </g>
        )
      })}
    </>
  )
}

export function SpartanFigure({ rows, locale, compact = false, pinned, onToggle, animation, ariaLabel, contentKey }: SpartanFigureProps) {
  const gradientId = useId()
  const paths = useRef<Partial<Record<HitZoneGroup, SVGGElement | null>>>({})
  const unknown = rows === null
  const view = compact ? 'compact' : 'full'
  const [width, height] = VIEW_SIZE[view]
  const margin = compact ? 0 : FIGURE_MARGIN
  const pick = (key: HitZoneGroup) => {
    onToggle(key)
    paths.current[key]?.focus()
  }

  return (
    <div
      className={`mx-auto flex-none self-center ${compact ? 'my-1 aspect-[308/402] w-[170px]' : 'aspect-[500/402] w-[min(100%,476px)]'}`}
      data-testid="hit-zones-figure-box"
      data-compact={compact ? '' : undefined}
    >
      <svg
        role="group"
        aria-label={ariaLabel}
        viewBox={VIEW_BOX[view]}
        width={width}
        height={height}
        preserveAspectRatio="xMidYMid meet"
        className="block h-full w-full overflow-visible"
        style={{ '--zone-unknown': tokenCssVar('precision-unknown') } as CSSProperties}
        data-testid="hit-zones-figure"
        data-unknown={unknown ? '' : undefined}
      >
        <defs>
          <linearGradient id={gradientId} x1="0" y1="0" x2="0" y2="1">
            {ZONE_VISOR_STOPS.map((s) => (
              <stop key={s.offset} offset={s.offset} stopColor={s.color} />
            ))}
          </linearGradient>
        </defs>
        <g transform={`translate(${margin},0)`} key={contentKey}>
          <ZonePaths rows={rows} locale={locale} pinned={pinned} onToggle={onToggle} animation={animation} paths={paths} gradientId={gradientId} />
        </g>
        {!compact && (
          <g className={`motion-reduce:animate-none ${animation === 'enter' ? 'animate-zone-fade' : ''}`} data-testid="hit-zones-labels">
            <LeaderLabels rows={rows} locale={locale} margin={margin} pick={pick} />
            <OnZoneLabels rows={rows} locale={locale} margin={margin} pick={pick} />
          </g>
        )}
      </svg>
    </div>
  )
}
