/**
 * ReplayNowCases — LES CASES NOMMÉES DU BLOC « À L'INSTANT » : arme en main, arme en réserve, grenades, équipement et ses
 * charges. Des composants de rendu : `ReplayPlayerNow` leur donne les lectures (`playerNowReadings`), elles n'en font aucune.
 *
 * CHAQUE CASE A SA HAUTEUR (`COTES_BLOC_INSTANT`), pleine ou vide : une case sans contenu à lire reste en place, vide. L'arme en
 * main et le type de grenade prêt sont désignés (fond léger et contour du premier plan) ; l'arme en réserve et un type de
 * grenade rangé s'estompent ; une case à zéro charge reste, estompée. Une case désigne son contenu en toutes lettres (le nom de
 * l'objet, « en main » / « en réserve ») : rien ne demande de connaître les icônes.
 *
 * LES RÈGLES DES FICHES : une valeur non lue n'est PAS rendue (aucun zéro, aucun mot d'absence) ; une lecture ancienne PÂLIT et
 * dit son âge en infobulle, chaque groupe sur l'âge de SA lecture, posée sur ses propres éléments et jamais emboîtée (les
 * opacités se multiplieraient) ; un joueur éliminé éteint toutes ses cases d'un coup (la boîte les éteint), sans pâlir en plus.
 * Aucun littéral de couleur : les jetons du thème et l'encre du texte.
 */
import type { CSSProperties, ReactNode } from 'react'

import { WeaponIcon } from '@/components/ui/WeaponIcon'

import type { ReadingAges } from '../hooks/useCardScene'
import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import { COTES_BLOC_INSTANT as C } from '../model/cotesBlocInstant'
import { grenadeBoxHint } from '../model/inventoryReading'
import {
  readingAgeTitle,
  type NowAbility,
  type NowGrenade,
  type NowWeapon,
  type PlayerNowReadings,
} from '../model/playerNowReadings'
import { grenadeSlots } from '../model/playerNowFrame'
import { MIRROR_STYLE } from '../model/weaponFullIcon'
import { freshness, READING_FADE } from '../../../lib/replay/replayLogic'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'

type ReplayText = (typeof REPLAY_TEXT)[ReplayLocale]

/** Ce que les cases partagent : le document, les textes, les âges de lecture et la lecture de l'inventaire. */
export interface CasesCtx {
  doc: ReplayDocumentReady
  t: ReplayText
  ages: ReadingAges
  read: PlayerNowReadings
  /** Joueur éliminé : rien ne pâlit avec l'âge, la boîte a déjà éteint les cases. */
  eteinte: boolean
}

/** L'opacité d'une lecture selon son âge ; sans âge (rien de lu) ou joueur éliminé, pleine. */
function fade(ctx: CasesCtx, age: number | null): number {
  return ctx.eteinte || age === null ? 1 : freshness(age, ctx.ages.readingFull, READING_FADE)
}

const CASE_CLASS = 'relative min-w-0 overflow-hidden border'

/** Le cadre d'une case : le bord et le fond légers, ou, désignée, le fond et le contour du premier plan. */
function caseStyle(height: number, designated: boolean): CSSProperties {
  const D = C.cases
  return {
    height,
    borderRadius: D.rayonPx,
    padding: `${D.margeVerticalePx}px ${D.margeLateralePx}px`,
    borderColor: designated ? `color-mix(in srgb, var(--foreground) ${D.designeeContourPct}%, var(--border))` : 'var(--border)',
    background: designated
      ? `color-mix(in srgb, var(--foreground) ${D.designeeFondPct}%, transparent)`
      : `color-mix(in srgb, var(--foreground) ${D.reposFondPct}%, transparent)`,
  }
}

/** Une case sans contenu à lire : elle garde sa place et sa hauteur. */
function EmptyCase({ height, kind }: { height: number; kind: string }) {
  return <div aria-hidden data-now-case={kind} data-now-case-empty="" className={CASE_CLASS} style={caseStyle(height, false)} />
}

/** Les munitions d'une arme : le compte et sa réserve, ou la charge restante ; « pleines » ne s'écrit qu'en infobulle. */
function ammoParts(w: NowWeapon): { value: string; reserve: string } | null {
  if (!w.ammo || w.ammo.kind === 'full') return null
  if (w.ammo.kind === 'charge') return { value: `${w.ammo.pct} %`, reserve: '' }
  return { value: `${w.ammo.mag}`, reserve: w.ammo.res === undefined ? '' : `/${w.ammo.res}` }
}

/** L'infobulle d'une arme : son nom, sa dotation de naissance et l'âge de la lecture, puis l'âge de celle des munitions. */
function weaponTitle(w: NowWeapon, ctx: CasesCtx): string | undefined {
  const { doc, t, read } = ctx
  const weapons =
    read.weaponsAge === null
      ? null
      : [read.weaponsBirth ? t.loadoutBirth : null, readingAgeTitle(t.loadoutAge, t.loadoutAhead, read.weaponsAge, doc)]
          .filter((p): p is string => !!p)
          .join(' · ')
  const ammo = [
    w.ammo?.kind === 'full' ? t.ammoFullLabel : null,
    read.ammoAge === null ? null : readingAgeTitle(t.inventoryAge, t.inventoryAhead, read.ammoAge, doc),
  ]
    .filter((p): p is string => !!p)
    .join(' · ')
  return [w.name, weapons, ammo].filter((p) => !!p).join(' · ') || undefined
}

/** La barre de chargeur : une piste du thème et une part de l'encre du premier plan. */
function MagazineBar({ pct }: { pct: number }) {
  return (
    <div className="h-full overflow-hidden rounded-[2px]" style={{ background: `color-mix(in srgb, var(--foreground) ${C.cases.pistePct}%, transparent)` }}>
      <i className="block h-full rounded-[2px] bg-foreground/75" style={{ width: `${Math.max(0, Math.min(100, pct))}%` }} />
    </div>
  )
}

/** Une arme : son nom et sa mention (« en main » / « en réserve »), sa vignette et ses munitions, la barre de charge. */
export function WeaponCase({ w, ctx }: { w: NowWeapon; ctx: CasesCtx }) {
  const { t, read } = ctx
  const A = C.arme
  const ammo = ammoParts(w)
  const hand = w.place === 'hand'
  const stowed = w.place === 'stowed'
  const place = hand ? t.playerInstant.weaponInHand : stowed ? t.playerInstant.weaponStowed : null
  const rest = stowed ? C.cases.reserveOpacite : 1
  const weaponsOpacity = fade(ctx, read.weaponsAge) * rest
  return (
    <div
      data-now-case="weapon"
      data-now-place={w.place ?? undefined}
      title={weaponTitle(w, ctx)}
      className={`${CASE_CLASS} flex flex-col justify-between`}
      style={caseStyle(A.hauteurPx, hand)}
    >
      <div className="flex items-baseline justify-between" style={{ gap: C.cases.ecartPx }}>
        <span className="min-w-0 truncate" style={{ fontSize: C.cases.nomPx, opacity: weaponsOpacity }}>
          {w.name}
        </span>
        {place && (
          <small className="shrink-0 text-muted-foreground" style={{ fontSize: C.cases.mentionPx, opacity: weaponsOpacity }}>
            {place}
          </small>
        )}
      </div>
      <div className="flex items-center justify-between" style={{ gap: C.cases.ecartPx }}>
        {w.icon ? (
          <span className="inline-flex" style={{ opacity: weaponsOpacity }}>
            <WeaponIcon
              imageUrl={w.icon.url}
              tinted={w.icon.tinted}
              label={w.name}
              width={A.iconeW}
              height={A.iconeH}
              style={w.icon.mirrored ? MIRROR_STYLE : undefined}
            />
          </span>
        ) : (
          <span />
        )}
        {ammo && (
          <span className="shrink-0 font-mono font-semibold tabular-nums" style={{ fontSize: A.munitionsPx, opacity: fade(ctx, read.ammoAge) * rest }}>
            {ammo.value}
            {ammo.reserve && (
              <small className="font-medium text-muted-foreground" style={{ fontSize: A.reservePx }}>
                {ammo.reserve}
              </small>
            )}
          </span>
        )}
      </div>
      <div style={{ height: A.barrePx, opacity: fade(ctx, read.ammoAge) * rest }}>
        {w.ammo?.kind === 'charge' && <MagazineBar pct={w.ammo.pct} />}
      </div>
    </div>
  )
}

/** La tête d'une case d'objet : sa vignette, puis ce que la case dit à droite (le stock, les charges). */
function ObjectTop({ icon, label, children }: { icon: { url: string; tinted: boolean } | null; label: string; children: ReactNode }) {
  const O = C.objet
  return (
    <div className="flex items-center" style={{ gap: C.cases.ecartPx }}>
      {icon && <WeaponIcon imageUrl={icon.url} tinted={icon.tinted} label={label} width={O.iconePx} height={O.iconePx} />}
      {children}
    </div>
  )
}

/** Un type de grenade : sa vignette, son stock (`×n`) et son nom ; le type prêt est désigné, un type rangé s'estompe. */
export function GrenadeCase({ g, ctx }: { g: NowGrenade; ctx: CasesCtx }) {
  const { doc, t, read } = ctx
  const O = C.objet
  const title = read.grenadeBox ? grenadeBoxHint(t, read.grenadeBox, read.grenades, doc) : undefined
  return (
    <div
      data-now-case="grenade"
      data-now-ready={g.stowed ? undefined : 'true'}
      title={title}
      className={`${CASE_CLASS} flex flex-col justify-between ${g.stowed ? 'text-muted-foreground' : ''}`}
      style={{ ...caseStyle(O.hauteurPx, !g.stowed), opacity: fade(ctx, read.grenadesAge) }}
    >
      <ObjectTop icon={g.icon} label={g.name}>
        <span className="font-mono font-semibold tabular-nums" style={{ fontSize: O.stockPx }}>{`×${g.count}`}</span>
      </ObjectTop>
      <span className="truncate" style={{ fontSize: C.cases.nomPx }}>
        {g.name}
      </span>
    </div>
  )
}

/** Les pastilles de charge : une par charge lue, jamais plus que le plafond d'affichage (le document ne dit pas combien font un plein). */
function Pips({ n }: { n: number }) {
  const O = C.objet
  return (
    <span aria-hidden data-now-pips="" className="ml-auto flex" style={{ gap: O.pastilleEcartPx }}>
      {Array.from({ length: Math.min(n, O.pastillesMax) }, (_, i) => (
        <i key={i} className="block rounded-full bg-foreground/85" style={{ width: O.pastillePx, height: O.pastillePx }} />
      ))}
    </span>
  )
}

/** L'équipement porté : sa vignette, ses charges en pastilles, son nom ; un équipement sans charge est estompé. */
export function EquipmentCase({ a, ctx }: { a: NowAbility; ctx: CasesCtx }) {
  const { doc, t } = ctx
  const O = C.objet
  const count = a.charges?.kind === 'count' ? a.charges.charges : null
  const title = [
    `${t.abilityLabel} — ${a.name}`,
    count === null ? null : t.playerInstant.equipmentCharges(count),
    readingAgeTitle(t.abilityAge, t.abilityAhead, a.age, doc),
    a.charges?.kind === 'full' ? t.abilityChargesFullHint : null,
  ]
    .filter((p): p is string => !!p)
    .join(' · ')
  const none = count === 0
  return (
    <div
      data-now-case="equipment"
      title={title}
      className={`${CASE_CLASS} flex flex-col justify-between`}
      style={{ ...caseStyle(O.hauteurPx, !none), opacity: fade(ctx, a.age) * (none ? C.cases.equipementVideOpacite : 1) }}
    >
      <ObjectTop icon={a.icon} label={a.name}>
        {count !== null && <Pips n={count} />}
      </ObjectTop>
      <span className="truncate" style={{ fontSize: C.cases.nomPx }}>
        {a.name}
      </span>
    </div>
  )
}

/** Les deux cases d'arme (l'arme en main d'abord) : une case vide tient la place d'une arme non lue. */
export function WeaponCases({ ctx }: { ctx: CasesCtx }) {
  return (
    <>
      {[0, 1].map((k) => {
        const w = ctx.read.weapons[k]
        return w ? <WeaponCase key={`${w.id}-${k}`} w={w} ctx={ctx} /> : <EmptyCase key={`vide-${k}`} height={C.arme.hauteurPx} kind="weapon" />
      })}
    </>
  )
}

/** Les cases de grenade, puis celle de l'équipement : la rangée garde sa forme d'un instant à l'autre. */
export function ObjectCases({ ctx }: { ctx: CasesCtx }) {
  const { grenades, ability } = ctx.read
  return (
    <>
      {Array.from({ length: grenadeSlots(ctx.read) }, (_, k) => {
        const g = grenades[k]
        return g ? <GrenadeCase key={g.rank} g={g} ctx={ctx} /> : <EmptyCase key={`vide-${k}`} height={C.objet.hauteurPx} kind="grenade" />
      })}
      {ability ? <EquipmentCase a={ability} ctx={ctx} /> : <EmptyCase height={C.objet.hauteurPx} kind="equipment" />}
    </>
  )
}
