/**
 * queries.ts — lecture de l'artefact de rejeu 2D d'un match, de son contexte de match et de son
 * fond de carte.
 * GET /players/{slug}/matches/{matchId}/replay → ReplayDocument (404 si pas d'artefact).
 *
 * Le document est NORMALISÉ ici, à l'entrée : c'est la seule frontière entre la
 * nullabilité du transport et le rendu (cf. replayNormalize.ts). Ce qui est mis en cache
 * l'est déjà normalisé — la conversion ne se rejoue pas à chaque rendu.
 */
import { useQuery } from '@tanstack/react-query'

import { api } from '@/lib/api/client'
import type {
  ReplayDocument,
  ReplayMapBackground,
  ReplayMapBackgroundCalibration,
  ReplayMapCallouts,
  ReplaySpawnForecast,
} from '@/lib/api/types'
import { queryKeys } from '@/lib/query/keys'
import { useAppShellStore } from '@/stores/appShellStore'

import { backgroundImagePath, loadedBackground, type MapBackgroundImageVariant } from './mapBackgroundVariant'
import { validateReplayDocument } from './replayDocumentSchema'
import {
  normalizeReplayMatchContext,
  replayContextRefetchInterval,
  replayContextStaleTime,
  type ReplayMatchContextWire,
} from './replayMatchContext'
import { decodeReplayColumns } from './replayColumns'
import { normalizeReplayDocument } from './replayNormalize'

/** Les deux métas HTTP du rejeu : la version courante du producteur, et le verdict de cadence du serveur. */
const LATEST_SCHEMA_HEADER = 'X-Replay-Latest-Schema-Version'
const CADENCE_STALE_HEADER = 'X-Replay-Cadence-Stale'

/**
 * Le document est demandé sous sa forme EN COLONNES : un encodage de transport qui réduit fortement
 * le poids compressé des gros rejeux (`decodeReplayColumns` le défait, juste avant le contrôle du
 * contrat). Le serveur peut répondre en forme normale (encodeur refusant le document) : le décodeur
 * s'en aperçoit à l'absence de `$enc`.
 */
const COLUMNS_QUERY = '?encoding=columns'

/**
 * useMatchReplay charge l'artefact du match, normalisé.
 *
 * `enabled` EXISTE POUR LA VUE MATCH, PAS POUR LE REJEU. Sur la page de rejeu, l'artefact
 * EST la page : on le demande toujours. La vue match, elle, en lit un seul calque (la courbe
 * de score, décision D2) et un artefact pèse de 2 à 4 Mio (45 % de plus depuis le décodeur v1.6.0) — le télécharger pour rien sur
 * chaque match sans film serait un coût pur. L'appelant passe donc la même présence que le
 * lien « rejeu » (`header.replay_available`, résolu par un `os.Stat` côté API), ce qui est
 * exactement le gating que le plan demande. La CLÉ NE CHANGE PAS : les deux surfaces
 * partagent le cache, et ouvrir le rejeu depuis la vue match ne refait aucun appel.
 */
export function useMatchReplay(playerSlug: string, matchId: string, enabled = true) {
  // Le titre courant entre dans la clé comme pour la vue match : deux titres ne
  // partagent jamais un artefact, et changer de titre ne doit pas servir le cache
  // de l'autre.
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  return useQuery({
    queryKey: queryKeys.matchReplay(playerSlug, titleSlug, matchId),
    queryFn: async () => {
      // `X-Replay-Latest-Schema-Version` : la version COURANTE du producteur, distincte du
      // `schemaVersion` du corps (celle de l'ARTEFACT LU). Elle ne peut venir que du
      // transport — `domain/replaydoc` côté Go ne porte aucun numéro de version — d'où ce
      // second appel au client plutôt qu'un simple `api.get`. Sert uniquement le badge admin
      // (`ReplaySchemaBadge`) ; `null` (en-tête absent) laisse `latestSchemaVersion` undefined,
      // et le badge retombe alors sur la seule version lue.
      //
      // `X-Replay-Cadence-Stale` : le SERVEUR dit si le pas du document n'est plus le pas de
      // cuisson courant (même schéma, autre grille). Le web n'a aucune règle de cadence : il
      // recopie ce verdict, que le badge met en mots.
      const { data: transport, responseHeaders } = await api.getWithHeaders<ReplayDocument>(
        `/players/${playerSlug}/matches/${matchId}/replay${COLUMNS_QUERY}`,
        [LATEST_SCHEMA_HEADER, CADENCE_STALE_HEADER],
      )
      const raw = decodeReplayColumns(transport)
      const header = responseHeaders[LATEST_SCHEMA_HEADER]
      const cadence = responseHeaders[CADENCE_STALE_HEADER]
      // LE CONTRAT EST CONTRÔLÉ ICI, ET NULLE PART AILLEURS (lot 0.B, 2026-09-13). Les types
      // générés d'OpenAPI n'existent plus à l'exécution : un champ renommé par le producteur,
      // ou dont la nature change, ne fait rougir ni `tsc` ni aucun test — il arrive en
      // production et le rendu tombe sur `undefined.map`. Le contrôle est posé AVANT la
      // normalisation, sur le document de TRANSPORT : après elle, tout tableau est comblé et
      // le manquement aurait disparu.
      //
      // IL NE JETTE RIEN. Un document non conforme se rend quand même, dégradé champ par
      // champ comme il l'a toujours fait ; le manquement voyage jusqu'au badge admin
      // (`ReplaySchemaBadge`), seul endroit où il soit lisible sans rouvrir le réseau.
      const contractIssue = validateReplayDocument(raw)
      const normalized = normalizeReplayDocument(raw)
      return {
        ...normalized,
        latestSchemaVersion: header !== null ? Number(header) : undefined,
        cadenceStale: cadence === 'true' ? true : undefined,
        contractIssue: contractIssue ?? undefined,
      }
    },
    staleTime: 5 * 60_000,
    enabled: enabled && !!playerSlug && !!matchId,
    // PAS DE `retry` LOCAL : la politique du client (app/queryClient) ne rejoue jamais un 4xx
    // — un 404 (pas d'artefact) reste donc un état vide immédiat — mais rejoue un 503 (base
    // occupée, garde de participation), qui sans cela s'affichait « aucun rejeu ».
  })
}

/**
 * useMatchReplayContext charge le contexte de match de la page de rejeu : l'en-tête, les lignes
 * du tableau de score, les événements du fil et les médias, normalisés à l'entrée
 * (GET .../matches/{matchId}/replay/context). La vue complète du match n'est pas demandée.
 *
 * Même politique de rafraîchissement que la vue complète (`matchRefreshPolicy`) : nouvel essai
 * toutes les 5 s tant que la base est occupée (503 `db_busy`), toutes les 30 s tant qu'une lecture
 * serveur a échoué (`source_unavailable`), rechargement toutes les 60 s tant que l'analyse du film
 * est en cours (`header.analysis_pending`).
 */
export function useMatchReplayContext(playerSlug: string, matchId: string) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  // La locale scope la clé : carte, mode, playlist, rang et équipe sont servis dans la langue de la requête.
  const locale = useAppShellStore((s) => s.locale)
  return useQuery({
    queryKey: queryKeys.matchReplayContext(playerSlug, titleSlug, matchId, locale),
    queryFn: async () =>
      normalizeReplayMatchContext(
        await api.get<ReplayMatchContextWire>(`/players/${playerSlug}/matches/${matchId}/replay/context`),
      ),
    enabled: !!playerSlug && !!matchId,
    staleTime: (query) => replayContextStaleTime(query.state.data),
    refetchInterval: (query) => replayContextRefetchInterval(query.state.data, query.state.error),
  })
}

/**
 * useReplayMapBackground charge le CALAGE du fond de carte du match.
 *
 * 404 = la carte n'a pas d'image figée (seules 21 en ont) : ce n'est pas une panne, c'est
 * le cas nominal pour les autres cartes, et le rejeu retombe sur son sol reconstruit. Un 404 n'est
 * donc pas réessayé, et aucune erreur ne remonte à l'écran.
 */
export function useReplayMapBackground(playerSlug: string, matchId: string) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  return useQuery({
    queryKey: queryKeys.matchReplayBackground(playerSlug, titleSlug, matchId),
    queryFn: () =>
      api.get<ReplayMapBackground>(
        `/players/${playerSlug}/matches/${matchId}/replay/background`,
      ),
    // La donnée est de RÉFÉRENCE (versionnée, re-cuite hors ligne) : rien ne la périme
    // pendant une session.
    staleTime: Infinity,
    enabled: !!playerSlug && !!matchId,
    // 404 nominal jamais rejoué (politique du client) ; un 503 transitoire l’est.
  })
}

/**
 * putMapVue3d envoie au serveur du bureau l'image Satellite que la scène a rendue pour la carte du match (le dépôt
 * n'existe qu'au bureau ; la lecture, elle, vaut partout). `calibration` est le calage que le serveur a servi pour ce fond, celui auquel l'image a été rendue : le
 * serveur le compare au sien (409 si le fond a changé depuis) et le range avec l'image. Les nombres partent écrits par
 * `String`, que le serveur relit à l'identique. Rend une promesse vide ; un refus lève une `ApiError`.
 */
export function putMapVue3d(
  playerSlug: string,
  matchId: string,
  image: Blob,
  calibration: Pick<ReplayMapBackgroundCalibration, 'metersPerPixel' | 'originX' | 'originY' | 'widthPx' | 'heightPx'>,
): Promise<void> {
  const query = new URLSearchParams({
    meters_per_pixel: String(calibration.metersPerPixel),
    origin_x: String(calibration.originX),
    origin_y: String(calibration.originY),
    width_px: String(calibration.widthPx),
    height_px: String(calibration.heightPx),
  })
  return api.putBlob(`/players/${playerSlug}/matches/${matchId}/replay/background.vue3d?${query.toString()}`, image)
}

/**
 * useReplayMapImage charge l'IMAGE du fond et rend un `HTMLImageElement` prêt à dessiner.
 *
 * POURQUOI PAS UNE URL POSÉE DANS UN `<img>`. Le dessin se fait au canvas : il lui faut un
 * élément DÉJÀ décodé, sans quoi le premier `drawImage` ne peint rien et le fond
 * n'apparaît qu'au redimensionnement suivant. Le blob passe en plus par le client d'API,
 * qui emporte l'en-tête de titre qu'une balise `img` ne peut pas poser.
 *
 * `enabled` est piloté par l'appelant : sans calage, l'image ne sert à rien — la charger
 * serait 700 Kio pour un fond qu'on ne saurait pas placer.
 *
 * `variante` : l'image à demander (`resolveBackgroundVariant` la décide : `plan` seulement pour un
 * fond qui porte une image plan). Chaque variante a sa clé de cache. LE PLAN SERVI PAR CETTE ROUTE EST CELUI
 * DU MODE DU MATCH : le serveur choisit, depuis la table des modes du titre, l'image de la famille de mode quand
 * elle diffère du plan commun (portes et grilles fermées selon le mode). Le client ne choisit rien : la clé de cache
 * porte le match, donc son mode, et le rejeu comme « Occupation du terrain » passent par ici. La Tactique, qui
 * agrège plusieurs modes d'une carte, charge le plan commun par la route de la carte. L'image plan a le même calage
 * et les mêmes dimensions que le rendu : l'appelant ne change rien d'autre. REPLI SILENCIEUX : si
 * l'image plan ne se charge pas, c'est le rendu qui est servi, sans erreur à l'écran ; pendant son
 * chargement, le rendu déjà en cache reste affiché.
 *
 * LE SATELLITE (`vue3d`) a un repli à lui : une image qui ne se charge pas (périmée entre la lecture du calage et celle de
 * l'image) laisse le rendu, qui tient la même place dans le choix des fonds, jamais le plan.
 *
 * LA VARIANTE RENDUE EST CELLE QUI EST RÉELLEMENT CHARGÉE, pas celle qu'on a demandée : c'est d'elle
 * que dépend le fond de base du relief. Tant qu'aucune
 * image n'est prête, elle vaut la variante demandée.
 */
export function useReplayMapImage(
  playerSlug: string,
  matchId: string,
  enabled: boolean,
  variante: MapBackgroundImageVariant = 'rendu',
): { image: HTMLImageElement | null; variante: MapBackgroundImageVariant } {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  const load = (v: MapBackgroundImageVariant) => ({
    queryKey: queryKeys.matchReplayBackgroundImage(playerSlug, titleSlug, matchId, v),
    queryFn: async () => {
      const blob = await api.getBlob(
        backgroundImagePath(`/players/${playerSlug}/matches/${matchId}/replay/background.png`, v),
      )
      const url = URL.createObjectURL(blob)
      try {
        return await decodeImage(url)
      } finally {
        // L'URL d'objet ne sert qu'au décodage : une fois l'image chargée, les pixels
        // appartiennent à l'élément. La garder ouverte retiendrait le blob jusqu'à la
        // fermeture de l'onglet.
        URL.revokeObjectURL(url)
      }
    },
    staleTime: Infinity,
    // Absence ou échec de chargement : pas de fond, le rejeu garde son sol reconstruit.
    // Rien à dire à l'utilisateur — la carte s'affiche quand même.
    retry: false,
  })
  const ready = enabled && !!playerSlug && !!matchId
  const vue3d = useQuery({ ...load('vue3d'), enabled: ready && variante === 'vue3d' })
  const plan = useQuery({ ...load('plan'), enabled: ready && variante === 'plan' })
  const rendu = useQuery({ ...load('rendu'), enabled: ready && (variante === 'rendu' || plan.isError || vue3d.isError) })
  return loadedBackground(variante, plan.data, rendu.data, vue3d.data)
}

/**
 * useReplayMapCallouts charge les ZONES NOMMÉES de la carte du match.
 *
 * 404 = la carte n'en a pas : cas NOMINAL des cartes Forge (leur canevas n'en porte
 * aucune — par construction, pas par lacune). Ni nouvel essai, ni erreur à l'écran : le
 * calque zones ne s'affiche simplement pas.
 */
export function useReplayMapCallouts(playerSlug: string, matchId: string) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  return useQuery({
    queryKey: queryKeys.matchReplayCallouts(playerSlug, titleSlug, matchId),
    queryFn: () =>
      api.get<ReplayMapCallouts>(
        `/players/${playerSlug}/matches/${matchId}/replay/callouts`,
      ),
    // Donnée de RÉFÉRENCE versionnée : rien ne la périme pendant une session.
    staleTime: Infinity,
    enabled: !!playerSlug && !!matchId,
    // 404 nominal jamais rejoué (politique du client) ; un 503 transitoire l’est.
  })
}

/**
 * useReplaySpawnForecast charge la PROBABILITÉ DE RÉAPPARITION de chaque mort du match quand la page peut la
 * porter (`enabled` : carte à zones nommées). La préférence d'affichage n'y entre pas : la réponse décide
 * si l'interrupteur est offert, il faut donc la connaître calque éteint ; une seule requête par match.
 *
 * LA RÉPONSE PORTE SON PROPRE REFUS (`status: 'unavailable'` avec sa raison) : ce n'est pas une erreur, et
 * le calque est alors absent. Une vraie erreur (titre sans la capacité, 404 sans film) l'est aussi : jamais
 * de nouvel essai ni de message, le rejeu se lit sans. Les noms de zone sont résolus par le serveur dans la
 * langue de la requête : la locale est le dernier segment de la clé.
 */
export function useReplaySpawnForecast(playerSlug: string, matchId: string, enabled: boolean, locale: string) {
  const titleSlug = useAppShellStore((s) => s.currentTitleSlug)
  return useQuery({
    queryKey: queryKeys.matchReplaySpawnForecast(playerSlug, titleSlug, matchId, locale),
    queryFn: () => api.get<ReplaySpawnForecast>(`/players/${playerSlug}/matches/${matchId}/replay/reapparitions`),
    // Dépend des autres matchs de la carte, qui n'arrivent qu'au sync : rien ne la périme pendant une session.
    staleTime: Infinity,
    retry: false,
    enabled: enabled && !!playerSlug && !!matchId,
  })
}

/** decodeImage rend l'élément une fois l'image RÉELLEMENT décodée (cf. useReplayMapImage). */
function decodeImage(url: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const img = new Image()
    img.onload = () => resolve(img)
    img.onerror = () => reject(new Error('image de fond : échec du décodage'))
    img.src = url
  })
}
