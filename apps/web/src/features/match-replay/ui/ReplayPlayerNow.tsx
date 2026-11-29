/**
 * ReplayPlayerNow — LE BLOC « À L'INSTANT » DE LA FICHE D'UN JOUEUR : ce qu'il est et porte à l'image lue, vivant ou mort,
 * dans une boîte qui ne change JAMAIS de taille.
 *
 * DE HAUT EN BAS : le titre et l'instant lu ; la zone des deux jauges (bouclier puis santé : libellé, piste, valeur en
 * pour-cent du plein) ; deux cases d'arme (en main, en réserve) ; une rangée de cases de grenade puis d'équipement et ses
 * charges (`ReplayNowCases`). C'est ici que vit le PAQUETAGE COMPLET du joueur.
 *
 * LA BOÎTE A L'HABIT DES PETITES FICHES : le fond et la bordure de la tuile (`cardChrome`), les mêmes jetons pour les jauges
 * (bouclier `info`, santé `success`), les mêmes couches d'effets (`CardUnderLayers` : éclat de mort et de réapparition,
 * cadre doré du surbouclier, verre du camouflage, voiles de zone), lues par les mêmes fonctions (`playerCardReadings`).
 *
 * UN JOUEUR ÉLIMINÉ (ou parti) ne perd aucune case : elles s'ÉTEIGNENT (estompées, en gris) et montrent ce qu'il portait à sa
 * mort (`lastLifeEndFrame`) ; le décompte de réapparition prend la place des barres, dans la même zone fixe. La boîte
 * ne change pas de taille. Un joueur qui n'a pas encore eu de vie n'a pas de case : rien n'est inventé.
 *
 * LE BLOC NE CALCULE RIEN : `model/playerNowReadings.ts` relit, par les fonctions de la fiche de la colonne, l'état à
 * l'image donnée ; ce composant rend ce qu'on lui dit. Aucun littéral de couleur — les rôles passent par les jetons du thème.
 * Les cotes sont `COTES_BLOC_INSTANT`.
 */
import { tokenCssVar } from '@/lib/accessibility/semantic-tokens'

import { useCardScene, type ReadingAges } from '../hooks/useCardScene'
import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import { COTES_BLOC_INSTANT as C } from '../model/cotesBlocInstant'
import { cardChrome } from '../model/playerCardFx'
import { playerCardReadings } from '../model/playerCardReadings'
import { grenadeSlots, lastLifeEndFrame } from '../model/playerNowFrame'
import { playerNowReadings, type NowGauge, type PlayerNowReadings } from '../model/playerNowReadings'
import { respawnText } from '../model/rosterRowReadings'
import { freshness, READING_FADE } from '../../../lib/replay/replayLogic'
import type { ReplayDocumentReady } from '../../../lib/replay/replayNormalize'
import type { ReplayPlayer } from '../../../lib/replay/rosterLogic'
import { CardUnderLayers } from './ReplayCardFx'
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

/** Le rayon de la boîte, en classe : un littéral en clair, jamais interpolé (la couche d'effets l'épouse). Égal à `COTES_BLOC_INSTANT.boite.rayonPx`. */
const BOX_RADIUS_CLASS = 'rounded-[10px]'

/** Une jauge : libellé, piste (`role="meter"`) et valeur en pour-cent du plein ; absente quand le film ne la lit pas. */
function GaugeRow({ label, gauge, token, heightPx, fadeFrames }: {
  label: string
  gauge: NowGauge | null
  token: 'info' | 'success'
  heightPx: number
  fadeFrames: number
}) {
  const J = C.jauges
  if (!gauge) return null
  return (
    <div
      className="grid items-center text-muted-foreground"
      style={{
        gridTemplateColumns: `${J.libelleW}px minmax(0, 1fr) ${J.valeurW}px`,
        columnGap: J.ecartColonnesPx,
        height: J.rangeePx,
        fontSize: J.taillePx,
        opacity: freshness(gauge.age, fadeFrames, READING_FADE),
      }}
    >
      <span>{label}</span>
      <span
        role="meter"
        aria-label={label}
        aria-valuemin={0}
        aria-valuemax={100}
        aria-valuenow={gauge.pct}
        className="relative block overflow-hidden"
        style={{
          height: heightPx,
          borderRadius: J.rayonPx,
          background: `color-mix(in srgb, var(--foreground) ${J.pistePct}%, transparent)`,
        }}
      >
        <span className="absolute inset-y-0 left-0 block" style={{ width: `${gauge.pct}%`, background: tokenCssVar(token), borderRadius: J.rayonPx }} />
      </span>
      <span className="text-right tabular-nums text-foreground">{gauge.pct}</span>
    </div>
  )
}

/**
 * La zone fixe des jauges : les deux barres, ou, joueur éliminé, le décompte de réapparition à leur place. Les barres restent
 * en place, masquées : la zone garde sa hauteur.
 */
function Gauges({ live, out, doc, frame, ages, locale }: {
  live: PlayerNowReadings
  out: boolean
  doc: ReplayDocumentReady
  frame: number
  ages: ReadingAges
  locale: ReplayLocale
}) {
  const t = REPLAY_TEXT[locale]
  const J = C.jauges
  return (
    <div data-now-gauges="" className="relative flex flex-col justify-between" style={{ height: J.zonePx }}>
      <div className="flex h-full flex-col justify-between" style={{ visibility: out ? 'hidden' : undefined }}>
        <GaugeRow label={t.shieldLabel} gauge={live.shield} token="info" heightPx={J.boucliersPx} fadeFrames={ages.vitalityFade} />
        <GaugeRow label={t.healthLabel} gauge={live.health} token="success" heightPx={J.santePx} fadeFrames={ages.vitalityFade} />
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

/** Vrai quand la lecture porte au moins un objet : sans lui, le joueur n'a pas de paquetage à montrer et les cases ne s'écrivent pas. */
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
    player, doc, frame, presence: ages.presence, flashFrames: scene.flashFrames, scoreTimeline: scene.scoreTimeline, fxScene: scene.fxScene, text: t,
  })
  const ctx: CasesCtx = { doc, t, ages, read: inventory, eteinte: out }
  const B = C.boite
  const switchedOff = out ? { opacity: C.cases.eteinteOpacite, filter: 'grayscale(1)' } : undefined
  return (
    <FicheSection title={t.playerInstant.now} aside={<small className="font-normal tabular-nums text-muted-foreground">{clock}</small>}>
      <div
        data-replay-player-now=""
        data-eliminated={live.eliminated ? 'true' : undefined}
        title={card.fx.title}
        className={`relative flex flex-col border ${BOX_RADIUS_CLASS}`}
        style={{ borderStyle: 'solid', ...cardChrome(live.state.alive, live.state.departed), padding: B.margeIntPx, gap: B.ecartPx }}
      >
        <CardUnderLayers fx={card.fx} objective={null} radiusClass={BOX_RADIUS_CLASS} watermarkPx={0} />
        <div className="relative">
          <Gauges live={live} out={out} doc={doc} frame={frame} ages={ages} locale={locale} />
        </div>
        {hasInventory(inventory) && (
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
      </div>
    </FicheSection>
  )
}
