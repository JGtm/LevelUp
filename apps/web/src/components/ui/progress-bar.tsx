/**
 * ProgressBar — LA barre de progression : l'accessibilité (`role="progressbar"`, nom, bornes, valeur), l'arrondi
 * du remplissage et la couleur par défaut s'écrivent ici une seule fois. `progress-bar.guard.test.ts` interdit
 * `role="progressbar"` partout ailleurs sous `src/`.
 *
 * La valeur se lit contre `max` (100 par défaut) ; `null` dit une progression sans pourcentage (préparation en
 * cours) : aucune valeur n'est annoncée et le remplissage pulse. La couleur du remplissage est `bg-primary`, ou
 * un jeton sémantique passé par l'appelant (`fillColor`, jamais une valeur écrite ici). La géométrie de la piste
 * (hauteur, rayon, largeur) vient de l'appelant (`className`, `style`), qui y pose aussi du contenu (`children`).
 */
import type { CSSProperties, ReactNode } from 'react'

export interface ProgressBarProps {
  /** Nom lu par le lecteur d'écran : ce que la barre mesure. */
  label: string
  /** Valeur de 0 à `max` ; `null` : progression sans pourcentage. */
  value: number | null
  /** Borne haute de la valeur (100 par défaut ; le plancher d'un effectif pour une jauge). */
  max?: number
  /** Mesure dite au lecteur d'écran quand elle diffère du pourcentage (le score d'une barre de camp). */
  valueText?: string
  /** Pourcentage rempli quand il ne se déduit pas de `value / max` (valeur non arrondie, fraction déjà calculée). */
  fillPercent?: number
  /** Classes de la piste : hauteur, largeur, rayon. La piste est toujours `relative overflow-hidden bg-muted`. */
  className?: string
  style?: CSSProperties
  title?: string
  /** Couleur du remplissage, jeton sémantique (`tokenCssVar(...)`) ou `currentColor` ; défaut `bg-primary`. */
  fillColor?: string
  /** Remplace la forme du remplissage (`h-full transition-[width]`) : une barre dont il est posé en absolu, arrondi... */
  fillClassName?: string
  /** Remplace la forme du remplissage quand la valeur est nulle (`w-1/3 animate-pulse`). */
  indeterminateClassName?: string
  fillStyle?: CSSProperties
  /** `span` pour une barre posée dans un texte ou un `span` (un `div` y serait du HTML invalide). */
  as?: 'div' | 'span'
  /** Contenu posé dans la piste, au-dessus du remplissage. */
  children?: ReactNode
}

const DEFAULT_FILL = 'h-full transition-[width]'
const DEFAULT_INDETERMINATE_FILL = 'h-full w-1/3 animate-pulse'

function percentOf(value: number, max: number): number {
  if (max <= 0) return 0
  return Math.min(100, Math.max(0, (value / max) * 100))
}

export function ProgressBar({
  label,
  value,
  max = 100,
  valueText,
  fillPercent,
  className,
  style,
  title,
  fillColor,
  fillClassName,
  indeterminateClassName,
  fillStyle,
  as: Tag = 'div',
  children,
}: ProgressBarProps) {
  const determinate = value !== null
  const percent = fillPercent ?? (determinate ? percentOf(value, max) : 0)
  const shape = determinate ? (fillClassName ?? DEFAULT_FILL) : (indeterminateClassName ?? DEFAULT_INDETERMINATE_FILL)
  const Fill = Tag
  return (
    <Tag
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={max}
      aria-valuenow={determinate ? value : undefined}
      aria-valuetext={valueText}
      title={title}
      className={`relative overflow-hidden bg-muted${className ? ` ${className}` : ''}`}
      style={style}
    >
      <Fill
        className={`${Tag === 'span' ? 'block ' : ''}${shape}${fillColor === undefined ? ' bg-primary' : ''}`}
        style={{
          ...(fillColor === undefined ? {} : { backgroundColor: fillColor }),
          ...(determinate ? { width: `${percent}%` } : {}),
          ...fillStyle,
        }}
      />
      {children}
    </Tag>
  )
}
