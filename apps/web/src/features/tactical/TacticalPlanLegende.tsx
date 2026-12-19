/**
 * TacticalPlanLegende — la légende de la chaleur au bord droit du plan, indépendante du fond : la rampe peinte en hauteur fixe, la borne
 * haute et l'unité en haut, la borne basse en bas. Sans lecture à décrire, la rampe atténuée et l'unité seules.
 */
import { RAMPE_HAUTEUR_PX } from './cockpit.logic'
import type { TacticalText } from './i18n'
import { rampeVerticale, type BornesDeLegende } from './plan.logic'

export function RampeVerticale({
  t,
  legende,
  ramp,
  unite,
  estompe,
}: {
  t: TacticalText
  legende: BornesDeLegende | null
  ramp: readonly string[]
  unite: string
  estompe: string
}) {
  return (
    <div
      className={`pointer-events-none absolute right-0 top-1/2 w-[82px] -translate-y-1/2 text-[11px] leading-[14px] tabular-nums text-muted-foreground${estompe}`}
      style={{ height: RAMPE_HAUTEUR_PX }}
      data-testid="tactical-plan-legend"
    >
      {legende ? (
        <span
          role="img"
          aria-label={t.planLegendLabel(legende.lo, legende.hi)}
          data-mode={legende.mode}
          className="absolute bottom-0 left-0 top-0 w-2 rounded-full"
          style={{ background: rampeVerticale(ramp) }}
        />
      ) : (
        <span className="absolute bottom-0 left-0 top-0 w-2 rounded-full opacity-35" style={{ background: rampeVerticale(ramp) }} />
      )}
      <span className="absolute left-3.5 right-0 top-0">
        {legende && <b className="block font-medium text-foreground">{legende.hiNombre}</b>}
        {unite}
      </span>
      <span className="absolute bottom-0 left-3.5 right-0">
        <b className="block font-medium text-foreground">{legende ? legende.lo : '—'}</b>
      </span>
    </div>
  )
}
