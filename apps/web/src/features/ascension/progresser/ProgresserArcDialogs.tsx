/**
 * ProgresserArcDialogs — les entrées d'un arc quand aucun n'est en cours (adopter un arc prédéfini du
 * catalogue du titre, ou en créer un libre : titre et description) et la sortie d'un arc en cours (l'abandonner,
 * après confirmation).
 */
import { useState } from 'react'
import { toast } from 'sonner'
import { AlertDialog } from '@/components/ui/alert-dialog'
import { useAdoptArcPreset, useArcPresets, useCreateArc, useDeleteArc } from '@/features/prestige/hooks/useArcs'
import { abandonArcArgs, arcHasOpenObjective, ARC_DESCRIPTION_MAX, ARC_TITLE_MAX, buildArcBody } from './progresser_logic'
import type { AscensionArc } from '../types'
import { useProgresserI18n } from './useProgresserI18n'

interface DialogProps {
  playerSlug: string
  titleSlug: string
  open: boolean
  onOpenChange: (open: boolean) => void
}

const FIELD_CLASS = 'w-full rounded-md border border-border bg-background px-3 py-2 text-sm'

/** Clé du message d'un refus d'adoption : un refus du serveur (400 : étape irréalisable) ou une panne. `null` sans erreur. */
function adoptErrorKey(error: unknown) {
  if (error == null) return null
  const status = typeof error === 'object' && 'status' in error ? (error as { status?: unknown }).status : undefined
  return status === 400
    ? ('ascension_progresser.arc.adopt_refused' as const)
    : ('ascension_progresser.arc.adopt_error' as const)
}

export function ArcPresetDialog({ playerSlug, titleSlug, open, onOpenChange }: DialogProps) {
  const { t } = useProgresserI18n()
  const { data, isLoading, isError } = useArcPresets(playerSlug, titleSlug, open)
  const adopt = useAdoptArcPreset(playerSlug, titleSlug)
  const [picked, setPicked] = useState<string | null>(null)
  const presets = data?.presets ?? []
  const selected = picked ?? presets[0]?.id ?? null
  const adoptError = adoptErrorKey(adopt.error)

  const confirm = () => {
    if (!selected) return
    adopt.mutate(selected, {
      onSuccess: () => onOpenChange(false),
    })
  }

  let body
  if (isError) body = <p className="text-sm text-muted-foreground">{t('ascension_progresser.arc.preset_error')}</p>
  else if (isLoading) body = <p className="text-sm text-muted-foreground">{t('ascension_progresser.arc.preset_loading')}</p>
  else if (presets.length === 0) body = <p className="text-sm text-muted-foreground">{t('ascension_progresser.arc.preset_empty')}</p>
  else {
    body = (
      <ul className="space-y-2" role="radiogroup" aria-label={t('ascension_progresser.arc.preset_title')}>
        {presets.map((p) => (
          <li key={p.id}>
            <label className="flex cursor-pointer items-start gap-2 rounded-md border border-border p-2 text-sm">
              <input
                type="radio"
                name="arc-preset"
                className="mt-1"
                checked={selected === p.id}
                onChange={() => {
                  setPicked(p.id)
                  adopt.reset()
                }}
              />
              <span className="min-w-0">
                <span className="block font-medium text-foreground">{p.title}</span>
                {p.description && <span className="block text-xs text-muted-foreground">{p.description}</span>}
                <span className="block text-xs text-muted-foreground">
                  {t('ascension_progresser.arc.preset_steps', { n: (p.steps ?? []).length })}
                </span>
              </span>
            </label>
          </li>
        ))}
      </ul>
    )
  }
  return (
    <AlertDialog
      open={open}
      onOpenChange={onOpenChange}
      title={t('ascension_progresser.arc.preset_title')}
      description=""
      confirmLabel={t('ascension_progresser.arc.adopt')}
      cancelLabel={t('ascension_progresser.arc.cancel')}
      busy={adopt.isPending}
      autoFocusConfirm={false}
      onConfirm={confirm}
    >
      {body}
      {adoptError && (
        <p role="alert" data-testid="arc-adopt-error" className="mt-2 text-xs text-destructive">
          {t(adoptError)}
        </p>
      )}
    </AlertDialog>
  )
}

export function ArcCreateDialog({ playerSlug, titleSlug, open, onOpenChange }: DialogProps) {
  const { t } = useProgresserI18n()
  const create = useCreateArc(playerSlug, titleSlug)
  const [title, setTitle] = useState('')
  const [description, setDescription] = useState('')

  const confirm = () => {
    const body = buildArcBody(playerSlug, titleSlug, title, description)
    if (!body) return
    create.mutate(body, {
      onSuccess: () => {
        setTitle('')
        setDescription('')
        onOpenChange(false)
      },
      onError: () => toast.error(t('ascension_progresser.arc.create_error')),
    })
  }

  return (
    <AlertDialog
      open={open}
      onOpenChange={onOpenChange}
      title={t('ascension_progresser.arc.create_title')}
      description=""
      confirmLabel={t('ascension_progresser.arc.create_confirm')}
      cancelLabel={t('ascension_progresser.arc.cancel')}
      busy={create.isPending}
      autoFocusConfirm={false}
      onConfirm={confirm}
    >
      <div className="space-y-3">
        <label className="block space-y-1">
          <span className="text-xs text-muted-foreground">{t('ascension_progresser.arc.field_title')}</span>
          <input
            type="text"
            className={FIELD_CLASS}
            value={title}
            maxLength={ARC_TITLE_MAX}
            onChange={(e) => setTitle(e.target.value)}
          />
        </label>
        <label className="block space-y-1">
          <span className="text-xs text-muted-foreground">{t('ascension_progresser.arc.field_description')}</span>
          <textarea
            rows={2}
            className={`${FIELD_CLASS} resize-none`}
            value={description}
            maxLength={ARC_DESCRIPTION_MAX}
            onChange={(e) => setDescription(e.target.value)}
          />
        </label>
      </div>
    </AlertDialog>
  )
}

interface AbandonProps {
  playerSlug: string
  titleSlug: string
  arc: AscensionArc
  open: boolean
  onOpenChange: (open: boolean) => void
}

/**
 * Abandon de l'arc en cours : l'arc est supprimé. Quand il a un objectif en cours, le choix de l'ancien écran
 * est offert : abandonner ces objectifs, ou les garder (ils redeviennent libres). Sans objectif en cours,
 * confirmation simple.
 */
export function ArcAbandonDialog({ playerSlug, titleSlug, arc, open, onOpenChange }: AbandonProps) {
  const { t } = useProgresserI18n()
  const remove = useDeleteArc(playerSlug, titleSlug)
  const [keep, setKeep] = useState(false)
  const choice = arcHasOpenObjective(arc)
  const confirm = () =>
    remove.mutate(abandonArcArgs(arc, choice && keep), {
      onSuccess: () => {
        setKeep(false)
        onOpenChange(false)
      },
      onError: () => toast.error(t('ascension_progresser.arc.abandon_error')),
    })
  return (
    <AlertDialog
      open={open}
      onOpenChange={onOpenChange}
      title={t('ascension_progresser.arc.abandon_title')}
      description={t(choice ? 'ascension_progresser.arc.abandon_description_choice' : 'ascension_progresser.arc.abandon_description')}
      confirmLabel={t('ascension_progresser.arc.abandon_confirm')}
      cancelLabel={t('ascension_progresser.arc.cancel')}
      destructive
      busy={remove.isPending}
      autoFocusConfirm={!choice}
      onConfirm={confirm}
    >
      {choice && (
        <div role="radiogroup" aria-label={t('ascension_progresser.arc.abandon_title')} className="space-y-2">
          {([false, true] as const).map((k) => (
            <label key={String(k)} className="flex cursor-pointer items-start gap-2 text-sm text-foreground">
              <input type="radio" name="arc-abandon" className="mt-1" checked={keep === k} onChange={() => setKeep(k)} />
              <span>{t(k ? 'ascension_progresser.arc.abandon_keep' : 'ascension_progresser.arc.abandon_objectives')}</span>
            </label>
          ))}
        </div>
      )}
    </AlertDialog>
  )
}
