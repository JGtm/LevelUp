/**
 * Route /players/$playerSlug/ascension — layout Ascension à 4 onglets.
 *
 * Routes enfants :
 *   - /ascension               → onglet « Profil » (index)
 *   - /ascension/progresser    → onglet « Progresser »
 *   - /ascension/parcours      → onglet « Parcours »
 *   - /ascension/tactique      → onglet « Tactique »
 * Les anciennes adresses objectifs, coaching et realisations redirigent vers progresser et parcours.
 */
import { createFileRoute } from '@tanstack/react-router'
import { AscensionLayout } from '@/features/ascension/AscensionLayout'
import { RouteCapabilityGate } from '@/lib/capabilities/RouteCapabilityGate'

export const Route = createFileRoute('/{-$lang}/t/$titleSlug/players/$playerSlug/ascension')({
  // Ascension (profil, objectifs, parcours) s'appuie sur le rating LUSR ⇒ gate `lusr`
  // sur le layout (couvre les onglets enfants via l'Outlet).
  component: () => (
    <RouteCapabilityGate capability="lusr">
      <AscensionLayout />
    </RouteCapabilityGate>
  ),
})
