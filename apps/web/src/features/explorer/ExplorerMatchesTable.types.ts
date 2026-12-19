/**
 * Types publics d'ExplorerMatchesTable : les props du tableau, la liste tenue par le serveur et la bannière d'équipe.
 * `ExplorerServerList` est réexporté par `ExplorerMatchesTable.tsx`, le chemin que lisent les consommateurs.
 */
import type { ReactNode } from 'react'
import type { ColumnDef, SortingState } from '@tanstack/react-table'

import type { ExplorerMatchRow } from '@/lib/api/types'
import type { ContextDescriptor, MatchNavFilterSpec } from '@/lib/match-nav/navContext'

/**
 * Tri et pagination TENUS PAR LE SERVEUR : la liste n'est pas chargée d'un coup (liste des temps forts de
 * Médias, une ligne par moment et plusieurs moments par match). Le tableau rend la page reçue ; un clic sur
 * un en-tête ou sur une flèche de page appelle le consommateur, qui relit une autre page.
 */
export interface ExplorerServerList {
  /** Page affichée, à partir de 1. */
  page: number
  pageSize: number
  /** Nombre total de lignes, toutes pages. */
  total: number
  onPageChange: (page: number) => void
  sorting: SortingState
  onSortingChange: (next: SortingState) => void
  /** Colonnes que le serveur sait trier (ids de colonne) : les autres ont un en-tête passif. */
  sortableColumnIds: readonly string[]
}

/** Bannière d'équipe affichée en 1ère ligne du thead (variant ally/enemy).
 *  Couleur pleine (flat) color-mix sur token team-ally / team-enemy,
 *  configurable par les réglages d'accessibilité du joueur. Utilisé en mode
 *  Joueur pour distinguer les tableaux "matchs où la cible était alliée" vs
 *  "ennemie". */
export interface TeamBanner {
  variant: 'ally' | 'enemy'
  label: string
}

/** Lien « Rejeu » ouvert sur un INSTANT du match (cf. `ExplorerMatchesTableProps.replayLink`). */
export interface ExplorerReplayLink {
  label: string
  search: (row: ExplorerMatchRow) => { t: string; clock: 'match' | 'film' } | undefined
}

export interface ExplorerMatchesTableProps {
  rows: ExplorerMatchRow[]
  playerSlug: string
  teamBanner?: TeamBanner
  /** Descriptor typé propagé dans le matchNavContext (Phase 2c) — détermine
   *  le label compact "Matchs <ctx> X/Y" affiché dans la nav bar de la page
   *  match-view. Si undefined, pas de label spécifique (fallback Q25 global). */
  contextDescriptor?: ContextDescriptor
  /** filterSpec explicite à propager dans le matchNavContext (Phase 4). Quand
   *  fourni, prime sur la dérivation depuis le soloFilterStore — permet à
   *  l'Explorer de piloter la nav contextuelle depuis SES filtres locaux (et
   *  non le store global, vide en contexte Explorer). Les tables mode Joueur
   *  ne le passent pas → fallback soloFilterStore inchangé. */
  filterSpecOverride?: MatchNavFilterSpec
  /** Forcer l'affichage du bloc pagination même si rows.length ≤ PAGE_SIZE.
   *  Utile en mode Joueur (tableaux ally/enemy) pour rendre la pagination
   *  toujours visible indépendamment du volume de données. */
  alwaysShowPagination?: boolean
  /** Taille de page initiale (par défaut PAGE_SIZE=20). Quand inférieure à
   *  PAGE_SIZE, un bouton "Voir tout" est affiché pour passer au mode plein
   *  (PAGE_SIZE). Mode Joueur Explorer utilise 10 pour réduire la densité. */
  defaultPageSize?: number
  /** Visibilité des colonnes (état TanStack). Clé = id de colonne (accessorKey,
   *  ou 'open' pour la 1re colonne), valeur `false` = masquée. Permet à un
   *  consommateur (ex. vue comparaison session en panneaux 50%) de réduire le set
   *  de colonnes SANS dupliquer le tableau ni changer le style. Défaut : toutes
   *  visibles (aucun impact sur la page Explorer). */
  columnVisibility?: Record<string, boolean>
  /** Colonnes SUPPLÉMENTAIRES injectées par le consommateur, insérées juste après
   *  la colonne d'id `extraColumnsAfterId` (ou en fin si absent/non trouvé). Permet
   *  à la vue session d'ajouter une colonne « Δ rang » SANS l'exposer sur la page
   *  Explorer (qui ne passe pas cette prop). Défaut : aucune. */
  extraColumns?: ColumnDef<ExplorerMatchRow>[]
  extraColumnsAfterId?: string
  /** Colonnes posées AVANT toutes les autres (case à cocher d'une liste de moments). Défaut : aucune. */
  leadingColumns?: ColumnDef<ExplorerMatchRow>[]
  /** Classe ajoutée à la ligne d'une donnée (ligne choisie : fond teinté). Défaut : aucune. */
  rowClassName?: (row: ExplorerMatchRow) => string | undefined
  /** Active le tri CLIENT par clic sur les en-tetes, sur TOUTES les colonnes
   *  (getSortedRowModel TanStack). Le tableau possede son propre etat de tri
   *  (defaut : date descendante, comme l'ordre backend — surchargeable via
   *  `defaultSort`). Chaque colonne trie sur sa valeur SOUS-JACENTE (numerique /
   *  timestamp / alpha / champ brut), jamais le libelle formate. Toutes les lignes
   *  du scope doivent etre chargees d'un coup (cap 10000 en mode Matchs) — le tri
   *  est purement client. Cas extreme : si un scope depasse 10000 matchs, seules
   *  les 10000 plus recentes sont chargees donc triees (le compteur affiche le
   *  vrai total) — aucune regression vs l'existant, non corrige.
   *  (I16) Activé par TOUS les consommateurs actuels (mode Matchs, mode Joueur
   *  ally/ennemi, vue session, onglet Progression, Carrière « Matchs marquants »).
   *  Absent/false → en-tetes statiques, aucun tri (comportement legacy conservé
   *  pour tout futur consommateur qui ne le passerait pas explicitement). */
  sortable?: boolean
  /** État de tri INITIAL quand `sortable` est actif (défaut : date descendante,
   *  cf. `sortable`). Permet à un consommateur dont les lignes ne sont PAS
   *  triées date-desc côté backend de préserver son ordre initial une fois le
   *  tri client activé : `[]` conserve l'ordre serveur tel quel (ex. Carrière
   *  "Matchs marquants" — listes best/worst curées par score, pas par date) ;
   *  `[{ id: 'start_time', desc: false }]` reproduit un ordre chronologique
   *  ASC déjà appliqué en amont (ex. vue session). Sans effet si `sortable`
   *  est absent/false (aucune colonne triable → getSortedRowModel no-op). */
  defaultSort?: SortingState
  /** Contenu injecté à GAUCHE du pied de tableau, à la place du compteur
   *  « N matchs trouvés » (fallback). Quand fourni : le pied devient visible même
   *  sans pagination (permet à l'Explorer d'y ancrer le bouton Export CSV, visible
   *  aussi pour les scopes ≤ PAGE_SIZE). Les autres consommateurs (mode Joueur
   *  ally/ennemi, vue session) ne le passent pas → compteur conservé, pied visible
   *  ssi pagination (rendu inchangé). */
  footerLeadingSlot?: ReactNode
  /** Tri et pagination du serveur (cf. `ExplorerServerList`). Absent : tri et pagination clients. Avec lui,
   *  `rows` est la page reçue, `sortable` reste à passer, et les surlignages de décile sont éteints : un
   *  décile calculé sur une page ne dit rien du périmètre. */
  server?: ExplorerServerList
  /** Fait de l'icône « Rejeu » le lien d'un INSTANT du match (liste de moments) : `search` rend l'instant où
   *  ouvrir le rejeu pour cette ligne, `label` le nom du lien. Absent : le lien ouvre le rejeu au début. */
  replayLink?: ExplorerReplayLink
}
