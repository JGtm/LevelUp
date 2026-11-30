/**
 * Replay3dStage — LA VUE 3D À L'EMPLACEMENT DE LA TOILE 2D (D-8) : la scène plein cadre avec ses commandes, ou le
 * bandeau de préparation quand elle n'est pas prête. Posée dans le conteneur de la toile, qui lui donne ses bornes.
 *
 * LA SCÈNE EST MONTÉE PAR `SceneMount`, l'unique point d'entrée du paquet ; elle se démonte au retour en 2D et à la
 * sortie de la page (ce composant n'est rendu qu'en 3D). Le conteneur de la toile reste le même dans les deux cadres :
 * basculer de cadre ne démonte pas la scène.
 */
import type { ReplayLocale } from '../i18n/i18n'
import { Replay3dBand } from './Replay3dBand'
import { Replay3dToolbar } from './Replay3dToolbar'
import { SceneMount } from './SceneMount'
import type { Replay3dStageProps } from './useReplay3dLayer'

export function Replay3dStage({
  view, host, high, commands, camera, onError, onHandle, onClose, locale,
}: Replay3dStageProps & { locale: ReplayLocale }) {
  if (view.kind === 'band') return <Replay3dBand band={view.band} commands={commands} locale={locale} onClose={onClose} />
  return (
    <>
      {host && <SceneMount host={host} onError={onError} onHandle={onHandle} className="absolute inset-0 z-0" />}
      <Replay3dToolbar camera={camera} high={high} commands={commands} locale={locale} />
    </>
  )
}
