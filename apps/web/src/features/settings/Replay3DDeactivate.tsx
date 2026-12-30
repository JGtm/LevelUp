/**
 * Replay3DDeactivate — LA QUESTION À LA DÉSACTIVATION du rejeu 3D quand des fichiers existent : les supprimer aussi, ou
 * les garder. Les cartes se retirent une à une (`map_key`) ; les éléments communs ne se suppriment jamais. Annuler laisse
 * le rejeu 3D activé. Rien n'est écrit avant la réponse. Si la suppression est refusée (une préparation tourne : 409),
 * le rejeu 3D n'est PAS désactivé et la question reste ouverte avec le refus du serveur, tel quel : les fichiers ne
 * restent jamais sur le disque à l'insu du joueur, qui peut réessayer, les garder ou annuler.
 */
import { useState } from 'react'

import { Button } from '@/components/ui/button'
import { useReplay3DPurge, type Replay3DDesktopState } from '@/features/_shared/replay3d/desktop'
import { apiErrorMessage } from '@/lib/api/client'
import { useAppShellStore } from '@/stores/appShellStore'

import { sizeLabel } from './replay3dLogic'
import type { Replay3DText } from './replay3dText'

interface Props {
  state: Replay3DDesktopState
  t: Replay3DText
  disabled: boolean
  /** La réponse est donnée : désactiver (les fichiers sont déjà supprimés si le joueur l'a demandé). */
  onConfirm: () => void
  onCancel: () => void
}

export function Replay3DDeactivate({ state, t, disabled, onConfirm, onCancel }: Props) {
  const purge = useReplay3DPurge()
  const locale = useAppShellStore((s) => s.locale)
  const [deleting, setDeleting] = useState(false)
  const [refusal, setRefusal] = useState<string | null>(null)

  async function deleteThenConfirm() {
    setDeleting(true)
    setRefusal(null)
    try {
      for (const map of state.maps) await purge.mutateAsync({ map_key: map.map_key })
    } catch (err) {
      console.error('[replay-3d] suppression des fichiers 3D interrompue', err)
      setRefusal(apiErrorMessage(err) ?? t.deleteFailed)
      setDeleting(false)
      return
    }
    setDeleting(false)
    onConfirm()
  }

  return (
    <div role="alertdialog" aria-label={t.deactivateTitle} className="space-y-2 rounded border border-border p-3">
      <p className="text-sm font-medium text-foreground">{t.deactivateTitle}</p>
      <p className="text-xs text-muted-foreground">{t.deactivateBody.replace('{size}', sizeLabel(state.maps_bytes, t, locale))}</p>
      {refusal !== null && (
        <p role="alert" className="text-xs text-destructive">
          {refusal}
        </p>
      )}
      <div className="flex flex-wrap gap-2">
        <Button size="sm" disabled={disabled || deleting} onClick={() => void deleteThenConfirm()}>
          {t.deleteFiles}
        </Button>
        <Button size="sm" variant="outline" disabled={disabled || deleting} onClick={onConfirm}>
          {t.keepFiles}
        </Button>
        <Button size="sm" variant="ghost" disabled={deleting} onClick={onCancel}>
          {t.cancelDeactivate}
        </Button>
      </div>
    </div>
  )
}
