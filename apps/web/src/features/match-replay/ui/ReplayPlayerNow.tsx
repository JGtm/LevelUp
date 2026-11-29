/**
 * ReplayPlayerNow — LE BLOC « À L'INSTANT » DE LA FICHE D'UN JOUEUR : ce qu'il est et porte à l'image lue, vivant ou mort,
 * dans une boîte qui ne change JAMAIS de taille.
 *
 * DE HAUT EN BAS : le titre et l'instant lu ; la zone des deux jauges (bouclier puis santé : libellé, piste, valeur en
 * pour-cent du plein) ; deux cases d'arme (en main, en réserve) ; une rangée de cases de grenade puis d'équipement et ses
 * charges (`ReplayNowCases`). C'est ici que vit le PAQUETAGE COMPLET du joueur.
 *
 * LA BOÎTE A L'HABIT DES FICHES DE JOUEUR : elle porte la classe `rc` de la fiche et les classes d'état que `playerCardReadings`
 * calcule (`fx.stateClasses` : mort, surbouclier, champ de réparation, camouflage, écran, recharge), donc le même fond, la même
 * bordure et les mêmes effets (`styles/replay-card.css`) ; ses couches d'effets sont celles de la fiche (`CardFxBackdrop`,
 * `CardFxRings` : éclat de mort et de réapparition, halo du coup reçu, contours de zone). Les barres sont celles de la fiche
 * (`Bar` de `ReplayCardBars`) : trace des dégâts, couche dorée du surbouclier, flash du bris et pulsation de la recharge, lus
 * par `vitalityEventsAt`, sans lecture de plus ici. Seule la mise en page change : la boîte retire à la classe `rc` sa grille et
 * sa hauteur, et chaque barre est rangée avec son libellé et sa valeur.
 *
 * UN JOUEUR ÉLIMINÉ (ou parti) ne perd aucune case : elles s'ÉTEIGNENT (estompées, en gris) et montrent ce qu'il portait à sa
 * mort (`lastLifeEndFrame`) ; le décompte de réapparition prend la place des barres, dans la même zone fixe. La boîte
 * ne change pas de taille. Un joueur qui n'a pas encore eu de vie n'a pas de case : rien n'est inventé.
 *
 * LE BLOC NE CALCULE RIEN : `model/playerNowReadings.ts` relit, par les fonctions de la fiche de la colonne, l'état à
 * l'image donnée ; ce composant rend ce qu'on lui dit. Aucun littéral de couleur — les rôles passent par les jetons du thème.
 * Les cotes sont `COTES_BLOC_INSTANT`.
 */
import { useCardScene, type ReadingAges } from '../hooks/useCardScene'
import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import { COTES_BLOC_INSTANT as C } from '../model/cotesBlocInstant'
import type { CardFx } from '../model/playerCardFx'
import { playerCardReadings } from '../model/playerCardReadings'
import { grenadeSlots, lastLifeEndFrame } from '../model/playerNowFrame'
import { playerNowReadings, type NowGauge, type PlayerNowReadings } from '../model/playerNowReadings'
import { respawnText } from '../model/rosterRowReadings'
import { freshness, READING_FADE } from '../../../lib/replay/replayLogic'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import type { ReplayPlayer } from '../../../lib/replay/rosterLogic'
import type { PlayerState } from '../../../lib/replay/playerState'
import { Bar } from './ReplayCardBars'
import { CardFxBackdrop, CardFxRings } from './ReplayCardFx'
import type { StyleAvecVariables } from './ficheVars'
import { FicheSection } from './fiche/ficheParts'
import { ObjectCases, WeaponCases, type CasesCtx } from './ReplayNowCases'

export interface ReplayPlayerNowProps {
  player: ReplayPlayer
  /** Le lobby du match : la scène des effets (zones, passages par faille) se lit parmi eux. */
  players: readonly ReplayPlayer[]
  doc: ReplayDocumentReady
  /** L'image lue. */
  frame: number
  /** L'instant lu, déjà écrit (« 3:51 ») : le titre le porte. */
  clock: string
  /** Les vitalités publiées et les âges d'estompage du document (`useReadingAges`). */
  ages: ReadingAges
  locale: ReplayLocale
}

/**
 * Une jauge : libellé, barre de la fiche (`Bar`, dans une piste `role="meter"`) et valeur en pour-cent du plein ; absente quand le
 * film ne la lit pas. Le libellé et la valeur pâlissent avec l'âge de la lecture, comme la barre (qui le fait d'elle-même).
 */
function GaugeRow({ label, gauge, kind, fadeFrames, overshield }: {
  label: string
  gauge: NowGauge | null
  kind: 'bsh' | 'bhp'
  fadeFrames: number
  overshield?: boolean
}) {
  const J = C.jauges
  if (!gauge) return null
  const ink = { opacity: freshness(gauge.age, fadeFrames, READING_FADE) }
  return (
    <div
      className="grid items-center text-muted-foreground"
      style={{ gridTemplateColumns: `${J.libelleW}px minmax(0, 1fr) ${J.valeurW}px`, columnGap: J.ecartColonnesPx, height: J.rangeePx, fontSize: J.taillePx }}
    >
      <span style={ink}>{label}</span>
      <span
        role="meter"
        aria-label={label}
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={gauge.pct}
        className="flex flex-col"
      >
        <Bar kind={kind} reading={{ value: gauge.pct / 100, age: gauge.age }} fade={fadeFrames} name={label} overshield={overshield} />
      </span>
      <span className="text-right tabular-nums text-foreground" style={ink}>{gauge.pct}</span>
    </div>
  )
}

/**
 * La zone fixe des jauges : les deux barres, ou, joueur éliminé, le décompte de réapparition à leur place. Les barres restent
 * en place, masquées : la zone garde sa hauteur.
 */
function Gauges({ live, out, overshield, doc, frame, ages, locale }: {
  live: PlayerNowReadings
  out: boolean
  overshield: boolean
  doc: ReplayDocumentReady
  frame: number
  ages: ReadingAges
  locale: ReplayLocale
}) {
  const t = REPLAY_TEXT[locale]
  const J = C.jauges
  return (
    <div
      data-now-gauges=""
      className="relative flex flex-col justify-between"
      style={{ height: J.zonePx, '--rc-shh': `${J.boucliersPx}px`, '--rc-hph': `${J.santePx}px` } as StyleAvecVariables}
    >
      <div className="flex h-full flex-col justify-between" style={{ visibility: out ? 'hidden' : undefined }}>
        <GaugeRow label={t.shieldLabel} gauge={live.shield} kind="bsh" fadeFrames={ages.vitalityFade} overshield={overshield} />
        <GaugeRow label={t.healthLabel} gauge={live.health} kind="bhp" fadeFrames={ages.vitalityFade} />
      </div>
      {out && (
        <div
          data-now-respawn=""
          className="absolute inset-0 flex items-center justify-center font-semibold tabular-nums text-foreground"
          style={{ fontSize: C.decompte.taillePx }}
        >
          {respawnText(live.state, doc, frame, t)}
        </div>
      )}
    </div>
  )
}

/** Les classes de la boîte : celle de la fiche, son état de vie, ses effets, le flash du bris et l'éclat de réapparition. */
function boxClasses(state: PlayerState, fx: CardFx, respawning: boolean): string {
  return [
    'rc',
    state.departed ? 'rc--seat rc--departed' : state.alive ? '' : 'rc--dead',
    fx.stateClasses,
    fx.breakDelay !== null ? 'rc--brk' : '',
    respawning ? 'rc--resp' : '',
  ]
    .filter(Boolean)
    .join(' ')
}

/** Vrai quand la lecture porte au moins un objet. Un joueur vivant garde ses cases même vides ; seul un joueur sans aucune vie n'en écrit pas. */
function hasInventory(read: PlayerNowReadings): boolean {
  return read.weapons.length > 0 || read.grenades.length > 0 || read.ability !== null
}

export function ReplayPlayerNow({ player, players, doc, frame, clock, ages, locale }: ReplayPlayerNowProps) {
  const t = REPLAY_TEXT[locale]
  const live = playerNowReadings({ player, doc, frame, presence: ages.presence, locale })
  const out = !live.state.alive
  // Éliminé ou parti : l'inventaire se lit à la dernière image de sa dernière vie ; sans vie, il n'y a rien à lire.
  const lastFrame = out ? lastLifeEndFrame(player, frame) : null
  const inventory = lastFrame === null ? live : playerNowReadings({ player, doc, frame: lastFrame, presence: ages.presence, locale })
  const scene = useCardScene(doc, players)
  const card = playerCardReadings({
    player, doc, frame, presence: ages.presence, flashFrames: scene.flashFrames, vitalityWindows: scene.vitalityWindows,
    scoreTimeline: scene.scoreTimeline, fxScene: scene.fxScene, text: t,
  })
  const { fx } = card
  const respawning = fx.ringClass === 'rc-fx-resp'
  const ctx: CasesCtx = { doc, t, ages, read: inventory, eteinte: out }
  const B = C.boite
  const switchedOff = out ? { opacity: C.cases.eteinteOpacite, filter: 'grayscale(1)' } : undefined
  return (
    <FicheSection title={t.playerInstant.now} aside={<small className="font-normal tabular-nums text-muted-foreground">{clock}</small>}>
      <div
        data-replay-player-now=""
        data-eliminated={live.eliminated ? 'true' : undefined}
        title={fx.title}
        className={boxClasses(live.state, fx, respawning)}
        style={{
          display: 'flex',
          flexDirection: 'column',
          height: 'auto',
          minWidth: 0,
          borderRadius: B.rayonPx,
          padding: B.margeIntPx,
          gap: B.ecartPx,
          '--rc-brk-delay': fx.breakDelay ?? undefined,
          '--rc-resp-delay': respawning ? (fx.flashDelay ?? undefined) : undefined,
        } as StyleAvecVariables}
      >
        <CardFxBackdrop fx={fx} />
        <div className="relative">
          <Gauges live={live} out={out} overshield={fx.states.overshield} doc={doc} frame={frame} ages={ages} locale={locale} />
        </div>
        {(live.state.alive || hasInventory(inventory)) && (
          <>
            <div data-now-weapons="" className="relative grid grid-cols-2" style={{ gap: C.cases.ecartPx, ...switchedOff }}>
              <WeaponCases ctx={ctx} />
            </div>
            <div
              data-now-objects=""
              className="relative grid"
              style={{ gridTemplateColumns: `repeat(${grenadeSlots(inventory) + 1}, minmax(0, 1fr))`, gap: C.cases.ecartPx, ...switchedOff }}
            >
              <ObjectCases ctx={ctx} />
            </div>
          </>
        )}
        <CardFxRings fx={fx} zones={card.zones} />
      </div>
    </FicheSection>
  )
}
