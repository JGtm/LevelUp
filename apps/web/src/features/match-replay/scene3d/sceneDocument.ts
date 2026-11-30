/**
 * sceneDocument.ts — LE DOCUMENT QUE LA SCÈNE 3D LIT, fabriqué depuis le document complet du bureau.
 *
 * La route `GET .../replay/3d/document` (bureau seulement, D-35) sert le document stocké dans l'artefact de
 * rejeu, tel que le décodeur l'a écrit, plus `killCauses` : il porte les champs que le document public ne
 * publie pas (`ammoReads`, `drawnWeapons`, `damage` avec `slot` et `by`, `shots[].o`, `gestures[].ms`,
 * `reloads[].ms` et `.copies`). La scène lit un document passé par SA frontière (le jumeau de
 * `normalizeReplayDocument`) : ce module fait la même chose avec celle de LevelUp, puis ajoute ce que la
 * scène attend en plus et que la frontière de LevelUp ne produit pas :
 *  - `damages` : la liste `damage` renommée, sans les lignes qui n'ont pas de victime (`slot`) ;
 *  - `actions` : les gestes et rechargements donnés à la vie de leur auteur (`filmActionsOf`) ;
 *  - `shots[].o` : le décalage dans l'image, 0 quand il manque.
 * Le reste (`ammoReads`, `drawnWeapons`, `killCauses`, `attachments`) traverse tel que le décodeur l'écrit.
 */
import type { ReplayDocumentReady as SceneDocument } from '@jgtm/infinite-theater-3d-scene'

import type { ReplayDocument } from '@/lib/api/types'
import { normalizeReplayDocument } from '@/lib/replay/replayNormalize'

import { filmActionsOf, type FilmActionSource } from './filmActions'

/** Le document complet du bureau, tel que la route le sert. */
export type FullReplayJson = Omit<ReplayDocument, 'shots' | 'damage' | 'gestures' | 'reloads'> &
  FilmActionSource & {
    shots?: (NonNullable<ReplayDocument['shots']>[number] & { o?: number })[] | null
    damage?: (NonNullable<ReplayDocument['damage']>[number] & { slot?: number; by?: number })[] | null
    ammoReads?: SceneDocument['ammoReads'] | null
    drawnWeapons?: SceneDocument['drawnWeapons'] | null
    killCauses?: SceneDocument['killCauses'] | null
    attachments?: SceneDocument['attachments']
  }

/** sceneDocumentOf : le document complet du bureau, passé par la frontière de LevelUp puis complété pour la scène. */
export function sceneDocumentOf(raw: FullReplayJson): SceneDocument {
  const ready = normalizeReplayDocument(raw)
  return {
    ...ready,
    shots: (raw.shots ?? []).map((s) => ({ ...s, o: s.o ?? 0 })),
    damages: (raw.damage ?? []).flatMap((d) => (d.slot === undefined ? [] : [{ ...d, slot: d.slot }])),
    actions: filmActionsOf(raw),
    gestures: raw.gestures ?? [],
    reloads: raw.reloads ?? [],
    ammoReads: raw.ammoReads ?? [],
    drawnWeapons: raw.drawnWeapons ?? [],
    killCauses: raw.killCauses ?? [],
  } as unknown as SceneDocument
}
