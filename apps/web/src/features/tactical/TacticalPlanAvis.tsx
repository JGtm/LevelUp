/**
 * TacticalPlanAvis — ce qui se pose SUR le fond du plan selon l'état de sa lecture, jamais À LA PLACE
 * du fond : l'avis (échec, carte hors du filtre, plan vide) et l'indicateur de lecture (premier
 * chargement, « Mise à jour… »).
 */
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { Spinner } from '@/components/ui/spinner'

import type { TacticalText } from './i18n'
import type { EtatDuPlan } from './plan.logic'

/**
 * AvisSurLeFond — le message posé SUR le fond, jamais à sa place : l'échec (composition impossible
 * ou panne), la carte hors du filtre, ou l'état vide du plan (`children`, un titre seul).
 */
export function AvisSurLeFond({
  t,
  etat,
  inconnus,
  estompe,
  children,
}: {
  t: TacticalText
  etat: EtatDuPlan
  inconnus: string[] | null
  estompe: string
  children: string | null
}) {
  if (etat === 'echec') {
    return (
      <div className="absolute inset-0 grid place-items-center p-3" data-testid="tactical-plan-avis">
        {inconnus ? (
          <EmptyStateNotice
            title={t.unknownTeammateTitle}
            description={t.unknownTeammateDescription(inconnus.join(', '))}
            className="bg-card"
          />
        ) : (
          <p className="rounded-md border border-border bg-card px-2.5 py-1.5 text-center text-sm text-muted-foreground">
            {t.analysisErrorTitle}
          </p>
        )}
      </div>
    )
  }
  const titre = etat === 'hors_filtre' ? t.planEmptyNoMatchTitle : children
  if (!titre) return null
  return (
    <div
      className={`pointer-events-none absolute inset-0 grid place-items-center p-3${estompe}`}
      data-testid={etat === 'hors_filtre' ? 'tactical-carte-hors-filtre' : 'tactical-plan-vide'}
    >
      <p className="rounded-md border border-border bg-card px-2.5 py-1.5 text-center text-sm text-muted-foreground">{titre}</p>
    </div>
  )
}


/**
 * IndicateurDeLecture — ce qui se pose PAR-DESSUS le fond selon l'état de la lecture : l'indicateur
 * du premier chargement (visuel seul, sans texte d'attente : l'occupation est dite par `aria-busy`
 * sur le corps de la vue), ou la mention « Mise à jour… » : une relecture, ou un fond / un étage qui se prépare (`fondEnAttente`).
 * Jamais À LA PLACE du fond, ni un saut de mise en page : une pastille discrète dans l'angle haut gauche et un filet de 2 px en haut du
 * cadre, qui ne prennent aucune place (le plan précédent reste en dessous, atténué). Avec « réduire les animations », rien ne bouge.
 */
export function IndicateurDeLecture({ t, etat, fondEnAttente }: { t: TacticalText; etat: EtatDuPlan; fondEnAttente: boolean }) {
  if (etat === 'attente') {
    return (
      <div className="absolute inset-0 flex items-center justify-center" data-testid="tactical-analysis-pending">
        <Spinner />
      </div>
    )
  }
  if (etat === 'relecture' || fondEnAttente) {
    return (
      <>
        <div className="pointer-events-none absolute inset-x-0 top-0 z-[2] h-0.5 overflow-hidden" aria-hidden>
          <span className="block h-full w-1/3 animate-pulse bg-primary motion-reduce:animate-none" />
        </div>
        <p
          role="status"
          className="pointer-events-none absolute left-2 top-2 z-[2] inline-flex items-center gap-1.5 rounded-md border border-border bg-card/90 px-2 py-1 text-[11.5px] text-foreground shadow-sm"
          data-testid="tactical-analysis-updating"
        >
          <span className="h-2 w-2 animate-pulse rounded-full bg-primary motion-reduce:animate-none" aria-hidden />
          {t.analysisUpdating}
        </p>
      </>
    )
  }
  return null
}


/**
 * PastilleDEtage — l'étage coupé, dit sur le plan : une coupe active se voit panneau des réglages fermé. Une pastille sans infobulle, dans
 * l'angle bas gauche du cadre (le pavé de zoom est à droite, la mention « Mise à jour… » en haut) ; rien sans coupe.
 */
export function PastilleDEtage({ t, etage }: { t: TacticalText; etage: string | null }) {
  if (etage === null) return null
  return (
    <span
      className="pointer-events-none absolute bottom-2 left-2 z-[2] inline-flex h-[22px] items-center rounded-full border border-border bg-card/90 px-2.5 text-[11px] text-muted-foreground"
      data-testid="tactical-plan-etage-actif"
    >
      {t.settings.floorChip(etage)}
    </span>
  )
}
