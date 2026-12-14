/**
 * Figure — un chiffre d'un bloc d'Ascension : libellé discret au-dessus, valeur dessous.
 * `large` agrandit la valeur (palier du profil) ; `testId` repère la figure dans les tests.
 */
export function Figure({
  label,
  value,
  testId,
  large = false,
}: {
  label: string
  value: string
  testId?: string
  large?: boolean
}) {
  return (
    <div data-testid={testId}>
      <p className="text-xs text-muted-foreground">{label}</p>
      <p className={large ? 'text-base font-medium text-foreground' : 'text-sm font-medium tabular-nums text-foreground'}>
        {value}
      </p>
    </div>
  )
}
