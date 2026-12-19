/** TendancesWeaponOthersButton — le bouton « Autres armes (N) » qui plie et déplie la fin de la liste des armes. */

interface TendancesWeaponOthersButtonProps {
  label: string
  expanded: boolean
  onToggle: () => void
}

export function TendancesWeaponOthersButton({ label, expanded, onToggle }: TendancesWeaponOthersButtonProps) {
  return (
    <button
      type="button"
      aria-expanded={expanded}
      onClick={onToggle}
      className="flex items-center gap-1 text-xs font-medium text-muted-foreground hover:text-foreground"
      data-testid="tendances-weapons-others"
    >
      <svg
        xmlns="http://www.w3.org/2000/svg"
        width="16"
        height="16"
        viewBox="0 0 24 24"
        fill="none"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden="true"
        className={`transition-transform ${expanded ? 'rotate-180' : ''}`}
      >
        <polyline points="6 9 12 15 18 9" />
      </svg>
      {label}
    </button>
  )
}
