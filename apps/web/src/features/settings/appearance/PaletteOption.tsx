/**
 * PaletteOption — une des palettes de couleurs au choix, en bouton radio. Partagée entre l'onglet
 * Accessibilité des Réglages et le bloc « Affichage » de l'assistant de premier lancement.
 */
import type { ColorPalette } from '@/stores/settingsDraftStore'

interface PaletteOptionProps {
  value: ColorPalette
  label: string
  description: string
  selected: boolean
  onSelect: (v: ColorPalette) => void
}

export function PaletteOption({ value, label, description, selected, onSelect }: PaletteOptionProps) {
  return (
    <label
      className={`flex cursor-pointer items-start gap-3 rounded-lg border p-4 transition-colors ${
        selected ? 'border-primary bg-primary/5' : 'border-border hover:border-border/80'
      }`}
    >
      <input
        type="radio"
        name="colorPalette"
        value={value}
        checked={selected}
        onChange={() => onSelect(value)}
        className="mt-1 accent-primary"
      />
      <div>
        <p className="text-sm font-medium text-foreground">{label}</p>
        <p className="mt-0.5 text-xs text-muted-foreground">{description}</p>
      </div>
    </label>
  )
}
