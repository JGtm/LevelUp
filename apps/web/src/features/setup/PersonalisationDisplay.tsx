/**
 * PersonalisationDisplay — le bloc « Affichage » de l'écran « Personnalisation » : thème, palette de
 * couleurs, couleurs d'équipe et leur aperçu. Préférences locales au navigateur, appliquées tout de
 * suite ; les sélecteurs sont ceux de l'onglet Accessibilité des Réglages.
 */
import { Button } from '@/components/ui/button'
import { getSettingsText } from '@/features/settings/i18n'
import { OutlineColorPicker } from '@/features/settings/appearance/OutlineColorPicker'
import { PaletteOption } from '@/features/settings/appearance/PaletteOption'
import { formatMessage } from '@/lib/i18n/format'
import { commonManifest, type CommonManifestKey } from '@/lib/i18n/generated/common'
import { useAppShellStore } from '@/stores/appShellStore'
import { useSettingsDraftStore, type ColorPalette, type UiTheme } from '@/stores/settingsDraftStore'
import { TeamColorPreview } from './TeamColorPreview'

const THEMES: ReadonlyArray<readonly [UiTheme, CommonManifestKey]> = [
  ['dark', 'common.setup.theme_dark'],
  ['light', 'common.setup.theme_light'],
]

/** Choix du thème (sombre ou clair), appliqué tout de suite. */
function ThemeChoice() {
  const locale = useAppShellStore((s) => s.locale)
  const theme = useSettingsDraftStore((s) => s.localUiPrefs.theme)
  const setTheme = useSettingsDraftStore((s) => s.setTheme)
  const tc = (key: CommonManifestKey) => formatMessage(commonManifest, key, locale)
  return (
    <div className="space-y-2">
      <p className="text-sm font-medium text-foreground">{tc('common.shell.nav_theme')}</p>
      <div className="flex gap-2">
        {THEMES.map(([value, key]) => (
          <Button
            key={value}
            type="button"
            size="sm"
            variant={theme === value ? 'default' : 'outline'}
            aria-pressed={theme === value}
            onClick={() => setTheme(value)}
          >
            {tc(key)}
          </Button>
        ))}
      </div>
    </div>
  )
}

/** Choix de la palette de couleurs, appliquée tout de suite. */
function PaletteChoice() {
  const locale = useAppShellStore((s) => s.locale)
  const colorPalette = useSettingsDraftStore((s) => s.localUiPrefs.colorPalette)
  const setColorPalette = useSettingsDraftStore((s) => s.setColorPalette)
  const t = getSettingsText(locale)
  const palettes: ReadonlyArray<readonly [ColorPalette, string, string]> = [
    ['default', t.paletteDefault, t.paletteDefaultDesc],
    ['okabe-ito', t.paletteOkabeIto, t.paletteOkabeItoDesc],
    ['cividis', t.paletteCividis, t.paletteCividisDesc],
    ['tol-bright', t.paletteTolBright, t.paletteTolBrightDesc],
  ]
  return (
    <div className="space-y-2">
      <p className="text-sm font-medium text-foreground">{t.paletteLabel}</p>
      <div className="grid gap-2 sm:grid-cols-2">
        {palettes.map(([value, label, description]) => (
          <PaletteOption
            key={value}
            value={value}
            label={label}
            description={description}
            selected={colorPalette === value}
            onSelect={setColorPalette}
          />
        ))}
      </div>
    </div>
  )
}

export function PersonalisationDisplay() {
  const locale = useAppShellStore((s) => s.locale)
  const prefs = useSettingsDraftStore((s) => s.localUiPrefs)
  const setAllyTeamColor = useSettingsDraftStore((s) => s.setAllyTeamColor)
  const setEnemyTeamColor = useSettingsDraftStore((s) => s.setEnemyTeamColor)
  const t = getSettingsText(locale)
  const tc = (key: CommonManifestKey) => formatMessage(commonManifest, key, locale)

  return (
    <section className="space-y-4" aria-labelledby="setup-display-title">
      <h3 id="setup-display-title" className="text-sm font-semibold">
        {tc('common.setup.display_title')}
      </h3>

      <ThemeChoice />
      <PaletteChoice />

      <div className="space-y-4 rounded-lg border border-border bg-muted/40 p-4">
        <OutlineColorPicker
          label={t.allyColorLabel}
          value={prefs.allyTeamColor}
          defaultLabel={t.teamColorDefault}
          onChange={setAllyTeamColor}
          locale={locale}
        />
        <OutlineColorPicker
          label={t.enemyColorLabel}
          value={prefs.enemyTeamColor}
          defaultLabel={t.teamColorDefault}
          onChange={setEnemyTeamColor}
          locale={locale}
        />
      </div>

      <div className="space-y-2">
        <p className="text-sm font-medium text-foreground">{t.previewLabel}</p>
        <TeamColorPreview />
      </div>
    </section>
  )
}
