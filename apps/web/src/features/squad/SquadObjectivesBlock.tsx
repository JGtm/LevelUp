/**
 * SquadObjectivesBlock — « Objectifs d'escouade », sous le bandeau de chiffres, commun à tous les onglets.
 *
 * Si la composition courante correspond à une escouade enregistrée, le bloc montre ses objectifs
 * (`SquadObjectivesCard`). Sinon, il propose d'enregistrer la composition comme escouade.
 *
 * Identité d'escouade : roster clé xuid (cf. backend Phase C). La sélection de coéquipiers (hors joueur
 * courant) est appariée au roster exact d'une escouade.
 */
import { useMemo } from 'react'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import { EmptyStateNotice } from '@/components/ui/empty-state'
import { QueryErrorNotice } from '@/components/ui/query-error-notice'
import { SectionCard } from '@/components/ui/section-card'
import { apiErrorMessage } from '@/lib/api/client'
import { useCanWritePlayer } from '@/lib/players/playerWriteAccess'
import type { SquadWithMembers } from '@/lib/prestige'
import { useAppShellStore } from '@/stores/appShellStore'
import { useCreateSquad, useMySquads, useSquadOrientation } from '@/features/prestige/hooks/useSquads'
import { useSquadContext } from './SquadContext'
import { SquadObjectivesCard } from './SquadObjectivesCard'
import { SquadOrientationRows } from './SquadOrientationRows'
import { findSquadByRoster } from './squadRoster'
import { getSquadObjectivesText, type SquadObjectivesText } from './squadObjectivesStrings'

export function SquadObjectivesBlock() {
  const { selectedRows, playerSlug, currentPlayerXuid } = useSquadContext()
  const locale = useAppShellStore((s) => s.locale)
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const t = getSquadObjectivesText(locale)

  const selectionXuids = useMemo(
    () => selectedRows.map((r) => r.xuid).filter((x): x is string => !!x),
    [selectedRows],
  )
  const { data: mySquads } = useMySquads(playerSlug)
  const createSquad = useCreateSquad(playerSlug)
  // Profil d'un ami (lecture seule) : une escouade enregistrée se consulte, rien ne s'enregistre.
  const readOnly = !useCanWritePlayer(playerSlug)

  // Escouade dont le roster hors joueur courant == sélection (exact), par le helper partagé avec
  // useSquadPresets ; le viewer est exclu par son XUID absolu, pas par le slug.
  const matched = useMemo<SquadWithMembers | null>(
    () => findSquadByRoster(mySquads?.squads, selectionXuids, currentPlayerXuid),
    [mySquads, selectionXuids, currentPlayerXuid],
  )

  // Profil en lecture seule sans escouade enregistrée : rien à consulter ni à enregistrer.
  if (readOnly && !matched && selectionXuids.length > 0) return null
  // Sans coéquipier, le bloc reste là : état vide pointillé.
  if (selectionXuids.length === 0) {
    return (
      <SectionCard title={t.title} label={t.title}>
        <div className="p-3" data-testid="squad-objectives-no-teammate">
          <EmptyStateNotice size="compact" title={t.noTeammateTitle} description={t.noTeammateDescription} />
        </div>
      </SectionCard>
    )
  }

  if (matched) {
    return (
      <SquadObjectivesCard
        squadId={matched.squad.id}
        playerSlug={playerSlug}
        titleSlug={titleSlug}
        t={t}
        context={<SquadContextLine squadId={matched.squad.id} name={matched.squad.name} playerSlug={playerSlug} t={t} />}
      />
    )
  }

  const onSave = () => {
    const members = selectedRows.filter((r) => r.xuid).map((r) => ({ xuid: r.xuid as string, gamertag: r.gamertag }))
    createSquad.mutate(
      { name: selectedRows.map((r) => r.gamertag).join(' + '), created_by: playerSlug, members },
      {
        onSuccess: () => toast.success(t.saveSuccess),
        onError: (err) => toast.error(apiErrorMessage(err) ?? t.saveError),
      },
    )
  }
  return (
    <section className="flex items-center justify-between gap-3 rounded-lg border border-border bg-card p-3">
      <p className="text-sm text-muted-foreground">{t.title}</p>
      <Button size="sm" onClick={onSave} disabled={createSquad.isPending}>
        {createSquad.isPending ? t.saving : t.saveCta}
      </Button>
    </section>
  )
}

// Nom de l'escouade, puis son orientation sur les six dimensions du Profil.
function SquadContextLine({ squadId, name, playerSlug, t }: { squadId: string; name: string; playerSlug: string; t: SquadObjectivesText }) {
  const { data, isError, refetch } = useSquadOrientation(squadId, playerSlug)
  return (
    <div className="space-y-3">
      <p className="truncate text-xs text-muted-foreground">{t.saved(name)}</p>
      {isError ? (
        <QueryErrorNotice title={t.orientationErrorTitle} retryLabel={t.retry} onRetry={() => void refetch()} testId="squad-orientation-error" />
      ) : (
        <SquadOrientationRows orientation={data} t={t} />
      )}
    </div>
  )
}
