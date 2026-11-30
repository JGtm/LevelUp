/**
 * Switch — L'INTERRUPTEUR d'un panneau de réglages : un rail et sa pastille. `mixed` est l'état d'un maître dont une partie
 * seulement est allumée. Jetons sémantiques seulement (`primary`, `muted`, `border`) : il suit le thème.
 */

export function Switch({
  checked, label, onChange, disabled = false, title,
}: {
  checked: boolean | 'mixed'
  label: string
  onChange: () => void
  disabled?: boolean
  title?: string
}) {
  const on = checked === true
  const mixed = checked === 'mixed'
  return (
    <button
      type="button"
      role="switch"
      aria-checked={checked}
      aria-label={label}
      title={title}
      disabled={disabled}
      onClick={onChange}
      className={`flex h-4 w-7 shrink-0 cursor-pointer items-center rounded-full border px-[2px] transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40 disabled:cursor-not-allowed ${
        on ? 'border-primary bg-primary' : mixed ? 'border-primary bg-primary/45' : 'border-border bg-muted'
      }`}
    >
      {/* LA COURSE EST CALCULÉE : 28 px de rail, 2 px de bordure et 4 px de retrait, soit 22 px utiles ; la pastille
          en prend 12 et en parcourt 10 (ou 5, à mi-course, pour l'état mixte). */}
      <span
        aria-hidden
        className={`h-3 w-3 rounded-full transition-transform duration-150 ${
          on ? 'translate-x-[10px] bg-primary-foreground' : mixed ? 'translate-x-[5px] bg-primary' : 'translate-x-0 bg-muted-foreground'
        }`}
      />
    </button>
  )
}
