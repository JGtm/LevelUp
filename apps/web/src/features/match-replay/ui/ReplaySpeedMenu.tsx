/**
 * ReplaySpeedMenu — LA VITESSE EN MENU (demande utilisateur du 2026-08-27 : « la vitesse en
 * menu déroulant plutôt que 4 boutons »). Quatre boutons côte à côte occupaient la place de
 * quatre commandes pour un seul réglage, et trois des quatre étaient toujours inutiles.
 *
 * LE DÉCLENCHEUR MONTRE LA VALEUR COURANTE (« 1× »), pas une étiquette muette : c'est ce qui
 * remplace l'information que les quatre boutons donnaient d'un coup d'œil. Le menu ne se rend
 * qu'ouvert ; fermé, il ne coûte rien.
 *
 * LES MÊMES VALEURS ET LA MÊME PERSISTANCE qu'avant (`SPEED_MULTIPLIERS`, useReplaySettings) —
 * aucun réglage n'est réinventé ici. La note « son coupé » ne redéfinit pas non plus la borne :
 * elle INTERROGE `soundPlaysAtSpeed`, la fonction qui décide réellement du silence dans le
 * lecteur (replaySoundCursor.ts). Une constante locale de plus aurait été la troisième copie
 * de la même règle — et celle qui se serait tue le jour où la borne bouge.
 */
import { useState } from 'react'

import { useDismissable } from '@/lib/hooks/useDismissable'
import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import { soundPlaysAtSpeed } from '../sound/replaySoundCursor'
import { SPEED_MULTIPLIERS } from '../settings/useReplaySettings'
import { COMPACT_BUTTON_CLASS, COMPACT_BUTTON_WIDENABLE } from './compactButton'
import { formatNumber } from '@/lib/formatters/number'

interface ReplaySpeedMenuProps {
  speed: number
  onSetSpeed: (speed: number) => void
  locale: ReplayLocale
  /** Le format de la barre d'une ligne : la valeur seule, dans un bouton sans bordure ni fond au repos (pas de chevron). */
  compact?: boolean
}

export function ReplaySpeedMenu({ speed, onSetSpeed, locale, compact = false }: ReplaySpeedMenuProps) {
  const t = REPLAY_TEXT[locale]
  const [open, setOpen] = useState(false)

  // Mêmes sorties que le tiroir de réglages : Échap et clic dehors (`pointerdown`, pas
  // `click` — le menu part au geste, pas au relâché).
  const wrapRef = useDismissable(open, () => setOpen(false), { outside: 'pointerdown' })

  return (
    <div ref={wrapRef} className="relative">
      <button
        type="button"
        onClick={() => setOpen((v) => !v)}
        aria-expanded={open}
        aria-label={t.speed}
        title={t.speed}
        style={compact ? COMPACT_BUTTON_WIDENABLE : undefined}
        className={
          compact
            ? `${COMPACT_BUTTON_CLASS} cursor-pointer text-[12.5px] font-medium tabular-nums`
            : 'inline-flex h-8 cursor-pointer items-center gap-1.5 rounded-full border border-input px-3 text-[12.5px] font-medium tabular-nums transition-colors hover:bg-accent'
        }
      >
        {fmt(speed, locale)}
        {!compact && <ChevronGlyph />}
      </button>
      {open && (
        <div
          role="group"
          aria-label={t.speed}
          // UNE COUCHE QU'ÉCHAP FERME AVANT LE MODE PLEIN ÉCRAN (cf. useReplayFullscreen).
          data-replay-escape-layer=""
          className="absolute bottom-[calc(100%+6px)] right-0 z-20 flex min-w-[110px] flex-col rounded-lg border border-border bg-popover p-1 shadow-xl"
        >
          {SPEED_MULTIPLIERS.map((m) => (
            <button
              key={m}
              type="button"
              onClick={() => {
                onSetSpeed(m)
                setOpen(false)
              }}
              aria-pressed={speed === m}
              className={`flex h-7 cursor-pointer items-center gap-1.5 rounded px-2 text-left text-[12.5px] tabular-nums transition-colors ${
                speed === m ? 'bg-accent text-accent-foreground' : 'hover:bg-accent'
              }`}
            >
              {fmt(m, locale)}
              {m === 1 && <span className="text-[11px] text-muted-foreground">{t.speedNormal}</span>}
              {!soundPlaysAtSpeed(m) && (
                <span className="text-[10px] text-muted-foreground">{t.speedMuted}</span>
              )}
            </button>
          ))}
        </div>
      )}
    </div>
  )
}

/** Une décimale seulement si la vitesse n'est pas entière : 0.5× et 1.5× la gardent, 1×/2×/4× non. */
function fmt(m: number, locale: ReplayLocale): string {
  return Number.isInteger(m) ? `${m}×` : `${formatNumber(m, locale, 1)}×`
}

/** Chevron du déclencheur. Décoratif. */
function ChevronGlyph() {
  return (
    <svg
      viewBox="0 0 16 16"
      className="h-2.5 w-2.5"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d="M4 6.5 8 10.5 12 6.5" />
    </svg>
  )
}
