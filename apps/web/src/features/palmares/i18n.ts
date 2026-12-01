/**
 * palmares/i18n.ts — adapter mince entre `palmares.toml` (manifest TOML) et
 * le shape historique `PalmaresText` consommé par les pages Palmarès.
 *
 * Phase 3 P3.C : la source de vérité est désormais
 * `apps/web/src/lib/i18n/manifests/palmares.toml`. Les libellés FR/EN sont
 * générés par `scripts/build_i18n_manifests.mjs` dans
 * `lib/i18n/generated/palmares.ts`.
 */
import { formatMessage } from '@/lib/i18n/format'
import { palmaresManifest, type PalmaresManifestKey } from '@/lib/i18n/generated/palmares'
import type { Locale } from '@/lib/i18n/locale'
import { intlLocale } from '@/lib/formatters/intlLocale'

export interface PalmaresText {
  intlLocale: string
  page: {
    title: string
    subtitle: string
  }
  relations: {
    retry: string
    unavailableTitle: string
    unavailableDescription: string
    emptyTitle: string
    emptyDescription: string
    hero: {
      topAllyTitle: string
      topAllyEmpty: string
      topNemesisTitle: string
      topNemesisEmpty: string
      coreTitle: string
      coreUnit: string
      matchesPlayed: (count: string) => string
      winQualAlly: string
      winQualEnemy: string
      streakWins: (count: string) => string
      streakLosses: (count: string) => string
      duels: (count: string) => string
      currentRank: string
      kdaAgainst: string
    }
    chips: {
      all: string
      core: string
      allies: string
      rivals: string
      recent: string
      cross: string
    }
    filters: {
      experience: string
      experienceAll: string
      experienceRanked: string
      experienceUnranked: string
      playlists: string
      modes: string
      view: string
      viewAll: string
      viewSolo: string
      viewSquad: string
      analyser: string
      reset: string
      includeNeverFaced: string
      neverFacedIncluded: string
    }
    table: {
      player: string
      badgesInfo: string
      link: string
      encounters: string
      winRateAlly: string
      winRateEnemy: string
      fragsDeaths: string
      fragsUnit: string
      deathsUnit: string
      alliesUnit: string
      adversariesUnit: string
      ratio: string
      kdaTogether: string
      lastSeen: string
      ratioTooltip: string
      /** Tooltips d'en-tête de colonne (V72-04, icône ⓘ). */
      encountersTooltip: string
      winRateAllyTooltip: string
      winRateEnemyTooltip: string
      fragsDeathsTooltip: string
      previous: string
      next: string
    }
    category: {
      ally: string
      enemy: string
      mixed: string
    }
    relative: {
      today: string
      yesterday: string
      daysAgo: (count: number) => string
      weeksAgo: (count: number) => string
      monthsAgo: (count: number) => string
      yearsAgo: (count: number) => string
    }
    tooltip: {
      matchesAlly: (count: string) => string
      matchesEnemy: (count: string) => string
      fragsDealt: (count: string) => string
      deathsSuffered: (count: string) => string
    }
    core: {
      withThem: string
      liftTooltip: string
      seenThisWeek: (count: string) => string
      recentForm: string
    }
    donut: {
      wins: string
      losses: string
      personalAvg: string
      pointsUnit: string
    }
    filterEmptyTitle: string
    filterEmptyDescription: string
    moments: {
      sectionTitle: string
      toggleShow: string
      toggleHide: string
      unavailable: string
      heatmapEmpty: string
      heatmapByHour: string
      heatmapByDay: string
      heatmapByDayMoment: string
      tooltipPlayer: string
      tooltipHourSlot: string
      tooltipDaySlot: string
      tooltipDayMomentSlot: string
      tooltipMatches: string
      tooltipEmptyCell: string
      dayLabels: string[]
      /** Noms des quatre moments (matin, après-midi, soir, nuit), dans l'ordre du serveur. */
      momentLabels: string[]
      /** Formes courtes des moments, pour les colonnes de la grille. */
      momentShortLabels: string[]
      /** Bornes de chaque moment, dans le même ordre (légende du découpage). */
      momentHelp: string[]
      rivalriesTitle: string
      rivalriesEmpty: string
      enemyMatches: (count: string) => string
      recentShort: string
      globalShort: string
      rollingTitle: string
      cumulativeFragTitle: string
      outcomeWin: string
      outcomeLoss: string
      outcomeOther: string
    }
  }
  seasonPass: {
    retry: string
    unavailableTitle: string
    unavailableDescription: string
    activeCard: string
    completedCard: string
    inProgressCard: string
    remainingPassesCard: string
    cosmeticsUnlockedCard: string
    xpUnlockedCard: string
    lootCard: string
    challengesCard: string
    challengesTitle: string
    challengesUnavailable: string
    completed: string
    total: string
    xpAvailable: string
    nextExpiry: string
    noExpiry: string
    premium: string
    active: string
    cardRank: string
    cardProgress: string
    activePassTitle: string
    selectedPassTitle: string
    activeTierTitle: string
    activeTierProgress: string
    activeTierFallback: string
    freshnessLastSync: (date: string) => string
    carousel: {
      prevAriaLabel: string
      nextAriaLabel: string
      viewDetailAriaLabel: (title: string) => string
    }
    obtained: string
    upcoming: string
    otherPassesTitle: string
    backToActive: string
    nowShowing: string
    freeLabel: string
    noDescription: string
    noPassesTitle: string
    noPassesDescription: string
    status: Record<string, string>
    content: {
      creditsLabel: string
      spartanPointsLabel: string
      xpBoostsLabel: string
      challengeSwapsLabel: string
      cosmeticsLabel: string
      armorLabel: string
      cosmeticsSplitLabel: string
      tiersLabel: string
      rarityTitle: string
      typeTitle: string
    }
  }
}

function t(loc: Locale, key: PalmaresManifestKey): string {
  return formatMessage(palmaresManifest, key, loc)
}

export function getPalmaresText(loc: Locale): PalmaresText {
  return {
    intlLocale: intlLocale(loc),
    page: {
      title: t(loc, 'palmares.page.title'),
      subtitle: t(loc, 'palmares.page.subtitle'),
    },
    relations: {
      retry: t(loc, 'palmares.errors.retry'),
      unavailableTitle: t(loc, 'palmares.relations.unavailable_title'),
      unavailableDescription: t(loc, 'palmares.relations.unavailable_description'),
      emptyTitle: t(loc, 'palmares.relations.empty_title'),
      emptyDescription: t(loc, 'palmares.relations.empty_description'),
      hero: {
        topAllyTitle: t(loc, 'palmares.relations.hero.top_ally_title'),
        topAllyEmpty: t(loc, 'palmares.relations.hero.top_ally_empty'),
        topNemesisTitle: t(loc, 'palmares.relations.hero.top_nemesis_title'),
        topNemesisEmpty: t(loc, 'palmares.relations.hero.top_nemesis_empty'),
        coreTitle: t(loc, 'palmares.relations.hero.core_title'),
        coreUnit: t(loc, 'palmares.relations.hero.core_unit'),
        matchesPlayed: (count: string) =>
          formatMessage(palmaresManifest, 'palmares.relations.hero.matches_played', loc, { count }),
        winQualAlly: t(loc, 'palmares.relations.hero.win_qual_ally'),
        winQualEnemy: t(loc, 'palmares.relations.hero.win_qual_enemy'),
        streakWins: (count: string) =>
          formatMessage(palmaresManifest, 'palmares.relations.hero.streak_wins', loc, { count }),
        streakLosses: (count: string) =>
          formatMessage(palmaresManifest, 'palmares.relations.hero.streak_losses', loc, { count }),
        duels: (count: string) =>
          formatMessage(palmaresManifest, 'palmares.relations.hero.duels', loc, { count }),
        currentRank: t(loc, 'palmares.relations.hero.current_rank'),
        kdaAgainst: t(loc, 'palmares.relations.hero.kda_against'),
      },
      chips: {
        all: t(loc, 'palmares.relations.chip.all'),
        core: t(loc, 'palmares.relations.chip.core'),
        allies: t(loc, 'palmares.relations.chip.allies'),
        rivals: t(loc, 'palmares.relations.chip.rivals'),
        recent: t(loc, 'palmares.relations.chip.recent'),
        cross: t(loc, 'palmares.relations.chip.cross'),
      },
      filters: {
        experience: t(loc, 'palmares.relations.filters.experience'),
        experienceAll: t(loc, 'palmares.relations.filters.experience_all'),
        experienceRanked: t(loc, 'palmares.relations.filters.experience_ranked'),
        experienceUnranked: t(loc, 'palmares.relations.filters.experience_unranked'),
        playlists: t(loc, 'palmares.relations.filters.playlists'),
        modes: t(loc, 'palmares.relations.filters.modes'),
        view: t(loc, 'palmares.relations.filters.view'),
        viewAll: t(loc, 'palmares.relations.filters.view_all'),
        viewSolo: t(loc, 'palmares.relations.filters.view_solo'),
        viewSquad: t(loc, 'palmares.relations.filters.view_squad'),
        analyser: t(loc, 'palmares.relations.filters.analyser'),
        reset: t(loc, 'palmares.relations.filters.reset'),
        includeNeverFaced: t(loc, 'palmares.relations.filters.include_never_faced'),
        neverFacedIncluded: t(loc, 'palmares.relations.filters.never_faced_included'),
      },
      table: {
        player: t(loc, 'palmares.relations.table.player'),
        badgesInfo: t(loc, 'palmares.relations.table.badges_info'),
        link: t(loc, 'palmares.relations.table.link'),
        encounters: t(loc, 'palmares.relations.table.encounters'),
        winRateAlly: t(loc, 'palmares.relations.table.win_rate_ally'),
        winRateEnemy: t(loc, 'palmares.relations.table.win_rate_enemy'),
        fragsDeaths: t(loc, 'palmares.relations.table.frags_deaths'),
        fragsUnit: t(loc, 'palmares.relations.table.frags_unit'),
        deathsUnit: t(loc, 'palmares.relations.table.deaths_unit'),
        alliesUnit: t(loc, 'palmares.relations.table.allies_unit'),
        adversariesUnit: t(loc, 'palmares.relations.table.adversaries_unit'),
        ratio: t(loc, 'palmares.relations.table.ratio'),
        kdaTogether: t(loc, 'palmares.relations.table.kda_together'),
        lastSeen: t(loc, 'palmares.relations.table.last_seen'),
        ratioTooltip: t(loc, 'palmares.relations.table.ratio_tooltip'),
        encountersTooltip: t(loc, 'palmares.relations.table.encounters_tooltip'),
        winRateAllyTooltip: t(loc, 'palmares.relations.table.win_rate_ally_tooltip'),
        winRateEnemyTooltip: t(loc, 'palmares.relations.table.win_rate_enemy_tooltip'),
        fragsDeathsTooltip: t(loc, 'palmares.relations.table.frags_deaths_tooltip'),
        previous: t(loc, 'palmares.relations.table.previous'),
        next: t(loc, 'palmares.relations.table.next'),
      },
      category: {
        ally: t(loc, 'palmares.relations.category.ally'),
        enemy: t(loc, 'palmares.relations.category.enemy'),
        mixed: t(loc, 'palmares.relations.category.mixed'),
      },
      relative: {
        today: t(loc, 'palmares.relations.relative.today'),
        yesterday: t(loc, 'palmares.relations.relative.yesterday'),
        daysAgo: (count: number) =>
          formatMessage(palmaresManifest, 'palmares.relations.relative.days_ago', loc, { count }),
        weeksAgo: (count: number) =>
          formatMessage(palmaresManifest, 'palmares.relations.relative.weeks_ago', loc, { count }),
        monthsAgo: (count: number) =>
          formatMessage(palmaresManifest, 'palmares.relations.relative.months_ago', loc, { count }),
        yearsAgo: (count: number) =>
          formatMessage(palmaresManifest, 'palmares.relations.relative.years_ago', loc, { count }),
      },
      tooltip: {
        matchesAlly: (count: string) =>
          formatMessage(palmaresManifest, 'palmares.relations.tooltip.matches_ally', loc, { count }),
        matchesEnemy: (count: string) =>
          formatMessage(palmaresManifest, 'palmares.relations.tooltip.matches_enemy', loc, { count }),
        fragsDealt: (count: string) =>
          formatMessage(palmaresManifest, 'palmares.relations.tooltip.frags_dealt', loc, { count }),
        deathsSuffered: (count: string) =>
          formatMessage(palmaresManifest, 'palmares.relations.tooltip.deaths_suffered', loc, { count }),
      },
      core: {
        withThem: t(loc, 'palmares.relations.core.with_them'),
        liftTooltip: t(loc, 'palmares.relations.core.lift_tooltip'),
        seenThisWeek: (count: string) =>
          formatMessage(palmaresManifest, 'palmares.relations.core.seen_this_week', loc, { count }),
        recentForm: t(loc, 'palmares.relations.core.recent_form'),
      },
      donut: {
        wins: t(loc, 'palmares.relations.donut.wins'),
        losses: t(loc, 'palmares.relations.donut.losses'),
        personalAvg: t(loc, 'palmares.relations.donut.personal_avg'),
        pointsUnit: t(loc, 'palmares.relations.donut.points_unit'),
      },
      filterEmptyTitle: t(loc, 'palmares.relations.filter_empty_title'),
      filterEmptyDescription: t(loc, 'palmares.relations.filter_empty_description'),
      moments: {
        sectionTitle: t(loc, 'palmares.relations.moments.section_title'),
        toggleShow: t(loc, 'palmares.relations.moments.toggle_show'),
        toggleHide: t(loc, 'palmares.relations.moments.toggle_hide'),
        unavailable: t(loc, 'palmares.relations.moments.unavailable'),
        heatmapEmpty: t(loc, 'palmares.relations.moments.heatmap_empty'),
        heatmapByHour: t(loc, 'palmares.relations.moments.heatmap_by_hour'),
        heatmapByDay: t(loc, 'palmares.relations.moments.heatmap_by_day'),
        heatmapByDayMoment: t(loc, 'palmares.relations.moments.heatmap_by_day_moment'),
        tooltipPlayer: t(loc, 'palmares.relations.moments.tooltip_player'),
        tooltipHourSlot: t(loc, 'palmares.relations.moments.tooltip_hour_slot'),
        tooltipDaySlot: t(loc, 'palmares.relations.moments.tooltip_day_slot'),
        tooltipDayMomentSlot: t(loc, 'palmares.relations.moments.tooltip_day_moment_slot'),
        tooltipMatches: t(loc, 'palmares.relations.moments.tooltip_matches'),
        tooltipEmptyCell: t(loc, 'palmares.relations.moments.tooltip_empty_cell'),
        dayLabels: [
          t(loc, 'palmares.relations.moments.day_0'),
          t(loc, 'palmares.relations.moments.day_1'),
          t(loc, 'palmares.relations.moments.day_2'),
          t(loc, 'palmares.relations.moments.day_3'),
          t(loc, 'palmares.relations.moments.day_4'),
          t(loc, 'palmares.relations.moments.day_5'),
          t(loc, 'palmares.relations.moments.day_6'),
        ],
        momentLabels: [
          t(loc, 'palmares.relations.moments.moment_morning'),
          t(loc, 'palmares.relations.moments.moment_afternoon'),
          t(loc, 'palmares.relations.moments.moment_evening'),
          t(loc, 'palmares.relations.moments.moment_night'),
        ],
        momentShortLabels: [
          t(loc, 'palmares.relations.moments.moment_morning_short'),
          t(loc, 'palmares.relations.moments.moment_afternoon_short'),
          t(loc, 'palmares.relations.moments.moment_evening_short'),
          t(loc, 'palmares.relations.moments.moment_night_short'),
        ],
        momentHelp: [
          t(loc, 'palmares.relations.moments.moment_help_morning'),
          t(loc, 'palmares.relations.moments.moment_help_afternoon'),
          t(loc, 'palmares.relations.moments.moment_help_evening'),
          t(loc, 'palmares.relations.moments.moment_help_night'),
        ],
        rivalriesTitle: t(loc, 'palmares.relations.moments.rivalries_title'),
        rivalriesEmpty: t(loc, 'palmares.relations.moments.rivalries_empty'),
        enemyMatches: (count: string) =>
          formatMessage(palmaresManifest, 'palmares.relations.moments.enemy_matches', loc, { count }),
        recentShort: t(loc, 'palmares.relations.moments.recent_short'),
        globalShort: t(loc, 'palmares.relations.moments.global_short'),
        rollingTitle: t(loc, 'palmares.relations.moments.rolling_title'),
        cumulativeFragTitle: t(loc, 'palmares.relations.moments.cumulative_frag_title'),
        outcomeWin: t(loc, 'palmares.relations.moments.outcome_win'),
        outcomeLoss: t(loc, 'palmares.relations.moments.outcome_loss'),
        outcomeOther: t(loc, 'palmares.relations.moments.outcome_other'),
      },
    },
    seasonPass: {
      retry: t(loc, 'palmares.errors.retry'),
      unavailableTitle: t(loc, 'palmares.season_pass.unavailable_title'),
      unavailableDescription: t(loc, 'palmares.season_pass.unavailable_description'),
      activeCard: t(loc, 'palmares.season_pass.active_card'),
      completedCard: t(loc, 'palmares.season_pass.completed_card'),
      inProgressCard: t(loc, 'palmares.season_pass.in_progress_card'),
      remainingPassesCard: t(loc, 'palmares.season_pass.remaining_passes_card'),
      cosmeticsUnlockedCard: t(loc, 'palmares.season_pass.cosmetics_unlocked_card'),
      xpUnlockedCard: t(loc, 'palmares.season_pass.xp_unlocked_card'),
      lootCard: t(loc, 'palmares.season_pass.loot_card'),
      challengesCard: t(loc, 'palmares.season_pass.challenges_card'),
      challengesTitle: t(loc, 'palmares.season_pass.challenges_title'),
      challengesUnavailable: t(loc, 'palmares.season_pass.challenges_unavailable'),
      completed: t(loc, 'palmares.season_pass.completed'),
      total: t(loc, 'palmares.season_pass.total'),
      xpAvailable: t(loc, 'palmares.season_pass.xp_available'),
      nextExpiry: t(loc, 'palmares.season_pass.next_expiry'),
      noExpiry: t(loc, 'palmares.season_pass.no_expiry'),
      premium: t(loc, 'palmares.season_pass.premium'),
      active: t(loc, 'palmares.season_pass.active'),
      cardRank: t(loc, 'palmares.season_pass.card_rank'),
      cardProgress: t(loc, 'palmares.season_pass.card_progress'),
      activePassTitle: t(loc, 'palmares.season_pass.active_pass_title'),
      selectedPassTitle: t(loc, 'palmares.season_pass.selected_pass_title'),
      activeTierTitle: t(loc, 'palmares.season_pass.active_tier_title'),
      activeTierProgress: t(loc, 'palmares.season_pass.active_tier_progress'),
      activeTierFallback: t(loc, 'palmares.season_pass.active_tier_fallback'),
      freshnessLastSync: (date: string) =>
        formatMessage(palmaresManifest, 'palmares.season_pass.freshness_last_sync', loc, { date }),
      carousel: {
        prevAriaLabel: t(loc, 'palmares.season_pass.carousel.prev_aria_label'),
        nextAriaLabel: t(loc, 'palmares.season_pass.carousel.next_aria_label'),
        viewDetailAriaLabel: (title: string) =>
          formatMessage(palmaresManifest, 'palmares.season_pass.carousel.view_detail_aria_label', loc, {
            title,
          }),
      },
      obtained: t(loc, 'palmares.season_pass.obtained'),
      upcoming: t(loc, 'palmares.season_pass.upcoming'),
      otherPassesTitle: t(loc, 'palmares.season_pass.other_passes_title'),
      backToActive: t(loc, 'palmares.season_pass.back_to_active'),
      nowShowing: t(loc, 'palmares.season_pass.now_showing'),
      freeLabel: t(loc, 'palmares.season_pass.free_label'),
      noDescription: t(loc, 'palmares.season_pass.no_description'),
      noPassesTitle: t(loc, 'palmares.season_pass.no_passes_title'),
      noPassesDescription: t(loc, 'palmares.season_pass.no_passes_description'),
      status: {
        active: t(loc, 'palmares.season_pass.status.active'),
        in_progress: t(loc, 'palmares.season_pass.status.in_progress'),
        completed: t(loc, 'palmares.season_pass.status.completed'),
        not_started: t(loc, 'palmares.season_pass.status.not_started'),
      },
      content: {
        creditsLabel: t(loc, 'palmares.season_pass.content.credits_label'),
        spartanPointsLabel: t(loc, 'palmares.season_pass.content.spartan_points_label'),
        xpBoostsLabel: t(loc, 'palmares.season_pass.content.xp_boosts_label'),
        challengeSwapsLabel: t(loc, 'palmares.season_pass.content.challenge_swaps_label'),
        cosmeticsLabel: t(loc, 'palmares.season_pass.content.cosmetics_label'),
        armorLabel: t(loc, 'palmares.season_pass.content.armor_label'),
        cosmeticsSplitLabel: t(loc, 'palmares.season_pass.content.cosmetics_split_label'),
        tiersLabel: t(loc, 'palmares.season_pass.content.tiers_label'),
        rarityTitle: t(loc, 'palmares.season_pass.content.rarity_title'),
        typeTitle: t(loc, 'palmares.season_pass.content.type_title'),
      },
    },
  }
}
