/**
 * ReplaySettingLabel — le libellé d'une ligne de réglage, dont la recherche en cours est surlignée.
 */
import { highlightQuery } from './settingsSearch'

export function SettingLabel({ text, query }: { text: string; query?: string }) {
  const cut = query ? highlightQuery(text, query) : null
  if (!cut) return <>{text}</>
  return (
    <>
      {cut.before}
      <mark className="rounded-sm bg-accent text-inherit">{cut.match}</mark>
      {cut.after}
    </>
  )
}
