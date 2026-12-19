/**
 * queries — les lectures TanStack Query de l'onglet Tactique.
 *
 * TROIS LECTURES, TROIS CLÉS, et elles ne s'invalident pas ensemble :
 *   - le PÉRIMÈTRE (les `match_id` de la sélection) dépend de la barre L2 ;
 *   - la GRILLE dépend du périmètre et de la composition ;
 *   - le FOND d'une carte ne dépend de rien : il est figé entre deux cuissons.
 *
 * ─── LE PÉRIMÈTRE EST RÉSOLU CÔTÉ CLIENT, COMME L'EXPLORATEUR ────────────────
 *
 * La barre produit un `FilterContextInput` ; `/filters/match-ids` le résout sur la
 * base JOUEUR (période OU sessions épinglées, contexte solo/escouade, cascade) et
 * rend les `match_id` ; l'onglet les poste en LISTE BLANCHE. Une seule définition du
 * périmètre dans l'app — et c'est la seule qui sache lire les sessions, que les
 * requêtes shared du lecteur tactique ne joignent pas.
 *
 * ─── UNE RELECTURE GARDE LA RÉPONSE PRÉCÉDENTE (retours rejeu L2, 2026-09-23) ──────
 *
 * Les trois lectures dont la clé porte l'empreinte d'un filtre (`hashFiltre(`) — périmètre,
 * grille, raster — déclarent `placeholderData: precedenteDuMemeJoueur(…)`. Sans lui, changer
 * de question ou cocher une session créait une clé SANS DONNÉE : la vue repassait par
 * « en attente » et démontait tout, fond de carte compris, avant de le reconstruire. Avec
 * lui, la réponse précédente reste affichée (`isPlaceholderData`) pendant la relecture, et
 * la vue dit qu'elle se met à jour. Garde-rail : `queriesPlaceholder.guard.test.ts`.
 * SEULE EXCEPTION : `useTacticalCellule` — les contributions d'une AUTRE cellule mentiraient.
 *
 * AU MÊME JOUEUR SEULEMENT (revue L2-R2) : la page reste montée quand le joueur change, et un
 * `keepPreviousData` nu gardait le périmètre du joueur A pendant la résolution de celui de B
 * — la liste de `match_id` de A partait alors sur les lectures de B, et la réponse
 * s'affichait comme celle de B.
 */
import { dbBusyRefetchInterval } from '@/lib/api/dbBusy'
import { useMemo, useRef } from 'react'
import { useQuery, useQueryClient, type QueryClient } from '@tanstack/react-query'

import { api } from '@/lib/api/client'
import type {
  FilterContextInput,
  FilterMatchIdsResponse,
  TacticalCelluleReponse,
  TacticalMapsBody,
  TacticalMapsPage,
  TacticalRaster,
  TacticalSequence,
  ReplayMapBackground,
} from '@/lib/api/types'
import { ANALYSIS_PENDING_REFETCH_MS } from '@/lib/analysis-pending/analysisPending.logic'
import { queryKeys } from '@/lib/query/keys'
import { SANS_BARRE_META } from '@/lib/query/sansBarre'
import { mapFrame, type MapFrame } from '@/lib/replay/heatPaint'
import { backgroundImagePath, hasVue3d, loadedBackground, type MapBackgroundImageVariant } from '@/lib/replay/mapBackgroundVariant'
import { useAppShellStore } from '@/stores/appShellStore'

import { causeDeLErreur } from './sequenceCause.logic'
import type { TacticalVies } from './vies.logic'

/** FNV-1a 32 bits — même algorithme que `useFiltersPreview` et `computeHash`. */
export function hashFiltre(valeur: unknown): string {
  const s = JSON.stringify(valeur) ?? ''
  let h = 0x811c9dc5
  for (let i = 0; i < s.length; i++) {
    h ^= s.charCodeAt(i)
    h = Math.imul(h, 0x01000193) >>> 0
  }
  return h.toString(16).padStart(8, '0')
}

/**
 * precedenteDuMemeJoueur — `keepPreviousData`, BORNÉ à la même portée : la réponse
 * précédente n'est gardée que si la requête précédente visait le même joueur, le même titre
 * (et, pour le raster, la même carte). Sinon, aucune donnée : la vue repasse par le premier
 * chargement, ce qui est vrai.
 *
 * `portee` = les éléments de la clé qui SUIVENT son nom, dans l'ordre des fabriques
 * `queryKeys.tactical*` : `[playerSlug, titleSlug]`, puis `mapId` pour le raster. Seule
 * l'empreinte du filtre (dernier élément) peut différer.
 */
function precedenteDuMemeJoueur(...portee: string[]) {
  return <T>(
    precedente: T | undefined,
    requete: { queryKey: readonly unknown[] } | undefined,
  ): T | undefined =>
    requete && portee.every((v, i) => requete.queryKey[i + 1] === v) ? precedente : undefined
}

/**
 * useTacticalMatchIDs — le PÉRIMÈTRE : les `match_id` de la sélection courante.
 *
 * Même endpoint et même pipeline que le bouton « Voir les matchs » de l'omnibar :
 * `match_context`, sessions, période et cascade y sont tous honorés. Une liste VIDE
 * est une réponse légitime (le filtre ne retient rien) et NON une absence de
 * réponse : les lectures qui la consomment servent alors une grille vide.
 *
 * UN ÉCHEC N'EST PAS AVALÉ. Il est journalisé ici puis propagé : l'appelant doit
 * pouvoir DIRE que la lecture a échoué, là où une résolution muette laissait la page
 * afficher « aucune carte » pour toujours.
 */
export function useTacticalMatchIDs(playerSlug: string, contexte: FilterContextInput) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  return useQuery({
    queryKey: queryKeys.tacticalMatchIDs(playerSlug, titleSlug, hashFiltre(contexte)),
    queryFn: async () => {
      try {
        return await api.post<FilterMatchIdsResponse>(
          `/players/${playerSlug}/filters/match-ids`,
          contexte,
        )
      } catch (err) {
        console.error('[tactique] résolution du périmètre en échec', err)
        throw err
      }
    },
    enabled: !!playerSlug,
    staleTime: 2 * 60 * 1000,
    // Un nouveau filtre garde l'ancien périmètre jusqu'à la réponse : sans lui, la liste
    // retombait à `null`, et la grille comme le raster repassaient par « en attente ».
    // Jamais celui d'un AUTRE joueur (cf. `precedenteDuMemeJoueur`).
    placeholderData: precedenteDuMemeJoueur(playerSlug, titleSlug),
  })
}

/**
 * useTacticalMaps — la grille des cartes jouées DANS LE PÉRIMÈTRE.
 *
 * POST : la liste de `match_id` ne tient pas dans une query string. La clé de cache
 * porte l'empreinte du périmètre ET de la composition — deux périmètres différents
 * ne doivent jamais se resservir l'un l'autre.
 *
 * `matchIDs` à `null` = le périmètre n'est pas encore résolu (ou une composition
 * n'est pas traduisible) : la requête N'EST PAS lancée, et l'appelant rend un état
 * d'ATTENTE — jamais un état vide, qui se lirait comme un résultat.
 *
 * Le corps est typé par le CONTRAT GÉNÉRÉ (`TacticalMapsBody`) : renommer un champ
 * côté Go doit casser `tsc` ici, pas se découvrir à l'exécution.
 */
export function useTacticalMaps(
  playerSlug: string,
  matchIDs: string[] | null,
  coequipiers: string[],
) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const locale = useAppShellStore((s) => s.locale)
  const corps: TacticalMapsBody = { match_ids: matchIDs ?? [], coequipiers }
  return useQuery({
    queryKey: queryKeys.tacticalMaps(playerSlug, titleSlug, hashFiltre(corps), locale),
    queryFn: () => api.post<TacticalMapsPage>(`/players/${playerSlug}/tactical/maps`, corps),
    enabled: !!playerSlug && matchIDs !== null,
    staleTime: 2 * 60 * 1000,
    // La grille précédente reste affichée pendant la relecture : les vignettes (fond et
    // mini-plan) ne sont plus démontées, et le titre de la carte du plan, qui lit le NOM
    // de la carte dans cette grille, ne retombe plus sur l'identifiant brut.
    placeholderData: precedenteDuMemeJoueur(playerSlug, titleSlug),
  })
}

/**
 * useTacticalMapBackgroundImage — l'URL affichable du fond d'une carte (`null` tant qu'elle n'est pas là) et QUELLE
 * variante est réellement chargée (le plan demandé mais en échec rend le rendu de repli).
 *
 * L'URL D'OBJET **EST** L'ENTRÉE DE CACHE, et c'est un choix, pas une facilité. Elle est
 * créée une fois dans la requête et gardée pour la session (`staleTime` et `gcTime`
 * infinis) : une image de carte ne change qu'à une re-cuisson, et revenir sur l'onglet doit
 * réafficher la grille sans re-télécharger. La contrepartie assumée est qu'aucune URL n'est
 * révoquée avant la fermeture de l'onglet ; créer l'URL au montage de chaque vignette
 * aurait imposé un `setState` dans un effet — cascade de rendus que le lint du dépôt
 * signale, pour un gain nul à cette échelle.
 *
 * LA BORNE EST LE NOMBRE DE CARTES DU TITRE, quel que soit le nombre de joueurs consultés
 * (revue R1, W4) : la clé de cache ne porte PAS le joueur. Une image de carte est une donnée
 * de référence du titre, identique pour tout le monde ; la mettre en cache par joueur
 * retenait N fois le même contenu. Le joueur reste dans l'URL de fetch, parce que la route
 * est derrière l'ownership.
 *
 * 404 = la carte n'a pas de fond figé : cas NOMINAL (toutes les cartes n'en ont pas). Pas
 * de nouvelle tentative, rien à dire à l'utilisateur — la vignette s'affiche sans image.
 *
 * `actif` à faux n'envoie RIEN (la requête reste en attente, elle part au passage à vrai) :
 * c'est par là qu'une vignette ne demande son image qu'une fois visible et seulement si la
 * carte porte un calage (`TacticalMapCard.calage_fond`). Un `<img src>` direct ne convient pas
 * ici : il n'emporte pas l'en-tête `X-LevelUp-Title` (cf. `api.getBlob`), et l'API résoudrait le
 * titre de la session au lieu de celui de la page. La clé de cache reste celle du plan principal.
 *
 * `variante` : `rendu` (défaut, l'image du fond), `plan` (la vue plan à hauteurs) ou `vue3d` (le satellite, quand le calage
 * l'annonce) : même calage et mêmes dimensions, donc le cadre et le calque ne bougent pas. Une clé de cache par variante.
 * Le satellite qui ne se charge pas retombe sur le rendu, qui tient la même place dans le choix des fonds. Les vignettes
 * de la grille demandent le plan d'abord : une carte sans vue plan répond 404 et retombe sur le rendu.
 *
 * LE FOND PRÉCÉDENT RESTE POSÉ pendant que le nouveau se télécharge : demander le rendu quand seul le plan est en cache garde le plan
 * (`variante` dit alors `plan`), jamais un cadre vide. `pending` dit que l'image demandée n'est pas encore là (ni en échec) : le plan
 * peut s'atténuer et le dire.
 */
export function useTacticalMapBackgroundImage(
  playerSlug: string,
  mapId: string,
  actif = true,
  variante: MapBackgroundImageVariant = 'rendu',
): { url: string | null; variante: MapBackgroundImageVariant; pending: boolean } {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const load = (v: MapBackgroundImageVariant) => ({
    queryKey: queryKeys.tacticalMapBackground(titleSlug, mapId, v),
    queryFn: async () => {
      const blob = await api.getBlob(
        backgroundImagePath(`/players/${playerSlug}/tactical/${encodeURIComponent(mapId)}/background.png`, v),
      )
      // `createObjectURL` manque dans certains environnements de test : l'absence de fond
      // n'est pas une panne de grille, la vignette s'affiche sans image.
      if (typeof URL.createObjectURL !== 'function') return null
      return URL.createObjectURL(blob)
    },
    staleTime: Infinity,
    gcTime: Infinity,
    retry: false,
  })
  const pret = !!playerSlug && !!mapId && actif
  // REPLI SILENCIEUX sur le rendu : l'image plan qui ne se charge pas n'est jamais une erreur
  // affichée ; pendant son chargement, le rendu déjà en cache reste en place.
  const plan = useQuery({ ...load('plan'), enabled: pret && variante === 'plan' })
  const vue3d = useQuery({ ...load('vue3d'), enabled: pret && variante === 'vue3d' })
  const rendu = useQuery({ ...load('rendu'), enabled: pret && (variante === 'rendu' || plan.isError || vue3d.isError) })
  const chargee = loadedBackground(variante, plan.data ?? undefined, rendu.data ?? undefined, vue3d.data ?? undefined)
  const gardee = chargee.image === null && variante !== 'plan' && plan.data ? { image: plan.data, variante: 'plan' as const } : chargee
  // Le plan ou le satellite qui échoue demande le rendu : c'est lui qu'on attend alors.
  const demande = variante === 'plan' ? plan : variante === 'vue3d' ? vue3d : rendu
  const attendu = demande.isError ? rendu : demande
  return { url: gardee.image, variante: gardee.variante, pending: pret && attendu.data === undefined && !attendu.isError }
}

/**
 * useTacticalMapPlanImage — la carte a-t-elle une IMAGE PLAN (`planImage` du sidecar du fond) et annonce-t-elle l'image
 * satellite (`vue3dImage`) ? Même requête que le calage : rien de plus n'est chargé. C'est elle qui décide,
 * avec la préférence de style, de l'image demandée (`resolveImageVariant`). `pending` tant que le
 * sidecar n'a répondu ni par une donnée ni par une absence (404 : carte sans fond figé) : l'image ne se
 * demande pas avant, sans quoi le rendu serait téléchargé pour rien avant que le plan soit connu.
 */
export function useTacticalMapPlanImage(
  playerSlug: string,
  mapId: string,
): { planImage: string | undefined; vue3dOffered: boolean; pending: boolean } {
  const { data, isPending } = useTacticalMapBackgroundSidecarQuery(playerSlug, mapId)
  return { planImage: data?.planImage, vue3dOffered: hasVue3d(data), pending: isPending }
}

/**
 * useTacticalMapBackgroundFrame — LE CALAGE du fond d'une carte : le rectangle MONDE que
 * l'image couvre (`/tactical/{map_id}/background`, déjà servi par l'API depuis la phase 5).
 *
 * C'EST LE SEUL REPÈRE DANS LEQUEL LE CALQUE ET SON FOND COÏNCIDENT, et il n'était pas lu :
 * le plan projetait sa chaleur sur la boîte englobante de ses propres cellules, c'est-à-dire
 * dans un repère sans rapport avec l'image posée dessous (sur Illusion, 30 x 36 m contre
 * 53 x 69 m). Les zones chaudes tombaient donc à côté du bâtiment.
 *
 * MÊME RÉGIME DE CACHE QUE L'IMAGE : le calage ne change qu'à une re-cuisson, et il ne dépend
 * pas du joueur — la clé ne le porte donc pas. 404 = carte sans fond figé : cas NOMINAL
 * (toutes les cartes n'en ont pas), aucune nouvelle tentative, le plan retombe alors sur ses
 * propres bornes.
 */
export function useTacticalMapBackgroundFrame(playerSlug: string, mapId: string): MapFrame | null {
  const calibration = useTacticalMapBackgroundSidecar(playerSlug, mapId)?.calibration
  // LE CADRE EST MÉMOÏSÉ SUR SON CALAGE : un objet neuf à chaque rendu ferait passer le repère, la grille et le calque
  // entier (chaleur lissée, zones, traits) pour changés, donc repeints, à chaque rendu React.
  return useMemo(() => (calibration ? mapFrame(calibration) : null), [calibration])
}

/** Le sidecar du fond (calage, images offertes) : UNE requête, partagée par tous les hooks du fond. */
function useTacticalMapBackgroundSidecar(playerSlug: string, mapId: string): ReplayMapBackground | undefined {
  return useTacticalMapBackgroundSidecarQuery(playerSlug, mapId).data
}

export function useTacticalMapBackgroundSidecarQuery(playerSlug: string, mapId: string) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  return useQuery({
    queryKey: queryKeys.tacticalMapBackgroundFrame(titleSlug, mapId),
    queryFn: () =>
      api.get<ReplayMapBackground>(
        `/players/${playerSlug}/tactical/${encodeURIComponent(mapId)}/background`,
      ),
    staleTime: Infinity,
    gcTime: Infinity,
    enabled: !!playerSlug && !!mapId,
    retry: false,
  })
}

/** Les paramètres d'une lecture du plan (le corps de `/tactical/{map}/raster`, périmètre non résolu = `null`). */
export interface ParamsDuRaster {
  match_ids: string[] | null
  coequipiers?: string[]
  question?: string
  qui?: string
  spawn?: string
  /** Les apparitions qui forment les grappes ; absent = `depart` (cf. `viesPostees`). */
  vies?: TacticalVies
}

/** Le corps posté : la liste blanche résolue (vide tant qu'elle ne l'est pas — la requête ne part pas). */
function corpsDuRaster(params: ParamsDuRaster) {
  return { ...params, match_ids: params.match_ids ?? [] }
}

/**
 * lireLeRaster — la lecture d'une question ET LE RANGEMENT DE SES VOISINES dans le cache.
 *
 * Le serveur sert, avec la lecture demandée, les AUTRES lectures que la même lecture de la base
 * produit (`TacticalRaster.voisines` : morts, frags, solde et victoires − défaites ensemble ; temps
 * et trajets ensemble). Chacune est rangée sous la clé EXACTE que `useTacticalRaster` calculerait
 * pour sa question (même corps, seule la question change), avec les zones de la carte, servies une
 * fois : changer de lecture vers une voisine lit le cache, sans requête et sans « Mise à jour… ».
 */
/** L adresse d une lecture dans le cache : joueur, titre, carte et langue (les noms de lieux sont servis dans la langue de la requête). */
interface CleDeLecture {
  playerSlug: string
  titleSlug: string
  mapId: string
  locale: string
}

async function lireLeRaster(
  queryClient: QueryClient,
  cle: CleDeLecture,
  corps: ReturnType<typeof corpsDuRaster>,
): Promise<TacticalRaster> {
  const { playerSlug, titleSlug, mapId, locale } = cle
  const reponse = await api.post<TacticalRaster>(
    `/players/${playerSlug}/tactical/${encodeURIComponent(mapId)}/raster`,
    corps,
  )
  for (const voisine of reponse.voisines ?? []) {
    queryClient.setQueryData<TacticalRaster>(
      queryKeys.tacticalRaster(playerSlug, titleSlug, mapId, hashFiltre({ ...corps, question: voisine.question }), locale),
      { ...voisine, zones: reponse.zones },
    )
  }
  return reponse
}

/**
 * useTacticalRaster — la grille de placement pour UNE carte et une question.
 *
 * POST : les paramètres de la requête sont envoyés dans le corps (liste de match_id,
 * composition, question, qui, spawn). La clé de cache porte l'empreinte de tous les
 * paramètres — changer de question donne une autre clé, jamais un cache croisé ; mais la
 * réponse range ses VOISINES sous leurs propres clés (`lireLeRaster`), si bien que la plupart
 * des changements de question trouvent leur réponse déjà là.
 *
 * `matchIds` à `null` = le périmètre n'est pas encore résolu (même contrat que
 * `useTacticalMaps`) : la requête N'EST PAS lancée. Une liste VIDE une fois le périmètre
 * résolu est une réponse légitime (aucun match ne correspond) et part normalement.
 */
export function useTacticalRaster(playerSlug: string, mapId: string, params: ParamsDuRaster) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const locale = useAppShellStore((s) => s.locale)
  const queryClient = useQueryClient()
  const corps = corpsDuRaster(params)
  return useQuery({
    queryKey: queryKeys.tacticalRaster(playerSlug, titleSlug, mapId, hashFiltre(corps), locale),
    queryFn: () => lireLeRaster(queryClient, { playerSlug, titleSlug, mapId, locale }, corps),
    enabled: !!playerSlug && !!mapId && params.match_ids !== null,
    staleTime: RASTER_FRAIS_MS,
    // La réponse précédente reste servie pendant la relecture (`isPlaceholderData`) : la
    // vue la montre ESTOMPÉE sous « Mise à jour… » (décision Q26 du 2026-09-23) et ne
    // démonte jamais le fond. Elle ne passe jamais d'une carte à l'autre (la vue est
    // remontée par carte, `key={scope.carte}` dans `TacticalPage`, et la portée compare la
    // carte), ni d'un joueur à l'autre.
    placeholderData: precedenteDuMemeJoueur(playerSlug, titleSlug, mapId),
  })
}

/** Durée pendant laquelle une lecture du plan (et ses voisines rangées) reste fraîche. */
const RASTER_FRAIS_MS = 2 * 60 * 1000

/**
 * usePrechargementDesLectures — à l'INTENTION de changer de lecture (la pilule « Lecture » survolée
 * ou prise au clavier), les lectures que le cache n'a pas encore, demandées UNE PAR UNE dans
 * l'ordre de la liste : chaque réponse range ses voisines, si bien que la suivante est souvent
 * déjà là et ne part pas. Pour le périmètre courant, cela fait au plus deux requêtes (temps et
 * trajets ensemble, puis « morts seul »), et aucune pour qui ne touche pas à la pilule.
 *
 * Le préchargement ne s'affiche pas : il remplit le cache que `useTacticalRaster` lit. Un
 * préchargement en cours n'est pas relancé ; un échec est journalisé et laissé à la lecture
 * elle-même, qui le dira si l'utilisateur choisit cette question.
 */
export function usePrechargementDesLectures(
  playerSlug: string,
  mapId: string,
  params: ParamsDuRaster,
  questions: readonly string[],
): () => void {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const locale = useAppShellStore((s) => s.locale)
  const queryClient = useQueryClient()
  const enCours = useRef<string | null>(null)
  return () => {
    if (!playerSlug || !mapId || params.match_ids === null) return
    const empreinte = hashFiltre({ ...corpsDuRaster(params), question: '' })
    if (enCours.current === empreinte) return
    enCours.current = empreinte
    void (async () => {
      for (const question of questions) {
        const corps = corpsDuRaster({ ...params, question })
        const queryKey = queryKeys.tacticalRaster(playerSlug, titleSlug, mapId, hashFiltre(corps), locale)
        if (queryClient.getQueryData(queryKey) !== undefined) continue
        try {
          await queryClient.fetchQuery({
            queryKey,
            queryFn: () => lireLeRaster(queryClient, { playerSlug, titleSlug, mapId, locale }, corps),
            staleTime: RASTER_FRAIS_MS,
            meta: SANS_BARRE_META,
          })
        } catch (err) {
          console.error('[tactique] préchargement d’une lecture en échec', { question, err })
        }
      }
      if (enCours.current === empreinte) enCours.current = null
    })()
  }
}

/**
 * useTacticalCellule — le DÉTAIL d'UNE cellule cliquée : ses contributions ouvrables
 * (ADR 0029) et le compte de celles écartées (lot M1, Tactique S.1).
 *
 * MÊME PÉRIMÈTRE QUE `useTacticalRaster`, PLUS L'ADRESSE DE LA CELLULE. La clé de cache en
 * porte l'empreinte : deux cellules différentes ne doivent jamais se resservir l'une
 * l'autre, et changer de question/qui/spawn doit redemander le détail.
 *
 * `cellule` à `null` = AUCUNE CELLULE SÉLECTIONNÉE : la requête N'EST PAS lancée. Ce n'est
 * pas un cas d'attente comme `matchIds === null` (le périmètre non résolu) — c'est l'état
 * NORMAL avant tout clic, et il ne doit déclencher aucun appel réseau.
 *
 * `pas_m` VOYAGE AVEC L'ADRESSE : une adresse de cellule n'a de sens qu'à un pas donné, et
 * depuis le pas adaptatif (lot 3.2) la lecture peut avoir retenu 0,5, 1 ou 2 m. On renvoie
 * donc le `pas_m` que la lecture agrégée a publié — jamais une constante.
 */
export function useTacticalCellule(
  playerSlug: string,
  mapId: string,
  cellule: { col: number; lig: number; pas_m: number } | null,
  params: ParamsDuRaster,
) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const locale = useAppShellStore((s) => s.locale)
  const corps = cellule ? { ...params, match_ids: params.match_ids ?? [], cellule } : null
  return useQuery({
    queryKey: queryKeys.tacticalCellule(playerSlug, titleSlug, mapId, hashFiltre(corps), locale),
    queryFn: () =>
      api.post<TacticalCelluleReponse>(
        `/players/${playerSlug}/tactical/${encodeURIComponent(mapId)}/cellule`,
        corps,
      ),
    enabled: !!playerSlug && !!mapId && !!corps && params.match_ids !== null,
    staleTime: 2 * 60 * 1000,
    meta: SANS_BARRE_META,
  })
}

/**
 * useTacticalSequence — la SÉQUENCE d'une mort (vue D) : traces de la victime, du tueur et des
 * coéquipiers de −8 à +3 s, étapes de −4 à +3 s. La route vit sous les gardes du rejeu 2D.
 *
 * UN ÉCHEC N'EST PAS UN SILENCE : le corps de l'erreur porte la cause (`sequenceCause.logic.ts`) — film non
 * analysé, analyse en cours, horloge ou rayon absents, position de la mort absente — ou le refus
 * `replay_not_available` (fonction fermée : production, match non joué par l'appelant), que la page
 * écrit ou tait selon le cas. Pas de nouvelle tentative sur une erreur (c'est un fait, pas une panne) ;
 * tant que l'analyse du film est EN COURS, la requête se refait toutes les 60 s (comme l'indicateur
 * « analyse en cours » des autres surfaces) et la séquence apparaît d'elle-même.
 *
 * `mort` à `null` = aucune mort choisie : la requête N'EST PAS lancée.
 */
export function useTacticalSequence(
  playerSlug: string,
  mapId: string,
  mort: { match_id: string; victim_xuid: string; time_ms: number } | null,
) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  return useQuery({
    queryKey: queryKeys.tacticalSequence(playerSlug, titleSlug, mapId, hashFiltre(mort)),
    queryFn: () =>
      api.post<TacticalSequence>(`/players/${playerSlug}/tactical/${encodeURIComponent(mapId)}/sequence`, mort),
    enabled: !!playerSlug && !!mapId && !!mort,
    staleTime: 5 * 60 * 1000,
    retry: false,
    refetchInterval: (query) =>
      dbBusyRefetchInterval(query.state.error) ||
      (causeDeLErreur(query.state.error) === 'analyse_en_cours' ? ANALYSIS_PENDING_REFETCH_MS : false),
  })
}
