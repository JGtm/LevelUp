/**
 * tacticalLogic — la logique PURE des cartes jouées et du périmètre de l'onglet Tactique.
 *
 * Aucun composant, aucun hook, aucune I/O : le tri, l'état sous plancher, la barre
 * victoires / défaites et le contexte de filtre se testent seuls. Les composants ne font
 * que rendre ce que ces fonctions décident (règle du dépôt : pas de logique métier dans un
 * composant React).
 *
 * LE PLANCHER N'EST PAS RECALCULÉ ICI. Le serveur publie `sous_plancher` par carte et
 * `plancher_matchs` pour la page : refaire la comparaison côté client donnerait deux
 * vérités sur « cette carte est-elle lisible ? », qui divergeraient au premier ajustement
 * du seuil. Le client LIT le verdict et NOMME le seuil, il n'en juge pas.
 */
import { EXPERIENCE_TO_CASCADE } from '@/features/_shared/experienceCascade'
import type {
  FilterContextInput,
  SessionLabelEntry,
  TacticalMapCard,
} from '@/lib/api/types'
import { stripSessionCountSuffix } from '@/lib/sessions/sessionLabels'

import type { TacticalScope } from './tacticalScope'

/** Parts de la barre de résultats, en fraction de 0 à 1. Leur somme vaut au plus 1. */
export interface BarreResultats {
  victoires: number
  defaites: number
  /** Le reste : nuls, abandons, résultat inconnu. Peint en neutre, jamais en V ni en D. */
  autres: number
}

/**
 * trierCartes — les cartes JOUÉES, de la plus jouée à la moins jouée (décision produit
 * §1 du plan). À nombre de matchs égal, l'ordre est celui du NOM, pour que deux affichages
 * du même jeu de données ne se présentent jamais dans deux ordres différents.
 *
 * Ne filtre RIEN : une carte sous le plancher reste affichée (le joueur doit voir qu'il y
 * a joué), dans le repli de la colonne des cartes, non ouvrable.
 */
export function trierCartes(cartes: readonly TacticalMapCard[]): TacticalMapCard[] {
  return [...cartes].sort((a, b) => {
    if (b.matchs !== a.matchs) return b.matchs - a.matchs
    return nomCarteBrut(a).localeCompare(nomCarteBrut(b))
  })
}

/** estOuvrable — une carte s'ouvre si le SERVEUR ne l'a pas classée sous le plancher. */
export function estOuvrable(carte: TacticalMapCard): boolean {
  return !carte.sous_plancher
}

/**
 * barreResultats — les trois parts de la barre victoires / défaites / reste.
 *
 * DEUX PROTECTIONS, chacune contre un affichage qui mentirait :
 *   - `matchs <= 0` rend une barre VIDE plutôt qu'une division par zéro ;
 *   - `victoires + défaites > matchs` (contrat incohérent) normalise sur leur SOMME au
 *     lieu de laisser la barre déborder de son cadre : mieux vaut une proportion juste
 *     entre les deux camps qu'une barre qui sort de la vignette.
 * Le cas nominal est l'inverse : la somme est INFÉRIEURE aux matchs (nuls, abandons,
 * résultat inconnu), et c'est `autres` qui porte l'écart.
 */
export function barreResultats(carte: TacticalMapCard): BarreResultats {
  const victoires = Math.max(0, carte.victoires)
  const defaites = Math.max(0, carte.defaites)
  const matchs = Math.max(0, carte.matchs)
  if (matchs === 0) return { victoires: 0, defaites: 0, autres: 0 }
  const denominateur = Math.max(matchs, victoires + defaites)
  const partV = victoires / denominateur
  const partD = defaites / denominateur
  return { victoires: partV, defaites: partD, autres: Math.max(0, 1 - partV - partD) }
}

/**
 * libelleExplorateur — la valeur `?maps=` du lien d'une vignette vers l'Explorateur : le LIBELLÉ
 * CANONIQUE de la carte (`map_filter_key`, résolu côté Go par la règle même de l Explorateur,
 * `platform/duckdb/map_labels.go`), à défaut le nom du registre — la chaîne que l Explorateur compare,
 * telle quelle, quelle que soit la langue de la page : c est une valeur de filtre, pas le libellé
 * affiché (`map_label`, qui suit la langue).
 */
export function libelleExplorateur(carte: TacticalMapCard): string {
  return carte.map_filter_key
}

/**
 * nomCarte — le nom AFFICHÉ d une carte : `map_label`, que le serveur résout dans la langue de la
 * requête (repli `en`) depuis `asset_translations` ; à défaut, l identifiant de la carte.
 */
export function nomCarte(carte: TacticalMapCard): string {
  return carte.map_label.trim() !== '' ? carte.map_label : carte.map_id
}

/** Le nom de la carte dans la langue de la requête (repli compris), ou l identifiant : la clé de tri. */
function nomCarteBrut(carte: TacticalMapCard): string {
  return carte.map_name.trim() !== '' ? carte.map_name : carte.map_id
}

/**
 * contexteFiltre — le `FilterContextInput` que la barre L2 produit, et que le
 * client fait résoudre en `match_ids` par `/filters/match-ids`.
 *
 * C'EST LA MÊME RÉSOLUTION QUE L'OMNIBAR ET QUE L'EXPLORATEUR, et c'est tout
 * l'intérêt : le périmètre de l'onglet est calculé par le pipeline qui sait lire les
 * SESSIONS (base joueur), là où les requêtes shared du lecteur tactique ne le
 * peuvent pas. C'est ce qui fait MARCHER le filtre de session ici.
 *
 * `filter_mode` suit la SÉLECTION, pas un réglage : dès qu'une session est épinglée,
 * le mode est `sessions` et la période cesse de décider — exactement la règle du
 * backend (`splitTemporalFiltered` applique le filtre de session dès qu'il y en a
 * une, quel que soit `filter_mode`). Les deux doivent dire la même chose, sinon
 * l'écran annonce une période que le serveur n'applique pas.
 */
export function contexteFiltre(scope: TacticalScope): FilterContextInput {
  const sessions = scope.sessions.filter((s) => s.trim() !== '')
  const ctx: FilterContextInput = {
    filter_mode: sessions.length > 0 ? 'sessions' : 'period',
    period: {
      start_date: scope.debut || null,
      end_date: scope.fin || null,
    },
    sessions: { picked_sessions: sessions, gap_minutes: 120 },
    cascade: {
      experience_types: EXPERIENCE_TO_CASCADE[scope.experience],
      playlists: scope.playlists,
      modes: scope.modes,
      maps: [],
    },
  }
  if (scope.vue !== 'all') ctx.match_context = scope.vue
  return ctx
}

/**
 * sessionsHorsListe — les sessions ÉPINGLÉES que la liste courante ne propose pas.
 *
 * Le cas qui compte n'est pas le zombie de synchronisation (un compte de matchs qui a
 * bougé, remappé par `reconcileSquadSessionLabels`) : c'est le CHANGEMENT DE CONTEXTE.
 * Une session SOLO épinglée, puis un coéquipier ajouté, et la liste proposée devient
 * celle des sessions d'escouade — le label épinglé n'y figure plus, sans avoir rien
 * perdu de sa validité. Le dire est la seule sortie honnête : le retirer élargirait le
 * périmètre d'une soirée à l'historique entier, en silence.
 *
 * L'identité d'un label est sa forme SANS le compte (`stripSessionCountSuffix`), la même
 * que celle de la réconciliation — deux notions d'identité donneraient deux verdicts.
 */
export function sessionsHorsListe(
  epinglees: readonly string[],
  proposees: readonly SessionLabelEntry[],
): string[] {
  if (epinglees.length === 0 || proposees.length === 0) return []
  const cles = new Set(proposees.map((s) => stripSessionCountSuffix(s.label)))
  return epinglees.filter((l) => !cles.has(stripSessionCountSuffix(l)))
}
