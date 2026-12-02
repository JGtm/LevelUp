// Auto-genere par scripts/build_i18n_manifests.mjs - NE PAS EDITER A LA MAIN.
// Source : apps/web/src/lib/i18n/manifests/highlights.toml

export const highlightsManifest = {
  "highlights.clip.seconds": { fr: "{seconds} s", en: "{seconds} s" },
  "highlights.col.clip": { fr: "Clip", en: "Clip" },
  "highlights.col.clip_hint": { fr: "Durée proposée du clip de ce moment.", en: "Suggested clip length for this moment." },
  "highlights.col.kind": { fr: "Type", en: "Type" },
  "highlights.col.moment": { fr: "Moment", en: "Moment" },
  "highlights.col.moment_hint": { fr: "Chrono du match au début du moment.", en: "Match clock at the start of the moment." },
  "highlights.col.player": { fr: "Joueur", en: "Player" },
  "highlights.col.replay": { fr: "Rejeu", en: "Replay" },
  "highlights.empty.description": { fr: "Aucun moment marquant détecté sur ce match.", en: "No highlight was detected on this match." },
  "highlights.empty.title": { fr: "Aucun moment marquant détecté", en: "No highlight detected" },
  "highlights.error.description": { fr: "Rouvrez la page dans un instant.", en: "Reopen the page in a moment." },
  "highlights.error.title": { fr: "Les temps forts n'ont pas pu être chargés", en: "The highlights could not be loaded" },
  "highlights.marker.label": { fr: "Temps fort : {kind} à {clock}, {player}", en: "Highlight: {kind} at {clock}, {player}" },
  "highlights.marker.label_no_player": { fr: "Temps fort : {kind} à {clock}", en: "Highlight: {kind} at {clock}" },
  "highlights.pending.description": { fr: "Ils apparaîtront ici dès que le rejeu du match sera généré et analysé.", en: "They will appear here once the match replay is generated and analysed." },
  "highlights.pending.title": { fr: "Temps forts pas encore calculés pour ce match", en: "Highlights not yet computed for this match" },
  "highlights.replay.open": { fr: "Voir dans le rejeu : {kind} à {clock}", en: "View in the replay: {kind} at {clock}" },
  "highlights.section.title": { fr: "Temps forts", en: "Highlights" },
  "highlights.section.title_count": { fr: "Temps forts · {count}", en: "Highlights · {count}" },
  "highlights.table.aria": { fr: "Temps forts du match", en: "Match highlights" },
  "highlights.track.label": { fr: "Temps forts", en: "Highlights" },
} as const

export type HighlightsManifestKey = keyof typeof highlightsManifest
