/**
 * Logique pure de l'orientation d'escouade (six dimensions du Profil) : une ligne par dimension avec la
 * valeur de l'escouade et un repère par membre mesuré, la dimension à travailler et la dimension forte
 * marquées par un texte, les membres sans profil listés à part. Les libellés de dimension arrivent résolus
 * par le serveur.
 */
import type { PositionRowData } from '@/components/charts/PositionRows'
import type { SquadOrientation } from '@/lib/api/types'

export interface OrientationTexts {
  /** Marque de la dimension à travailler. */
  work: string
  /** Marque de la dimension forte. */
  strong: string
  /** Phrase d'une ligne : libellé et valeur de l'escouade. */
  squadTip: (vars: { label: string; value: string }) => string
  /** Phrase d'un membre : joueur et valeur. */
  memberTip: (vars: { player: string; value: string }) => string
  /** Phrase d'une ligne sans valeur d'escouade. */
  notRankedTip: (vars: { label: string }) => string
}

export interface OrientationView {
  rows: PositionRowData[]
  /** Membres mesurés sur au moins une dimension (ceux qui ont un point), avec leur couleur, dans l'ordre servi. */
  members: { key: string; name: string; color: string }[]
  /** Membres sans valeur sur aucune dimension (profil en construction), dans l'ordre servi. */
  unmeasured: string[]
  /** Faux quand aucune dimension n'a de valeur d'escouade. */
  measured: boolean
}

const memberName = (m: { gamertag?: string; xuid: string }) => m.gamertag || m.xuid

export function buildOrientationView(
  orientation: SquadOrientation | undefined,
  texts: OrientationTexts,
  format: (value: number) => string,
  /** Couleur CSS d'un joueur sur la page (`useSquadPlayerPalette`). */
  inkOf: (gamertag: string) => string,
): OrientationView {
  const dims = orientation?.dimensions ?? []
  const rows = dims.map<PositionRowData>((d) => {
    const members = (d.members ?? []).filter((m) => m.value != null)
    const badge = d.key === orientation?.axis ? texts.work : d.key === orientation?.strongest ? texts.strong : undefined
    const memberTips = members.map((m) => texts.memberTip({ player: memberName(m), value: format(m.value as number) }))
    const head =
      d.value == null
        ? texts.notRankedTip({ label: d.label })
        : texts.squadTip({ label: d.label, value: format(d.value) })
    return {
      key: d.key,
      label: d.label,
      position: d.value,
      previous: null,
      valueText: d.value == null ? '' : format(d.value),
      tooltip: [head, ...memberTips].join(' ; '),
      badge,
      markers: members.map((m, i) => ({
        key: m.xuid || String(i),
        position: m.value as number,
        tooltip: texts.memberTip({ player: memberName(m), value: format(m.value as number) }),
        color: inkOf(memberName(m)),
      })),
    }
  })
  // Un membre est « en construction » s'il n'a de valeur sur aucune dimension.
  const byMember = new Map<string, { name: string; measured: boolean }>()
  for (const d of dims) {
    for (const m of d.members ?? []) {
      const known = byMember.get(m.xuid)
      byMember.set(m.xuid, { name: known?.name ?? memberName(m), measured: (known?.measured ?? false) || m.value != null })
    }
  }
  return {
    rows,
    members: [...byMember].filter(([, m]) => m.measured).map(([key, m]) => ({ key, name: m.name, color: inkOf(m.name) })),
    unmeasured: [...byMember.values()].filter((m) => !m.measured).map((m) => m.name),
    measured: dims.some((d) => d.value != null),
  }
}
