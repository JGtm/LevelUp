/**
 * useZonePaint — la palette d'accessibilité et le thème résolus, pour choisir la teinte d'un palier de la
 * rampe des zones (`lib/accessibility/zoneRamp.ts`). Les jetons `--ac-*` ne changent pas avec le thème :
 * la rampe, si, d'où ce crochet.
 */
import type { ZonePaletteKey, ZoneTheme } from '@/lib/accessibility/zoneRamp'
import { useSettingsDraftStore } from '@/stores/settingsDraftStore'

export interface ZonePaint {
  palette: ZonePaletteKey
  theme: ZoneTheme
}

export function useZonePaint(): ZonePaint {
  const palette = useSettingsDraftStore((s) => s.localUiPrefs.colorPalette)
  const theme = useSettingsDraftStore((s) => s.localUiPrefs.theme)
  return { palette, theme }
}
