/**
 * MediaPage — Galerie de médias (Slice 8).
 * Types ref: NormalizedMediaItem, MediaQueryRequest, MediaPageResponse
 */
import { useCallback, useState, useEffect, useMemo, useRef } from 'react'
import { useParams } from '@tanstack/react-router'
import { Card, CardContent } from '@/components/ui/card'
import type { LabelValue, NormalizedMediaItem, MediaQueryRequest } from '@/lib/api/types'
import { useAppShellStore } from '@/stores/appShellStore'
import { useMediaPrefsStore } from '@/stores/mediaPrefsStore'
import { MediaLightbox, MediaThumbnailCard } from './MediaViewer'
import { buildOwnerColorMap } from './mediaOwnerColors'
import { MediaToolbar } from './MediaToolbar'
import { MediaMatchBands } from './MediaMatchBands'
import { buildGroups, GROUP_BY_MATCH } from './mediaGroups.logic'
import { MediaMatchPicker } from './MediaMatchPicker'
import { MediaNoEncoderNotice } from './MediaNoEncoderNotice'
import { MediaMissingDialog } from './MediaMissingDialog'
import { MediaFolderNotice } from './MediaFolderNotice'
import { useMediaPicker } from './useMediaPicker'
import { usePlayerGamertag } from './usePlayerGamertag'
import { authorsPending, resolveAuthorSlugs } from './mediaAuthors.logic'
import { UploadButton } from './UploadButton'
import { useCanWritePlayer } from '@/lib/players/playerWriteAccess'
import { getMediaText } from './i18n'
import { useDeleteMedia, useMediaAuthors, useMediaPage, useToggleMediaLike, useFeedVersion } from './queries'
import { useMissingMedia, useRevealMedia } from './missingQueries'
import { useDeploymentCapability } from '@/stores/useDeploymentCapability'
import { useQueryClient } from '@tanstack/react-query'
import { queryKeys } from '@/lib/query/keys'
import { useNavigateToMatch } from '@/lib/match-nav/useNavigateToMatch'

const PAGE_SIZE = 24

function buildFallbackOptions(items: NormalizedMediaItem[], key: 'map_name' | 'mode_name'): LabelValue[] {
  const labels = Array.from(new Set(
    items
      .map((item) => item[key]?.trim())
      .filter((value): value is string => Boolean(value)),
  )).sort((left, right) => left.localeCompare(right))

  return labels.map((label) => ({ label, value: label, count: 0 }))
}

function extractErrorMessage(error: unknown): string {
  if (!error) return ''
  if (error instanceof Error) return error.message
  if (typeof error === 'string') return error
  if (typeof error === 'object') {
    const maybe = error as { message?: unknown; error?: unknown; detail?: unknown }
    if (typeof maybe.message === 'string') return maybe.message
    if (typeof maybe.error === 'string') return maybe.error
    if (typeof maybe.detail === 'string') return maybe.detail
    try {
      return JSON.stringify(error)
    } catch {
      return String(error)
    }
  }
  return String(error)
}

export function MediaPage() {
  const { playerSlug } = useParams({ from: '/{-$lang}/t/$titleSlug/players/$playerSlug/media' })
  const locale = useAppShellStore((state) => state.locale)
  const currentPlayerGamertag = usePlayerGamertag(playerSlug)
  const text = getMediaText(locale)
  const [page, setPage] = useState(1)
  // Retenus d'une visite à l'autre (D-5) : auteurs, type, tri, regroupement, « aimés ».
  // Carte, mode, liste de lecture et « sans match » restent propres à la visite.
  const kindFilter = useMediaPrefsStore((s) => s.kindFilter)
  const setKindFilter = useMediaPrefsStore((s) => s.setKindFilter)
  const storedAuthorSlugs = useMediaPrefsStore((s) => s.authorSlugs)
  const setAuthorSlugs = useMediaPrefsStore((s) => s.setAuthorSlugs)
  const groupBy = useMediaPrefsStore((s) => s.groupBy)
  const setGroupBy = useMediaPrefsStore((s) => s.setGroupBy)
  const sortKey = useMediaPrefsStore((s) => s.sortKey)
  const setSortKey = useMediaPrefsStore((s) => s.setSortKey)
  const likedOnly = useMediaPrefsStore((s) => s.likedOnly)
  const setLikedOnly = useMediaPrefsStore((s) => s.setLikedOnly)
  const [playlistFilter, setPlaylistFilter] = useState('')
  const [mapFilter, setMapFilter] = useState('')
  const [modeFilter, setModeFilter] = useState('')
  const [unassignedOnly, setUnassignedOnly] = useState(false)
  const [lightboxIdx, setLightboxIdx] = useState<number | null>(null)
  const picker = useMediaPicker()
  const [missingOpen, setMissingOpen] = useState(false)
  const [autoChain, setAutoChain] = useState(false)

  const { data: authorsData, isError: authorsFailed } = useMediaAuthors(playerSlug)
  const authors = useMemo(() => authorsData?.authors ?? [], [authorsData])
  // Auteurs disponibles de ce profil : null tant que la liste n'est pas chargée ; [] si elle a échoué.
  const availableAuthors = useMemo(
    () => (authorsData ? authors.map((a) => a.player_slug) : authorsFailed ? [] : null),
    [authorsData, authors, authorsFailed],
  )
  // Choix retenu restreint aux auteurs disponibles de ce profil ; un choix précis attend leur liste.
  const authorSlugs = useMemo(
    () => resolveAuthorSlugs(storedAuthorSlugs, playerSlug, availableAuthors),
    [storedAuthorSlugs, playerSlug, availableAuthors],
  )
  const waitingAuthors = authorsPending(storedAuthorSlugs, availableAuthors)

  const request: MediaQueryRequest = {
    sort: sortKey,
    section_filter: null,
    kind_filter: kindFilter || null,
    author_slugs: authorSlugs.length > 0 ? authorSlugs : null,
    playlist_filter: playlistFilter || null,
    map_filter: mapFilter || null,
    mode_filter: modeFilter || null,
    // « Par match » ne change que la présentation (bandes) : le serveur ne le reçoit pas.
    group_by: groupBy && groupBy !== GROUP_BY_MATCH ? groupBy : null,
    liked_only: likedOnly || null,
    unassigned_only: unassignedOnly || null,
    pagination: { page, page_size: PAGE_SIZE },
  }

  const { data, isLoading, isError, error, isFetching } = useMediaPage(playerSlug, request, page, !waitingAuthors)
  const toggleMediaLike = useToggleMediaLike(playerSlug)
  const deleteMedia = useDeleteMedia(playerSlug)
  // Profil d'ami (lecture seule) : ni envoi, ni suppression, ni association. Le cœur reste
  // actif : le like est l'action du visiteur, attribuée à son propre profil (ADR 0029).
  const canWrite = useCanWritePlayer(playerSlug)
  const likeDisabled = toggleMediaLike.isPending
  // Fichiers introuvables : écran réservé à qui peut écrire sur ce profil.
  const missing = useMissingMedia(playerSlug, canWrite)
  const missingCount = missing.data?.items?.length ?? 0
  const canReveal = useDeploymentCapability('can_reveal_files_in_explorer')
  const reveal = useRevealMedia(playerSlug)
  // Mémoïsé pour stabiliser les useMemo/useCallback consommateurs (indexByPath,
  // groups, handleOpenMatch) — sinon `[] ?? data` change de référence à chaque render.
  const mediaItems = useMemo<NormalizedMediaItem[]>(() => data?.items?.items ?? [], [data])
  const playlistOptions = data?.available_filters.playlists ?? []
  const mapOptions = data?.available_filters.maps?.length
    ? data.available_filters.maps
    : buildFallbackOptions(mediaItems, 'map_name')
  const modeOptions = data?.available_filters.modes?.length
    ? data.available_filters.modes
    : buildFallbackOptions(mediaItems, 'mode_name')

  // Polling feed-version : invalide le cache si un autre joueur a uploadé/liké
  const queryClient = useQueryClient()
  const { data: feedVersion } = useFeedVersion(playerSlug)
  const lastFeedVersion = useRef<number | undefined>(undefined)
  useEffect(() => {
    if (feedVersion !== undefined && lastFeedVersion.current !== undefined && feedVersion !== lastFeedVersion.current) {
      queryClient.invalidateQueries({ queryKey: queryKeys.mediaBase(playerSlug) })
    }
    lastFeedVersion.current = feedVersion
  }, [feedVersion, playerSlug, queryClient])
  const pagination = data?.items?.pagination
  const totalPages = pagination ? Math.ceil(pagination.total / PAGE_SIZE) : 1

  const groups = useMemo(
    () => buildGroups(mediaItems, groupBy, text, locale),
    [mediaItems, groupBy, text, locale],
  )

  // L'ordre du diaporama est celui de la mosaïque : les groupes mis bout à bout, pas l'ordre du serveur (« Par match »,
  // par carte, par session… rassemblent des médias que le serveur sert séparés).
  const displayItems = useMemo(() => groups.flatMap((group) => group.items), [groups])

  const playerColorMap = useMemo(
    () => buildOwnerColorMap(mediaItems, currentPlayerGamertag),
    [mediaItems, currentPlayerGamertag],
  )

  const indexByPath = useMemo(() => {
    const map = new Map<string, number>()
    displayItems.forEach((item, index) => map.set(item.file_path, index))
    return map
  }, [displayItems])

  // Navigation contextuelle : quand on ouvre un match depuis la galerie, on
  // capte la liste des match_ids présents dans la page courante pour que les
  // boutons prev/next sur la page Match restent dans le scope « médias ».
  // Limite connue : seuls les ~24 médias de la page courante sont inclus
  // (PAGE_SIZE) — pas l'ensemble des médias filtrés multi-pages.
  const navigateToMatch = useNavigateToMatch(playerSlug)
  const handleOpenMatch = useCallback(
    (matchId: string) => {
      const matchIds = Array.from(
        new Set(
          mediaItems
            .map((item) => item.match_id)
            .filter((id): id is string => Boolean(id)),
        ),
      )
      navigateToMatch(matchId, {
        source: 'media',
        matchIds,
        contextDescriptor: { kind: 'media' },
      })
    },
    [mediaItems, navigateToMatch],
  )

  function handleKindChange(value: string) {
    setKindFilter(value)
    setPage(1)
  }

  function handleAuthorSlugsChange(slugs: string[]) {
    setAuthorSlugs(slugs)
    setPage(1)
  }

  function handlePlaylistChange(value: string) {
    setPlaylistFilter(value)
    setPage(1)
  }

  function handleMapChange(value: string) {
    setMapFilter(value)
    setPage(1)
  }

  function handleModeChange(value: string) {
    setModeFilter(value)
    setPage(1)
  }

  function handleSortChange(value: string) {
    setSortKey(value)
    setPage(1)
  }

  function handleGroupByChange(value: string) {
    setGroupBy(value)
    setPage(1)
  }

  function handleLikedOnlyChange(value: boolean) {
    setLikedOnly(value)
    setPage(1)
  }

  function handleUnassignedOnlyChange(value: boolean) {
    setUnassignedOnly(value)
    setPage(1)
  }

  // Une vignette de la galerie, la même avec ou sans regroupement.
  const renderCard = (item: NormalizedMediaItem) => (
    <MediaThumbnailCard
      key={item.file_path}
      item={item}
      onToggleLike={(currentItem) => {
        toggleMediaLike.mutate({ file_path: currentItem.file_path, liked: !currentItem.liked })
      }}
      onOpen={() => setLightboxIdx(indexByPath.get(item.file_path) ?? 0)}
      likeDisabled={likeDisabled}
      playerSlug={playerSlug}
      currentPlayerGamertag={currentPlayerGamertag}
      playerColorMap={playerColorMap}
      onAssociate={canWrite ? picker.openFor : undefined}
      onOpenMatch={handleOpenMatch}
    />
  )

  return (
    <div className="flex flex-col gap-6">
      {lightboxIdx !== null && (
        <MediaLightbox
          items={displayItems}
          onToggleLike={(item) => toggleMediaLike.mutate({ file_path: item.file_path, liked: !item.liked })}
          startIndex={lightboxIdx}
          onClose={() => setLightboxIdx(null)}
          likeDisabled={likeDisabled}
          hasNextPage={page < totalPages}
          onLoadNextPage={() => setPage((current) => current + 1)}
          globalIndexOffset={(page - 1) * PAGE_SIZE}
          globalTotal={pagination?.total ?? mediaItems.length}
          onReassociate={canWrite ? picker.openFor : undefined}
          currentPlayerGamertag={currentPlayerGamertag}
          playerSlug={playerSlug}
          onOpenMatch={handleOpenMatch}
          autoChain={autoChain}
          onToggleAutoChain={() => setAutoChain((prev) => !prev)}
          onDelete={canWrite ? (item) => deleteMedia.mutate(item.file_path) : undefined}
          onReveal={canWrite && canReveal ? (item) => reveal.mutate({ file_path: item.file_path }) : undefined}
          deleteBusy={deleteMedia.isPending}
        />
      )}

      {picker.state && (
        <MediaMatchPicker
          playerSlug={playerSlug}
          filePath={picker.state.filePath}
          hasCurrentMatch={picker.state.hasCurrentMatch}
          onClose={picker.close}
        />
      )}

      <MediaNoEncoderNotice />
      {missingOpen && <MediaMissingDialog playerSlug={playerSlug} onClose={() => setMissingOpen(false)} />}

      {/* Zone d'upload pleine largeur (vient en premier pour rapprocher les filtres de la grille) */}
      {canWrite && <UploadButton playerSlug={playerSlug} fullWidth />}

      <div className="px-6">
        <MediaToolbar
          text={text}
          playerSlug={playerSlug}
          kindFilter={kindFilter}
          authorSlugs={authorSlugs}
          authors={authors}
          playlistFilter={playlistFilter}
          mapFilter={mapFilter}
          modeFilter={modeFilter}
          groupBy={groupBy}
          sortKey={sortKey}
          likedOnly={likedOnly}
          unassignedOnly={unassignedOnly}
          totalUnassigned={data?.total_unassigned ?? 0}
          missingCount={missingCount}
          onOpenMissing={() => setMissingOpen(true)}
          playlistOptions={playlistOptions}
          mapOptions={mapOptions}
          modeOptions={modeOptions}
          onKindChange={handleKindChange}
          onAuthorSlugsChange={handleAuthorSlugsChange}
          onPlaylistChange={handlePlaylistChange}
          onMapChange={handleMapChange}
          onModeChange={handleModeChange}
          onSortChange={handleSortChange}
          onGroupByChange={handleGroupByChange}
          onLikedOnlyChange={handleLikedOnlyChange}
          onUnassignedOnlyChange={handleUnassignedOnlyChange}
        />
      </div>

      {canWrite && missing.data && (
        <MediaFolderNotice
          playerSlug={playerSlug}
          rootUnavailable={missing.data.root_unavailable}
          bulkPending={missing.data.bulk_missing_pending}
        />
      )}

      {isLoading ? null : isError ? (
        <div className="p-8 text-center text-destructive">{text.errorPrefix} {extractErrorMessage(error)}</div>
      ) : mediaItems.length === 0 ? (
        <Card>
          <CardContent className="flex min-h-48 items-center justify-center text-muted-foreground">
            {text.emptyState}
          </CardContent>
        </Card>
      ) : (
        <>
          <div className={`flex flex-col gap-6 transition-opacity ${isFetching ? 'opacity-70' : 'opacity-100'}`}>
            {groupBy === GROUP_BY_MATCH ? (
              <MediaMatchBands groups={groups} renderItem={renderCard} />
            ) : (
              groups.map((group) => (
                <section key={group.key} className="flex flex-col gap-3">
                  {group.label && (
                    <h3 className="px-1 text-sm font-semibold text-muted-foreground">{group.label}</h3>
                  )}
                  <div className="grid grid-cols-2 gap-4 @grille-sm/page:grid-cols-3 @grille-md/page:grid-cols-4 @grille-lg/page:grid-cols-5 @grille-xl/page:grid-cols-6">
                    {group.items.map(renderCard)}
                  </div>
                </section>
              ))
            )}
          </div>

          {totalPages > 1 && (
            <div className="mt-2 flex items-center justify-center gap-2">
              <button
                className="rounded border px-3 py-1 text-sm disabled:opacity-40"
                disabled={page === 1}
                onClick={() => setPage((current) => current - 1)}
              >
                {text.previousPage}
              </button>
              <span className="text-sm text-muted-foreground">{text.pageLabel(page, totalPages)}</span>
              <button
                className="rounded border px-3 py-1 text-sm disabled:opacity-40"
                disabled={page >= totalPages}
                onClick={() => setPage((current) => current + 1)}
              >
                {text.nextPage}
              </button>
            </div>
          )}
        </>
      )}
    </div>
  )
}
