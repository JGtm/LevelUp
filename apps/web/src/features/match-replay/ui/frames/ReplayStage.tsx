/**
 * ReplayStage — L'UNIQUE MONTAGE DE LA TOILE et de sa barre de lecture, posé dans la zone `scene` du
 * gabarit des cadres. Jamais démonté par une bascule de cadre : c'est l'instance de `ReplayCanvas` qui
 * porte la position de lecture, le son, le zoom, l'export en cours et les calques cuits.
 *
 * Ce que la scène contient, dans l'ordre : l'avis « instant non calé » (le lien tactique demandait un
 * instant que ce rejeu ne peut pas caler : il s'ouvre au début, jamais sur un saut approximatif), le
 * bandeau de score quand le cadre le pose ici (`scorePlacement`, sur n'importe quel cadre dont
 * le corps est trop étroit pour la cellule de l'en-tête ; sinon `null`), puis la toile et ses surcouches.
 *
 * LES SURCOUCHES SE POSENT SUR LA CARTE, PAS SUR LE LECTEUR : l'écran de fin, le message
 * inter-manche, le compte à rebours de la bombe et la suite des collines descendent dans le conteneur de la toile (`mapOverlays`),
 * seul endroit dont les bornes sont celles du terrain. Montées en sœurs de la toile, leur `inset-0`
 * couvrirait le bandeau de score, la carte ET la barre de lecture.
 */
import { EmptyStateNotice } from '@/components/ui/empty-state'

import { REPLAY_TEXT } from '../../i18n/i18n'
import { cardName } from '../../model/playerCardReadings'
import { viewpointValueOf } from '../../model/viewpointOptions'
import type { EmplacementScore } from '../../model/cotesBandeauScore'
import { ReplayBombCountdownOverlay } from '../ReplayBombCountdownOverlay'
import { ReplayCanvas } from '../ReplayCanvas'
import { ReplayHillSequenceOverlay } from '../ReplayHillSequenceOverlay'
import { ReplayRoundBreakOverlay } from '../ReplayRoundBreakOverlay'
import { ReplayScoreBanner } from '../ReplayScoreBanner'
import { ReplayVictoryOverlay } from '../ReplayVictoryOverlay'
import { ReplayViewpointChip } from '../ReplayViewpointChip'
import type { ReplayCanvasSlots } from '../replayTransportCommands'
import type { ReplayFrameView } from './replayFrameTypes'

/** Le nom du joueur par les yeux de qui se lit la page ; `null` quand aucun joueur du lobby ne porte le point de vue. */
function viewpointName(view: ReplayFrameView): string | null {
  const { viewpoint, model, locale } = view
  if (viewpoint.xuid === null) return null
  const player = model.players.find((p) => viewpointValueOf(p) === viewpoint.xuid)
  return player ? cardName(player, REPLAY_TEXT[locale]) : null
}

/**
 * Les surcouches de la carte : la mention du côté de lecture, l'écran de fin, le message inter-manche, le compte à rebours de
 * la bombe, la suite des collines.
 */
function StageMapOverlays({ view }: { view: ReplayFrameView }) {
  const { doc, model, header, playFrame, locale } = view
  return (
    <>
      <ReplayViewpointChip name={viewpointName(view)} locale={locale} />
      <ReplayVictoryOverlay
        doc={doc}
        scoreboard={model.scoreboard}
        allegiance={model.allegiance}
        outcomeCode={header?.outcome_code}
        viewpoint={view.viewpoint.xuid}
        finalScore={model.score}
        playWindow={model.window}
        frame={playFrame}
        titleSlug={view.titleSlug}
        locale={locale}
      />
      <ReplayRoundBreakOverlay doc={doc} frame={playFrame} locale={locale} />
      <ReplayBombCountdownOverlay doc={doc} frame={playFrame} locale={locale} />
      <ReplayHillSequenceOverlay doc={doc} frame={playFrame} locale={locale} />
    </>
  )
}

/** `slots` : la barre de lecture et les superpositions du bloc que le cadre courant pose dans la toile. */
export function ReplayStage({
  view,
  scorePlacement,
  slots,
}: {
  view: ReplayFrameView
  scorePlacement: EmplacementScore | null
  slots: ReplayCanvasSlots
}) {
  const { doc, model, header, locale } = view
  const t = REPLAY_TEXT[locale]
  return (
    <>
      {view.showMissingOriginNotice && (
        <EmptyStateNotice className="mb-2" title={t.openAtNoOriginTitle} description={t.openAtNoOriginDescription} />
      )}
      {/* `null` : le cadre pose le score ailleurs (cellule centrale de l'en-tête du Standard). La place
          de l'élément dans le fragment ne change pas, donc la toile qui suit n'est jamais remontée. */}
      {scorePlacement && (
        <ReplayScoreBanner
          doc={doc}
          allegiance={model.allegiance}
          frame={view.playFrame}
          nowMs={view.nowMs}
          playWindow={model.window}
          locale={locale}
          placement={scorePlacement}
        />
      )}
      <ReplayCanvas
        doc={doc}
        locale={locale}
        playWindow={model.window}
        playbackStore={view.playbackStore}
        openAtFrame={view.openAtFrame}
        background={view.mapBackground}
        mapId={header?.map_id}
        callouts={view.callouts}
        playerSlug={view.playerSlug}
        matchId={view.matchId}
        scoreboard={model.scoreboard}
        allegiance={model.allegiance}
        marks={model.marks}
        endMatch={view.endMatchSound}
        viewpoint={view.viewpoint.xuid}
        playerFocus={view.playerPanel.focus}
        antagonists={view.antagonists.forViewpoint(view.viewpoint.xuid)}
        hiddenPlayers={view.playerPanel.hiddenPlayers}
        cameraFollow={view.playerPanel.camera}
        onFollowStop={view.playerPanel.onFollowStop}
        fullscreen={view.fullscreen}
        frameControl={view.frameControl}
        players={model.players}
        onSelectViewpoint={view.viewpoint.select}
        // LE VERDICT, POUR L'EXPORT SEUL : l'écran de fin est du DOM, qu'aucun encodeur vidéo ne voit.
        // L'export le repeint dans la toile à partir du CODE seul ; le mot se résout des deux côtés
        // depuis les mappings du titre, sur l'issue lue.
        outcome={{ code: header?.outcome_code, finalScore: model.score }}
        feedEntries={model.feed}
        media={model.media}
        scoreTimelineKind={header ? (header.score_timeline_kind ?? '') : undefined}
        mapOverlays={<StageMapOverlays view={view} />}
        transport={slots.transport}
        blockOverlays={slots.blockOverlays}
        planFeed={slots.planFeed}
      />
    </>
  )
}
