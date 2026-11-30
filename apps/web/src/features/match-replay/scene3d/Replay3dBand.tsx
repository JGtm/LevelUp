/**
 * Replay3dBand — LE BANDEAU DE LA VUE 3D quand la scène n'est pas prête : il dit où en est la préparation du match, à
 * la place de la scène (prototype validé L0.3). La toile 2D reste dessous, vivante : « la vue 2D reste disponible ».
 *
 * Un mot et, quand une action existe, un bouton : générer, générer maintenant, retirer de la file, annuler,
 * réessayer, libérer l'espace. Un état sans action possible (carte inconnue, fichiers du jeu absents, 3D non servie)
 * n'a aucun bouton : jamais une commande inactive. Une croix, toujours là, ferme le bandeau et rend la vue 2D
 * (`onClose`). Les textes d'échec et de place viennent du serveur, dans la langue de la requête ; ceux d'ici ne sont
 * qu'un repli. Aucune logique : l'état est lu par `scene3dStageLogic`.
 */
import { Link } from '@tanstack/react-router'

import { Button } from '@/components/ui/button'
import { useAppShellStore } from '@/stores/appShellStore'

import { REPLAY_TEXT, type ReplayLocale } from '../i18n/i18n'
import { ProgressBar } from './ProgressBar'
import { contentOf } from './replay3dBandContent'
import type { BandView } from './scene3dStageLogic'
import type { Replay3dCommands } from './useReplay3dPreparation'

export function Replay3dBand({
  band, commands, locale, onClose,
}: { band: BandView; commands: Replay3dCommands; locale: ReplayLocale; onClose: () => void }) {
  const t = REPLAY_TEXT[locale].scene3d
  const content = contentOf(band, t, commands)
  const isAdmin = useAppShellStore((s) => s.isAdmin)
  return (
    <div className="absolute inset-0 z-10 flex items-center justify-center bg-scrim/50 p-4 backdrop-blur-[1px]">
      <div
        role="status"
        data-testid="replay3d-band"
        className={`relative flex w-full max-w-md flex-col gap-2 rounded-lg border bg-card p-4 text-center border-border ${content.dotted ? 'border-dashed' : ''}`}
      >
        <button
          type="button"
          aria-label={t.back2d}
          title={t.back2d}
          onClick={onClose}
          className="absolute right-2 top-1 text-lg leading-none text-muted-foreground hover:text-foreground"
        >
          ×
        </button>
        <p className="text-sm font-medium text-foreground">{content.title}</p>
        {content.progress !== undefined && <ProgressBar progress={content.progress} label={content.title} />}
        {content.note && <p className="text-xs text-muted-foreground">{t.stays2d}</p>}
        {content.jobsLink && isAdmin && (
          <Link to="/admin/tasks" className="text-xs text-primary hover:underline">
            {content.jobsLink}
          </Link>
        )}
        {content.actions && content.actions.length > 0 && (
          <div className="flex flex-wrap justify-center gap-2 pt-1">
            {content.actions.map((a) => (
              <Button key={a.label} size="sm" variant={a.primary ? 'default' : 'outline'} onClick={a.onClick}>
                {a.label}
              </Button>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
