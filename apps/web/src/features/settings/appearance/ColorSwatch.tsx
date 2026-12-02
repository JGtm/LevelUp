/**
 * ColorSwatch — pastille d'un jeton de couleur sémantique, avec sa légende.
 *
 * `swatchText` : légende affichée sous la pastille quand elle diffère du libellé accessible
 * (ex. « 1 » sous la pastille, « Joueurs d'escouade 1 » pour le lecteur d'écran). Par défaut la
 * légende EST le libellé.
 */
import { tokenCssVar } from '@/lib/accessibility'

interface ColorSwatchProps {
  token: string
  label: string
  swatchText?: string
}

export function ColorSwatch({ token, label, swatchText }: ColorSwatchProps) {
  return (
    <div className="flex flex-col items-center gap-1">
      <div
        className="h-7 w-7 rounded-full border border-border shadow-sm"
        style={{ backgroundColor: tokenCssVar(token as Parameters<typeof tokenCssVar>[0]) }}
        aria-label={label}
        title={label}
      />
      <span className="text-[9px] text-muted-foreground leading-none">{swatchText ?? label}</span>
    </div>
  )
}
