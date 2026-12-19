'use client'

/**
 * AlertDialog — modal de confirmation à intention destructive.
 *
 * Pattern aligné sur les autres modals du projet (BattlePassRewardLightbox,
 * FiltresPill…) : pas de dépendance Radix, ARIA `role="alertdialog"`,
 * fermeture sur Escape, focus initial sur le bouton de confirmation.
 *
 * Rendu dans `document.body` par un portail : sous un ancêtre `inert`, transformé ou masqué (en-tête
 * replié, volet), un dialogue rendu sur place disparaissait ou perdait son `fixed`. Ses identifiants
 * (titre, description) sont propres à l'instance (`useId`) : deux dialogues ouverts ensemble ne les
 * partagent pas.
 *
 * Usage :
 *   <AlertDialog
 *     open={isOpen}
 *     onOpenChange={setIsOpen}
 *     title="Exclure ce match ?"
 *     description="Ce match sera marqué non pertinent…"
 *     confirmLabel="Exclure"
 *     cancelLabel="Annuler"
 *     destructive
 *     onConfirm={handleExclude}
 *   />
 */
import { useEffect, useId, useRef, type ReactNode } from 'react'
import { createPortal } from 'react-dom'

import { Button } from '@/components/ui/button'
import { useDismissable } from '@/lib/hooks/useDismissable'

export interface AlertDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: string
  description: string
  confirmLabel: string
  cancelLabel: string
  /** Si true, le bouton de confirmation prend la variante `destructive`. */
  destructive?: boolean
  /** Désactive les deux boutons (ex: mutation en cours). */
  busy?: boolean
  /**
   * Contenu additionnel rendu sous la description (ex: champ de saisie). Quand
   * il contient un élément focusable auto-focus, passer `autoFocusConfirm={false}`
   * pour lui laisser le focus initial.
   */
  children?: ReactNode
  /** Retire le bouton de confirmation : la fenêtre n'a rien à valider (information seule). */
  hideConfirm?: boolean
  /** Focus initial sur le bouton de confirmation (défaut true). */
  autoFocusConfirm?: boolean
  onConfirm: () => void
}

export function AlertDialog({
  open,
  onOpenChange,
  title,
  description,
  confirmLabel,
  cancelLabel,
  destructive = false,
  busy = false,
  children,
  autoFocusConfirm = true,
  hideConfirm = false,
  onConfirm,
}: AlertDialogProps) {
  const confirmRef = useRef<HTMLButtonElement>(null)
  const instanceId = useId()
  const titleId = `${instanceId}-title`
  const descriptionId = `${instanceId}-description`

  // Occupé, la couche garde sa place dans la pile : la frappe est consommée sans fermer, et ne
  // ferme pas la couche du dessous.
  useDismissable(
    open,
    () => {
      if (!busy) onOpenChange(false)
    },
    { outside: null },
  )

  useEffect(() => {
    if (open && autoFocusConfirm) {
      confirmRef.current?.focus()
    }
  }, [open, autoFocusConfirm])

  if (!open) return null

  return createPortal(
    <div
      role="alertdialog"
      aria-modal="true"
      aria-labelledby={titleId}
      aria-describedby={descriptionId}
      className="fixed inset-0 z-50 flex items-center justify-center p-4"
    >
      {/*
        Backdrop : div cliquable (pas un <button>) pour éviter de polluer le
        rôle ARIA — le bouton "Annuler" du footer reste l'alternative
        accessible. aria-hidden="true" pour ne pas confondre les lecteurs
        d'écran ; clic enregistré mais ignoré quand busy=true.
      */}
      <div
        aria-hidden="true"
        onClick={() => !busy && onOpenChange(false)}
        className={
          'absolute inset-0 bg-scrim/60 backdrop-blur-sm' +
          (busy ? ' cursor-wait' : ' cursor-pointer')
        }
      />

      {/* Panel */}
      <div
        className="relative z-10 w-full max-w-md rounded-lg border border-border bg-card text-card-foreground shadow-xl"
      >
        <div className="px-6 py-5">
          <h2
            id={titleId}
            className="text-lg font-semibold tracking-tight text-foreground"
          >
            {title}
          </h2>
          <p
            id={descriptionId}
            className="mt-2 text-sm text-muted-foreground"
          >
            {description}
          </p>
          {children && <div className="mt-3">{children}</div>}
        </div>
        <div className="flex items-center justify-end gap-2 border-t border-border px-6 py-4">
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => onOpenChange(false)}
            disabled={busy}
          >
            {cancelLabel}
          </Button>
          {!hideConfirm && (
            <Button
              ref={confirmRef}
              type="button"
              variant={destructive ? 'destructive' : 'default'}
              size="sm"
              onClick={onConfirm}
              loading={busy}
              disabled={busy}
            >
              {confirmLabel}
            </Button>
          )}
        </div>
      </div>
    </div>,
    document.body,
  )
}
