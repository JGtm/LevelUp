/**
 * FreeSpaceConfirm — LA QUESTION POSÉE AVANT « LIBÉRER L'ESPACE » : le geste retire des cartes 3D construites (la plus
 * anciennement ouverte d'abord, jusqu'à retrouver la place d'une génération) et ne s'annule pas. Posé par l'onglet Jeux
 * des réglages et par la page de rejeu (bandeau et segment haute définition), qui n'ont pas le droit de s'importer
 * l'un l'autre : le dialogue et ses textes vivent ici, une fois.
 */
import { createPortal } from 'react-dom'

import { AlertDialog } from '@/components/ui/alert-dialog'
import type { Locale } from '@/lib/i18n/locale'

interface FreeSpaceText {
  title: string
  body: string
  confirm: string
  cancel: string
}

const FR: FreeSpaceText = {
  title: "Libérer l'espace ?",
  body: "Les cartes 3D déjà construites seront retirées, la plus anciennement ouverte d'abord, jusqu'à retrouver la place d'une génération. Elles se reconstruisent à la demande, ce qui prend du temps. Si le disque est plein pour une autre raison, toutes les cartes peuvent partir sans que la place revienne.",
  confirm: "Libérer l'espace",
  cancel: 'Annuler',
}

const EN: FreeSpaceText = {
  title: 'Free up space?',
  body: 'The 3D maps already built will be removed, the least recently opened first, until there is room for a build. They are rebuilt on demand, which takes time. If the disk is full for another reason, every map may be removed without the space coming back.',
  confirm: 'Free up space',
  cancel: 'Cancel',
}

const TEXT: Record<Locale, FreeSpaceText> = { fr: FR, en: EN }

export function FreeSpaceConfirm({
  open,
  onOpenChange,
  onConfirm,
  busy = false,
  locale,
}: {
  open: boolean
  onOpenChange: (open: boolean) => void
  onConfirm: () => void
  busy?: boolean
  locale: Locale
}) {
  const t = TEXT[locale]
  return createPortal(
    <AlertDialog
      open={open}
      onOpenChange={onOpenChange}
      title={t.title}
      description={t.body}
      confirmLabel={t.confirm}
      cancelLabel={t.cancel}
      destructive
      busy={busy}
      onConfirm={onConfirm}
    />,
    document.body,
  )
}
