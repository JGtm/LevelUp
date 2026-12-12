/**
 * Replay3dStage — LA VUE 3D À L'EMPLACEMENT DE LA TOILE 2D (D-8) : la scène plein cadre avec ses commandes, ou le
 * bandeau de préparation quand elle n'est pas prête. Posée dans le conteneur de la toile, qui lui donne ses bornes.
 *
 * LA SCÈNE EST MONTÉE PAR `SceneMount`, l'unique point d'entrée du paquet ; elle se démonte au retour en 2D et à la
 * sortie de la page (ce composant n'est rendu qu'en 3D). Le conteneur de la toile reste le même dans les deux cadres :
 * basculer de cadre ne démonte pas la scène. Tant que le document du match n'est pas là, la scène est montée mais cachée
 * (elle prépare déjà sa carte) et le bandeau de chargement reste affiché par-dessus, comme avant son montage.
 */
import { useState } from 'react'

import { FreeSpaceConfirm } from '@/features/_shared/replay3d/FreeSpaceConfirm'

import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import { Replay3dBand } from './Replay3dBand'
import { Replay3dPill, Replay3dReadyPill } from './Replay3dPill'
import { pillOf } from './replay3dBandContent'
import { Replay3dToolbar } from './Replay3dToolbar'
import { SceneMount } from './SceneMount'
import { useBandReduction } from './useBandReduction'
import type { Replay3dStageProps } from './useReplay3dLayer'

export function Replay3dStage({
  view, matchId, host, high, quality, commands, camera, documentPending, onError, onHandle, locale,
}: Replay3dStageProps & { locale: ReplayLocale }) {
  // « Libérer l'espace » retire des cartes construites : le bandeau et le segment haute définition demandent d'abord
  // la confirmation, puis l'action (et son message quand la place n'est pas rendue) passe par ici.
  const [asking, setAsking] = useState(false)
  const [notice, setNotice] = useState<string | null>(null)
  const reduction = useBandReduction(view, matchId)
  const t = REPLAY_TEXT[locale].scene3d
  const pill = view.kind === 'band' ? pillOf(view.band, t) : null
  const asked = { ...commands, freeSpace: () => { setNotice(null); setAsking(true) } }
  const confirm = (
    <>
      <FreeSpaceConfirm
        open={asking}
        onOpenChange={setAsking}
        locale={locale}
        onConfirm={() => {
          setAsking(false)
          commands.freeSpace((result) => setNotice(result.satisfied ? null : result.message))
        }}
      />
      {notice && (
        <p
          role="status"
          data-testid="replay3d-free-notice"
          className="absolute inset-x-2 bottom-2 z-20 mx-auto max-w-md rounded-lg border border-border bg-card p-2 text-xs text-foreground"
        >
          {notice}
        </p>
      )}
    </>
  )
  if (view.kind === 'band') {
    return (
      <>
        {reduction.reduced && pill ? (
          <Replay3dPill pill={pill} hint={t.showBandHint} ariaLabel={t.showBandLabel(pill.title)} onExpand={reduction.expand} />
        ) : (
          <Replay3dBand band={view.band} commands={asked} locale={locale} onReduce={pill ? reduction.reduce : undefined} />
        )}
        {confirm}
      </>
    )
  }
  return (
    <>
      {host && (
        <SceneMount host={host} onError={onError} onHandle={onHandle} className={`absolute inset-0 z-0${documentPending ? ' opacity-0' : ''}`} />
      )}
      {documentPending ? (
        <Replay3dBand band={{ kind: 'loading' }} commands={asked} locale={locale} />
      ) : (
        <Replay3dToolbar camera={camera} high={high} quality={quality} commands={asked} locale={locale} />
      )}
      {reduction.ready && <Replay3dReadyPill label={t.readyShort} />}
      {confirm}
    </>
  )
}
