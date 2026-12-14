/**
 * ProgresserPilot — l'interrupteur discret du mode pilote (le coach attribue les objectifs sans validation),
 * dans l'en-tête du bloc des objectifs, avec son aide (i). L'état se lit sur les objectifs en cours.
 *
 * Activer sans rien créer (un objectif quotidien et un hebdomadaire existent déjà) le dit par un message ;
 * désactiver archive les objectifs pilotés et demande une confirmation.
 */
import { useState } from 'react'
import { toast } from 'sonner'
import { Switch } from '@/components/settings-panel/Switch'
import { AlertDialog } from '@/components/ui/alert-dialog'
import { InfoTooltip } from '@/components/ui/info-tooltip'
import { usePilotMode } from '@/features/prestige/hooks/useChallenges'
import { isPilotActive, pilotAssignedNothing } from './progresser_logic'
import { useProgresserI18n } from './useProgresserI18n'
import type { AscensionObjective } from '../types'

interface ProgresserPilotProps {
  playerSlug: string
  titleSlug: string
  objectives: readonly AscensionObjective[]
}

export function ProgresserPilot({ playerSlug, titleSlug, objectives }: ProgresserPilotProps) {
  const { t } = useProgresserI18n()
  const pilot = usePilotMode(playerSlug, titleSlug)
  const [confirmingOff, setConfirmingOff] = useState(false)
  const active = isPilotActive(objectives)
  const pending = pilot.enable.isPending || pilot.disable.isPending
  const onError = () => toast.error(t('ascension_progresser.objectives.pilot_error'))
  const turnOn = () =>
    pilot.enable.mutate(undefined, {
      onSuccess: (attribution) => {
        if (pilotAssignedNothing(attribution)) toast.info(t('ascension_progresser.objectives.pilot_nothing'))
      },
      onError,
    })
  const turnOff = () => {
    setConfirmingOff(false)
    pilot.disable.mutate(undefined, { onError })
  }
  return (
    <span className="flex items-center gap-1.5 text-xs text-muted-foreground" data-testid="progresser-pilot">
      {t('ascension_progresser.objectives.pilot')}
      <InfoTooltip content={t('ascension_progresser.objectives.pilot_info')} iconClass="h-3.5 w-3.5" />
      <Switch
        checked={active}
        label={t('ascension_progresser.objectives.pilot')}
        onChange={active ? () => setConfirmingOff(true) : turnOn}
        disabled={pending}
      />
      <AlertDialog
        open={confirmingOff}
        onOpenChange={setConfirmingOff}
        title={t('ascension_progresser.objectives.pilot_off_title')}
        description={t('ascension_progresser.objectives.pilot_off_description')}
        confirmLabel={t('ascension_progresser.objectives.pilot_off_confirm')}
        cancelLabel={t('ascension_progresser.objectives.pilot_off_cancel')}
        destructive
        busy={pending}
        onConfirm={turnOff}
      />
    </span>
  )
}
