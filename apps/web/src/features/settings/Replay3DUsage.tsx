/**
 * Replay3DUsage — LA PLACE QUE PRENNENT LES FICHIERS 3D, dans l'onglet Jeux : éléments communs (jamais supprimés), cartes
 * et calques, dépôt de textures partagées (la place comptée pour le plafond se lit en une ligne), espace libre du disque, dépassement du plafond, et « Libérer l'espace » (retire les cartes
 * les plus anciennement ouvertes). Il remplace le bloc pointillé tant qu'un fichier existe : sans fichier 3D construit,
 * rien à mesurer ni à libérer, donc ni chiffre ni bouton (le bloc pointillé reste).
 */
import { useState } from 'react'

import { Button } from '@/components/ui/button'
import { useReplay3DPurge, type Replay3DDesktopState } from '@/features/_shared/replay3d/desktop'
import { FreeSpaceConfirm } from '@/features/_shared/replay3d/FreeSpaceConfirm'
import { useAppShellStore } from '@/stores/appShellStore'

import { sizeLabel } from './replay3dLogic'
import type { Replay3DText } from './replay3dText'

export function Replay3DUsage({ state, t, disabled }: { state: Replay3DDesktopState; t: Replay3DText; disabled: boolean }) {
  const purge = useReplay3DPurge()
  const locale = useAppShellStore((s) => s.locale)
  const [asking, setAsking] = useState(false)
  return (
    <div className="space-y-2 rounded border border-border p-3" data-testid="replay3d-usage">
      <dl className="grid grid-cols-[1fr_auto] gap-x-4 gap-y-1 text-sm">
        <dt className="text-muted-foreground">{t.usageLibraries}</dt>
        <dd className="text-foreground">{sizeLabel(state.libraries_bytes, t)}</dd>
        <dt className="text-muted-foreground">{t.usageMaps}</dt>
        <dd className="text-foreground">{sizeLabel(state.maps_bytes, t)}</dd>
        <dt className="text-muted-foreground">{t.usageTextures}</dt>
        <dd className="text-foreground">{sizeLabel(state.textures_bytes, t)}</dd>
        <dt className="text-muted-foreground">{t.usageCapped}</dt>
        <dd className="text-foreground">
          {sizeLabel(state.maps_bytes + state.textures_bytes, t)} / {sizeLabel(state.cap_bytes, t)}
        </dd>
        <dt className="text-muted-foreground">{t.usageFree}</dt>
        <dd className="text-foreground">{sizeLabel(state.free_bytes, t)}</dd>
      </dl>
      {state.over_cap_bytes > 0 && (
        <p role="status" className="text-xs text-warning">
          {t.usageOverCap.replace('{size}', sizeLabel(state.over_cap_bytes, t))}
        </p>
      )}
      {state.maps.length > 0 && (
        <Button size="sm" variant="outline" disabled={disabled || purge.isPending} onClick={() => setAsking(true)}>
          {purge.isPending ? t.freeing : t.freeSpace}
        </Button>
      )}
      <FreeSpaceConfirm
        open={asking}
        onOpenChange={setAsking}
        locale={locale}
        busy={purge.isPending}
        onConfirm={() => {
          setAsking(false)
          purge.mutate({})
        }}
      />
      {purge.data?.message && (
        <p role="status" className="text-xs text-muted-foreground">
          {purge.data.message}
        </p>
      )}
    </div>
  )
}
