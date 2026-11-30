/**
 * Replay3DSection — la section « Rejeu 3D » de l'onglet Jeux des réglages (application de bureau, capacité
 * `can_use_game_install`) : l'interrupteur, le dossier du jeu, le dossier des fichiers 3D et leur plafond de
 * place.
 *
 * Activer demande d'abord où le jeu est installé (`GameInstallQuestion`) quand aucun dossier valide n'est
 * enregistré ; désactiver enregistre l'état `refuse`, que la question ne ressortira pas d'elle-même. La place
 * occupée, l'espace libre du disque et « Libérer l'espace » dépendent de la préparation des fichiers 3D : tant
 * qu'elle n'existe pas, un bloc pointillé dit qu'aucun fichier n'est construit, sans bouton inactif.
 *
 * Chaque enregistrement part tout de suite en PATCH /settings ; le succès passe par le badge flottant partagé
 * des réglages, les refus du serveur s'affichent tels quels (ils arrivent rédigés dans la langue de la requête).
 */
import { useState } from 'react'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { FolderPickButton } from '@/components/ui/FolderPickButton'
import { apiErrorMessage } from '@/lib/api/client'
import type { Replay3DUpdate } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'
import { useDeploymentCapability } from '@/stores/useDeploymentCapability'
import { GameInstallQuestion } from './GameInstallQuestion'
import { ToggleRow } from './_settingsShared'
import { bytesToGiB, gibToBytes, isActive, parseCapGiB } from './replay3dLogic'
import { useReplay3DStatus, useReplay3DUpdate, type Replay3DStatus } from './replay3dQueries'
import { getReplay3DText, type Replay3DText } from './replay3dText'
import { flashSaveStatus } from './saveFeedbackStore'

type SaveFn = (req: Replay3DUpdate, onDone?: () => void) => void

export function Replay3DSection({ frozen = false }: { frozen?: boolean }) {
  const offered = useDeploymentCapability('can_use_game_install')
  const locale = useAppShellStore((s) => s.locale)
  const t = getReplay3DText(locale)
  const { data: status } = useReplay3DStatus(offered)
  const update = useReplay3DUpdate()
  const [asking, setAsking] = useState(false)
  const [error, setError] = useState<string | null>(null)
  if (!offered || !status) return null

  const locked = frozen || update.isPending

  const save: SaveFn = (req, onDone) => {
    setError(null)
    update.mutate(req, {
      onSuccess: () => {
        flashSaveStatus('saved')
        onDone?.()
      },
      onError: (err) => {
        flashSaveStatus('error')
        setError(apiErrorMessage(err) ?? t.saveFailed)
      },
    })
  }

  function toggle(on: boolean) {
    if (!on) return save({ etat: 'refuse' })
    if (status?.deploy && status.jeu_trouve) return save({ etat: 'actif' })
    setAsking(true)
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle className="text-base">{t.sectionTitle}</CardTitle>
      </CardHeader>
      <CardContent className="space-y-3">
        <p className="text-xs text-muted-foreground">{t.sectionIntro}</p>
        <ToggleRow
          label={t.toggleLabel}
          value={isActive(status)}
          onChange={toggle}
          disabled={locked}
          accessory={
            <span className={`text-xs ${isActive(status) ? 'text-success' : 'text-muted-foreground'}`}>
              {isActive(status) ? t.statusOn : t.statusOff}
            </span>
          }
        />
        {asking && <GameInstallQuestion currentDeploy={status.deploy} onAnswered={() => setAsking(false)} />}
        {status.deploy !== '' && !asking && (
          <GameFolderRow status={status} t={t} disabled={locked} onChange={() => setAsking(true)} />
        )}
        <FilesFolderField status={status} t={t} disabled={locked} onSave={save} />
        <CapField status={status} t={t} disabled={locked} onSave={save} />
        {error && (
          <p role="alert" className="text-xs text-destructive">
            {error}
          </p>
        )}
        {!status.scene_compilee && <p className="text-xs text-muted-foreground">{t.sceneAbsent}</p>}
        <EmptyStateNotice size="compact" title={t.filesEmptyTitle} description={t.filesEmpty} />
      </CardContent>
    </Card>
  )
}

interface RowProps {
  status: Replay3DStatus
  t: Replay3DText
  disabled: boolean
}

function GameFolderRow({ status, t, disabled, onChange }: RowProps & { onChange: () => void }) {
  return (
    <div className="space-y-1">
      <span className="text-sm text-foreground">{t.gameFolderLabel}</span>
      <div className="flex flex-wrap items-center gap-2">
        <code className="min-w-0 flex-1 break-all rounded bg-muted px-2 py-1 text-xs text-foreground">
          {status.deploy}
        </code>
        <Button size="sm" variant="outline" disabled={disabled} onClick={onChange}>
          {t.changeGame}
        </Button>
      </div>
      <p className={`text-xs ${status.jeu_trouve ? 'text-success' : 'text-warning'}`} role="status">
        {status.jeu_trouve ? t.gameFound : t.gameMissing}
      </p>
    </div>
  )
}

function FilesFolderField({ status, t, disabled, onSave }: RowProps & { onSave: SaveFn }) {
  const [draft, setDraft] = useState<string | null>(null)
  const value = draft ?? status.dossier
  const dirty = draft !== null && draft.trim() !== status.dossier
  return (
    <div className="space-y-1">
      <label className="text-sm text-foreground" htmlFor="replay-3d-files-dir">
        {t.filesFolderLabel}
      </label>
      <div className="flex gap-2">
        <input
          id="replay-3d-files-dir"
          type="text"
          className="min-w-0 flex-1 rounded border border-border bg-background px-2 py-1 text-sm text-foreground"
          value={value}
          placeholder={status.dossier_defaut || t.filesFolderPlaceholder}
          disabled={disabled}
          onChange={(e) => setDraft(e.target.value)}
        />
        <FolderPickButton
          value={value}
          disabled={disabled}
          onPick={(path) => {
            setDraft(path)
            onSave({ dossier: path }, () => setDraft(null))
          }}
        />
        <Button
          size="sm"
          variant="outline"
          disabled={!dirty || disabled}
          onClick={() => onSave({ dossier: value.trim() }, () => setDraft(null))}
        >
          {t.save}
        </Button>
      </div>
      <p className="text-xs text-muted-foreground">{t.filesFolderHint}</p>
    </div>
  )
}

function CapField({ status, t, disabled, onSave }: RowProps & { onSave: SaveFn }) {
  const [draft, setDraft] = useState<string | null>(null)
  const current = String(bytesToGiB(status.plafond_cache))
  const parsed = draft === null ? null : parseCapGiB(draft)
  return (
    <div className="space-y-1">
      <label className="text-sm text-foreground" htmlFor="replay-3d-cap">
        {t.capLabel}
      </label>
      <div className="flex items-center gap-2">
        <input
          id="replay-3d-cap"
          type="text"
          inputMode="decimal"
          className="w-24 rounded border border-border bg-background px-2 py-1 text-sm text-foreground"
          value={draft ?? current}
          disabled={disabled}
          onChange={(e) => setDraft(e.target.value)}
        />
        <span className="text-sm text-muted-foreground">{t.capUnit}</span>
        <Button
          size="sm"
          variant="outline"
          disabled={parsed === null || disabled}
          onClick={() => parsed !== null && onSave({ plafond_cache: gibToBytes(parsed) }, () => setDraft(null))}
        >
          {t.save}
        </Button>
      </div>
      <p className="text-xs text-muted-foreground">{t.capHint}</p>
    </div>
  )
}
