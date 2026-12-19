/**
 * OutlineColorPicker — choix de la couleur d'équipe (cerne Halo) parmi les couleurs du jeu, ou la
 * couleur de la palette (`null`). Partagé entre l'onglet Accessibilité des Réglages et le bloc
 * « Affichage » de l'assistant de premier lancement.
 */
import { HALO_OUTLINE_COLORS } from '@/lib/halo/outline-colors'
import type { Locale } from '@/lib/i18n/locale'

interface OutlineColorPickerProps {
  label: string
  value: string | null
  defaultLabel: string
  onChange: (id: string | null) => void
  locale: Locale
}

export function OutlineColorPicker({ label, value, defaultLabel, onChange, locale }: OutlineColorPickerProps) {
  const selected = HALO_OUTLINE_COLORS.find((c) => c.id === value)
  const selectedName = selected ? selected.name[locale] : null

  return (
    <div className="space-y-2">
      <div className="flex items-center gap-2">
        <p className="text-sm font-medium text-foreground">{label}</p>
        {selectedName && <span className="text-xs text-muted-foreground">— {selectedName}</span>}
      </div>
      <div className="flex flex-wrap gap-2">
        {/* Swatch "défaut palette" */}
        <button
          type="button"
          title={defaultLabel}
          aria-label={defaultLabel}
          aria-pressed={value === null}
          onClick={() => onChange(null)}
          className={`flex h-8 w-8 items-center justify-center rounded-full border-2 text-xs transition-all ${
            value === null
              ? 'border-primary bg-primary/10 text-primary scale-110 shadow-md'
              : 'border-border text-muted-foreground hover:border-border/60'
          }`}
        >
          —
        </button>

        {HALO_OUTLINE_COLORS.map((color) => {
          const name = color.name[locale]
          const isSelected = value === color.id
          return (
            <button
              key={color.id}
              type="button"
              title={name}
              aria-label={name}
              aria-pressed={isSelected}
              onClick={() => onChange(isSelected ? null : color.id)}
              className={`h-8 w-8 rounded-full border-2 transition-all ${
                isSelected
                  ? 'scale-110 border-on-scrim shadow-lg ring-2 ring-on-scrim/40'
                  : 'border-transparent hover:scale-105 hover:border-on-scrim/30'
              }`}
              style={{ backgroundColor: color.hex }}
            />
          )
        })}
      </div>
    </div>
  )
}
