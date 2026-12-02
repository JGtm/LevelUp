/**
 * scene3dIcons.tsx — LES PICTOGRAMMES DES COMMANDES DE LA VUE 3D (maquette validée le 2026-12-01) : viseur pour la
 * première personne, silhouette pour la troisième, flèches de déplacement pour la caméra libre, flèche sur un plan
 * pour la vue de dessus ; sablier, cercle d'avancement, triangle et croix pour le segment HD. Trait de la couleur du
 * texte (`currentColor`) : la couleur vient du bouton qui les porte. Décoratifs : le nom est sur le bouton.
 *
 * Dans le dossier partagé : la colonne « État » des clips des temps forts (Médias, page du match) reprend les mêmes
 * sablier, anneau, triangle et croix pour dire l'état d'un clip.
 */
import type { ReactNode } from 'react'

export type Scene3dIconName = 'fp' | 'tp' | 'free' | 'top' | 'queued' | 'warning' | 'failed'

const PATHS: Record<Scene3dIconName, ReactNode> = {
  fp: (
    <>
      <circle cx="12" cy="12" r="7" />
      <path d="M12 2v4M12 18v4M2 12h4M18 12h4" />
      <circle cx="12" cy="12" r="1" fill="currentColor" />
    </>
  ),
  tp: (
    <>
      <circle cx="14" cy="7" r="3" />
      <path d="M8 21v-2a6 6 0 0 1 12 0v2M2 9l3 2-3 2" />
    </>
  ),
  free: <path d="M12 2v20M2 12h20M9 5l3-3 3 3M9 19l3 3 3-3M5 9l-3 3 3 3M19 9l3 3-3 3" />,
  top: <path d="M12 2v8M9 7l3 3 3-3M3 16l9-4 9 4-9 4z" />,
  queued: <path d="M6 2h12M6 22h12M7 2c0 6 10 6 10 10s-10 4-10 10M17 2c0 6-10 6-10 10" />,
  warning: <path d="M12 3l10 18H2zM12 10v5M12 18v.5" />,
  failed: (
    <>
      <circle cx="12" cy="12" r="9" />
      <path d="M9 9l6 6M15 9l-6 6" />
    </>
  ),
}

export function Scene3dIcon({ name, className = '' }: { name: Scene3dIconName; className?: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      aria-hidden="true"
      className={`h-4 w-4 shrink-0 fill-none stroke-current ${className}`}
      strokeWidth={2}
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      {PATHS[name]}
    </svg>
  )
}

/** Le cercle d'avancement de la HD : `progress` de 0 à 1, `null` pour la préparation (un quart qui tourne). */
export function ProgressRing({ progress }: { progress: number | null }) {
  const r = 5.5
  const c = 2 * Math.PI * r
  const shown = progress === null ? 0.25 : Math.min(1, Math.max(0, progress))
  return (
    <svg viewBox="0 0 14 14" aria-hidden="true" className={`h-3.5 w-3.5 shrink-0 ${progress === null ? 'animate-spin' : ''}`}>
      <circle cx="7" cy="7" r={r} fill="none" stroke="currentColor" strokeOpacity={0.3} strokeWidth={2} />
      <circle
        cx="7" cy="7" r={r} fill="none" stroke="currentColor" strokeWidth={2}
        strokeDasharray={`${c * shown} ${c}`} transform="rotate(-90 7 7)"
      />
    </svg>
  )
}
