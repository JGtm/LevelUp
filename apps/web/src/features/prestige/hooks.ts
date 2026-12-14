/**
 * Re-export des hooks Prestige séparés.
 *
 * Les hooks sont organisés par domaine dans `hooks/` :
 *  - useChallenges.ts : queries + mutations sur défis
 *  - useArcs.ts       : queries + mutations sur arcs
 *  - usePrestige.ts   : prestige/me, templates, squad
 *
 * Ce fichier rebroadcaste tout pour les imports existants.
 */
// NB : les clés de requête (ex-challengeKeys/arcKeys/prestigeKeys/profileKeys) sont
// centralisées dans `@/lib/query/keys` (queryKeys.challenge/arc/prestige) —
// L5, CLAUDE.md n°13. Ce barrel ne rebroadcaste plus que les hooks.
export {
  useChallenges,
  useCreateChallenge,
  useAbandonChallenge,
} from './hooks/useChallenges'
export { useArcs } from './hooks/useArcs'
export {
  useMyPrestige,
  useSuggestedTemplates,
} from './hooks/usePrestige'
