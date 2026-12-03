/**
 * MatchHeader.onImage — les classes du bandeau d'en-tête du match, qui pose son texte sur l'image de la carte.
 *
 * Le bandeau est SOMBRE dans les deux thèmes (image sous voile `scrim`, texte `on-scrim`) : ces classes ne
 * suivent donc pas le thème de la page. Une classe de couleur de thème (`text-foreground`, `border-border`) posée
 * sur le bandeau y serait illisible en thème clair ; un bouton du bandeau n'en porte aucune.
 */

/** Texte secondaire sur le bandeau : jamais sous 75 % d'opacité, pour rester lisible sur le voile. */
export const ON_IMAGE_MUTED_CLASS = 'text-on-scrim/75'

/** Filet entre deux zones du bandeau. */
export const ON_IMAGE_RULE_CLASS = 'border-on-scrim/10'

/** Pastille d'attente de la génération du rejeu posée sur le bandeau : texte clair sur voile, comme le reste du bandeau. */
export const ON_IMAGE_PENDING_CHIP_CLASS =
  'inline-flex h-9 items-center gap-2 rounded-md border border-dashed border-on-scrim/30 bg-scrim/70 px-2.5 text-xs italic text-on-scrim/90'

type OnImageButtonSize = 'md' | 'sm'
type OnImageButtonTone = 'neutral' | 'destructive'

const BUTTON_BASE =
  'inline-flex items-center justify-center rounded-md border bg-scrim/45 transition-colors hover:bg-scrim/70 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring disabled:pointer-events-none disabled:opacity-40'

const BUTTON_TONES: Record<OnImageButtonTone, string> = {
  neutral: 'border-on-scrim/20 text-on-scrim',
  destructive: 'border-destructive/50 text-destructive',
}

const ICON_BUTTON_SIZES: Record<OnImageButtonSize, string> = { md: 'h-9 w-9', sm: 'h-8 w-8' }

/** Bouton carré du bandeau (36 px, 32 px dans la barre repliée), au contour de l'en-tête d'avant. */
export function onImageIconButtonClass(size: OnImageButtonSize, tone: OnImageButtonTone = 'neutral'): string {
  return `${BUTTON_BASE} ${BUTTON_TONES[tone]} ${ICON_BUTTON_SIZES[size]}`
}

/** Bouton à libellé du bandeau (« Générer le rejeu »), de la hauteur des boutons carrés. */
export function onImageTextButtonClass(size: OnImageButtonSize): string {
  return `${BUTTON_BASE} ${BUTTON_TONES.neutral} ${size === 'md' ? 'h-9' : 'h-8'} gap-2 px-3 text-sm font-medium`
}
