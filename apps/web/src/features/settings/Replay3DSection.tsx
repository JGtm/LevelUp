/**
 * Replay3DSection — la section « Rejeu 3D » de l'onglet Jeux des réglages (application de bureau, capacité
 * `can_use_game_install`) : l'interrupteur, le dossier du jeu, le dossier des fichiers 3D et leur plafond de
 * place.
 *
 * Activer demande d'abord où le jeu est installé (`GameInstallQuestion`) quand aucun dossier valide n'est
 * enregistré ; désactiver enregistre l'état `refuse`, que la question ne ressortira pas d'elle-même, après avoir
 * demandé s'il faut supprimer aussi les fichiers 3D quand il y en a (`Replay3DDeactivate`). La place occupée, l'espace
 * libre du disque, le dépassement du plafond et « Libérer l'espace » (`Replay3DUsage`) se lisent sur l'état d'ensemble
 * de la préparation ; sans fichier construit, un bloc pointillé le dit, sans bouton inactif.
 *
 * Chaque enregistrement part tout de suite en PATCH /settings ; le succès passe par le badge flottant partagé
 * des réglages, les refus du serveur s'affichent tels quels (ils arrivent rédigés dans la langue de la requête).
 */
import { useState } from 'react'
import { Link } from '@tanstack/react-router'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { FolderPickButton } from '@/components/ui/FolderPickButton'
import { intlLocale } from '@/lib/formatters/intlLocale'
import { apiErrorMessage } from '@/lib/api/client'
import type { Replay3DUpdate } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'
import { useDeploymentCapability } from '@/stores/useDeploymentCapability'
import { REPLAY_3D_DESKTOP_IDLE_POLL_MS, useReplay3DDesktopState, type Replay3DDesktopState } from '@/features/_shared/replay3d/desktop'
import { GameInstallQuestion } from './GameInstallQuestion'
import { Replay3DDeactivate } from './Replay3DDeactivate'
import { Replay3DUsage } from './Replay3DUsage'
import { ToggleRow } from './_settingsShared'
import { bytesToGiB, gibToBytes, hasFiles, isActive, parseCapGiB } from './replay3dLogic'
import { useReplay3DStatus, useReplay3DUpdate, type Replay3DStatus } from './replay3dQueries'
import { getReplay3DText, type Replay3DText } from './replay3dText'
import { flashSaveStatus } from './saveFeedbackStore'

type SaveFn = (req: Replay3DUpdate, onDone?: () => void) => void

export function Replay3DSection({ frozen = false }: { frozen?: boolean }) {
  const offered = useDeploymentCapability('can_use_game_install')
  const isAdmin = useAppShellStore((s) => s.isAdmin)
  const locale = useAppShellStore((s) => s.locale)
  const t = getReplay3DText(locale)
  const { data: status } = useReplay3DStatus(offered)
  const { save, error, pending } = useSectionSave(t)
  const { data: desktop } = useReplay3DDesktopState(offered && isActive(status), REPLAY_3D_DESKTOP_IDLE_POLL_MS)
  const [asking, setAsking] = useState(false)
  const [deactivating, setDeactivating] = useState(false)
  if (!offered || !status) return null

  const locked = frozen || pending

  function toggle(on: boolean) {
    if (!on) {
      if (hasFiles(desktop) && desktop.maps.length > 0) return setDeactivating(true)
      return save({ etat: 'refuse' })
    }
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
        {isActive(status) && <SameMapToggle status={status} t={t} disabled={locked} onSave={save} />}
        {deactivating && hasFiles(desktop) && (
          <Replay3DDeactivate
            state={desktop}
            t={t}
            disabled={locked}
            onConfirm={() => save({ etat: 'refuse' }, () => setDeactivating(false))}
            onCancel={() => setDeactivating(false)}
          />
        )}
        {asking && <GameInstallQuestion currentDeploy={status.deploy} onAnswered={() => setAsking(false)} />}
        {status.deploy !== '' && !asking && (
          <GameFolderRow status={status} t={t} disabled={locked} onChange={() => setAsking(true)} />
        )}
        <FilesFolderField status={status} t={t} disabled={locked} onSave={save} />
        <CapField status={status} t={t} disabled={locked} onSave={save} />
        <SectionNotices error={error} sceneCompiled={status.scene_compilee} t={t} />
        <LibrariesNotice state={desktop} />
        <FormatNotice state={desktop} />
        {hasFiles(desktop) ? (
          <Replay3DUsage state={desktop} t={t} disabled={locked} />
        ) : (
          <EmptyStateNotice size="compact" title={t.filesEmptyTitle} description={t.filesEmpty} />
        )}
        {isAdmin && isActive(status) && <JobsLink text={t.jobsLink} />}
      </CardContent>
    </Card>
  )
}

/**
 * L'enregistrement d'un changement de la section : PATCH immédiat, badge flottant partagé au succès comme à l'échec,
 * refus du serveur gardé pour être affiché tel quel.
 */
function useSectionSave(t: Replay3DText): { save: SaveFn; error: string | null; pending: boolean } {
  const update = useReplay3DUpdate()
  const [error, setError] = useState<string | null>(null)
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
  return { save, error, pending: update.isPending }
}

/** Le lien vers l’onglet Tâches de l’administration, où la file de préparation se suit. */
function JobsLink({ text }: { text: string }) {
  return (
    <Link to="/admin/tasks" className="text-xs text-primary hover:underline">
      {text}
    </Link>
  )
}

/**
 * Les éléments communs de la 3D ne se préparent pas (place qui manque, jeu introuvable ou en téléchargement, échec) :
 * le texte du serveur, dit tel quel.
 */
function LibrariesNotice({ state }: { state: Replay3DDesktopState | undefined }) {
  const lib = state?.libraries
  if (!lib?.message || (lib.state !== 'no_space' && lib.state !== 'failed')) return null
  return (
    <p role="status" className="text-xs text-warning" data-testid="replay3d-libraries-notice">
      {lib.message}
    </p>
  )
}

/**
 * Le dossier choisi porte des fichiers d'une version plus récente de l'application : ce serveur travaille dans son
 * dossier par défaut. Le texte du serveur, dit tel quel.
 */
function FormatNotice({ state }: { state: Replay3DDesktopState | undefined }) {
  if (!state?.format_notice) return null
  return (
    <p role="status" className="text-xs text-warning" data-testid="replay3d-format-notice">
      {state.format_notice}
    </p>
  )
}

/** Le refus du serveur à l'enregistrement, et le mot qui dit que cette version de l'application n'embarque pas la scène. */
function SectionNotices({ error, sceneCompiled, t }: { error: string | null; sceneCompiled: boolean; t: Replay3DText }) {
  return (
    <>
      {error && (
        <p role="alert" className="text-xs text-destructive">
          {error}
        </p>
      )}
      {!sceneCompiled && <p className="text-xs text-muted-foreground">{t.sceneAbsent}</p>}
    </>
  )
}

interface RowProps {
  status: Replay3DStatus
  t: Replay3DText
  disabled: boolean
}

/** La préparation de fond des matchs récents d'une carte déjà construite : son interrupteur et ce qu'il fait. */
function SameMapToggle({ status, t, disabled, onSave }: RowProps & { onSave: SaveFn }) {
  return (
    <div>
      <ToggleRow
        label={t.sameMapLabel}
        value={status.meme_carte_auto}
        onChange={(on) => onSave({ meme_carte_auto: on })}
        disabled={disabled}
      />
      <p className="text-xs text-muted-foreground">{t.sameMapHint}</p>
    </div>
  )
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
      <p className="text-xs text-muted-foreground">{t.filesFolderMoveNote}</p>
    </div>
  )
}

function CapField({ status, t, disabled, onSave }: RowProps & { onSave: SaveFn }) {
  const locale = useAppShellStore((s) => s.locale)
  const [draft, setDraft] = useState<string | null>(null)
  const current = bytesToGiB(status.plafond_cache).toLocaleString(intlLocale(locale), { useGrouping: false })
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
