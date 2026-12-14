/** Textes de l'aide en anglais (contrat : `contract.ts`). */
import type { HelpText } from './contract'

export const EN_TEXT = {
  tabs: {
    glossary: 'Glossary & Concepts',
    releaseNotes: 'Release Notes',
  },
  page: {
    title: 'Help',
    subtitle: 'LevelUp documentation and concepts',
  },
  releaseNotes: {
    loading: 'Loading release notes…',
    error: 'Unable to load release notes.',
    title: 'Release Notes',
  },
  glossary: {
    title: 'Glossary & Concepts',
    search: {
      placeholder: 'Search a term or a definition…',
      sectionsLabel: 'Glossary sections',
      emptyTitle: 'No results',
      emptyDescription:
        'No term matches your search. Try a different wording.',
    },
    sections: [
      {
        title: 'Performance Metrics',
        entries: [
          {
            term: 'LUSR',
            definition:
              "Skill rating based on TrueSkill 2, adapted for Halo Infinite. Think of it as the equivalent of CSR (the official ranked rating) for unranked modes: where CSR is assigned by Halo for ranked playlists, LUSR is computed locally by LevelUp across all other modes (arena, btb, social, fun…) using the same TrueSkill logic. Computed separately for each playlist group. Starts at 1 500 with an initial uncertainty (σ) of 350 that decreases with each match. Only Win/Loss/Tie outcomes count — DNF counts weakly (0.15). An inactivity drift is applied after 1+ day without playing to reflect potential rust.",
            formula:
              'Displayed LUSR = μ − 3σ\n\nΔμ = 32 × (composite_score − 0.5) × group_weight\nComposite score = 0.31×(kills/expected) + 0.28×(expected deaths/deaths) + 0.23×(damage/expected) + 0.13×(accuracy delta) + 0.05×(win factor)\n\nGroup weights: ranked 1.0 · arena 0.8 · btb 0.7 · fun 0.25\nCap: ±100 pts per match',
            example:
              'A player with μ = 1 700 and σ = 80 displays LUSR 1 460. After 2 weeks inactive, σ rises ~13 pts (1 pt/day, capped at 14 days), making the next match more impactful in both directions.',
          },
          {
            term: 'Performance Score',
            definition:
              'Relative 0–100 score measuring the contribution of a player in a match vs their own history. Computed from 13 weighted metrics — each metric is converted to a percentile rank over the player\'s past matches. Requires at least 10 historical matches to activate. Bot-resistant: if bots were on the player\'s team, a corrective bonus is applied based on the MMR gap.\n\nObjective modes (Flag, Strongholds, King of the Hill, Oddball, VIP): the 13 metrics give the combat score, and two more measures are blended in. The objective: the share of the team objective taken in the match, and the objective index of the match. The support: returns, secures, carriers and returners downed, per minute and as a share of the team support. Each is ranked against the player\'s own history in the same mode, and weighs more the larger the share of the team objective or support the player did, up to half of the score; the combat score keeps at least half. A player who carries the objective with few kills is no longer marked down for it, and one who only fights, with nothing for the objective, can lose a few points. Without objective data (Halo 5, a match without objective stats) the score is the combat score alone.',
            formula:
              'Score = Σ(percentile_rank × weight) / Σ(active weights), clamped 0–100\n\nMain weights:\n0.14 × kills/min · 0.11 × Combat efficiency · 0.10 × deaths/min (inverted)\n0.10 × personal score/min · 0.09 × kills vs expected\n0.09 × offensive conversion · 0.07 × deaths vs expected\n0.06 × damage/min · 0.06 × heroic medals · 0.05 × defensive resistance\n0.04 × accuracy · 0.04 × rank vs expected\n\nObjective modes:\nScore = (1 − a_obj − a_sup) × combat + a_obj × objective + a_sup × support\na_obj = 0.12 + 0.38 × share of the team objective\na_sup = 0.38 × share of the team support\na_obj + a_sup capped at 0.50 (the combat score keeps at least half)',
            example:
              '80/100 in a match = the performance was in the top 20 % of the player\'s own historical performances across those metrics.',
          },
          {
            term: 'Offensive Conversion',
            definition:
              'Offensive efficiency: measures how much damage is needed to convert a kill. The {{HP}} coefficient is the total health needed to down a Spartan in the current title and adjusts automatically to the selected game (on Halo Infinite: 229 points, the life read on the damage counter of the game). Above 1.0 = kills are finished with less damage than a full Spartan\'s health (accuracy, headshots that skip the shield). Below = damage is wasted (unconverted assists, poor follow-up).',
            formula:
              'Offensive conversion = {{HP}} × (kills + assists/3) / damage_dealt\n\nElite reference (gauge): 0.90',
            example:
              'With the {{HP}} HP baseline: many kills for little damage gives a high conversion (> 1.0); lots of damage for few kills, a low one (< 1.0).\n\nWorked example (Halo Infinite, 229 HP): 10 kills, 6 assists, 2 800 damage → 229 × (10 + 2) / 2 800 ≈ 0.98, above the elite reference (0.90).',
          },
          {
            term: 'Defensive Resistance',
            definition:
              'Measures how much damage is absorbed per death. Uses the same baseline: {{HP}} total health to down a Spartan in the current title (on Halo Infinite: 229 points, the life read on the damage counter of the game). Above 1.0 = death occurs after absorbing more than a full Spartan\'s health (good resilience, forces enemies to commit a full magazine). Below = death occurs early in engagements, often from surprise or poor positioning.',
            formula:
              'Defensive resistance = damage_taken / ({{HP}} × deaths)\n\nElite reference (gauge): 1.65',
            example:
              'With the {{HP}} HP baseline: absorbing more than one Spartan\'s health before dying gives a resistance > 1.0; dying early, a resistance < 1.0.\n\nWorked example (Halo Infinite, 229 HP): 5 deaths, 1 400 damage taken → 1 400 / (229 × 5) ≈ 1.22, i.e. 1.22× a Spartan\'s health absorbed per death.',
          },
          {
            term: 'Combat profile',
            definition:
              "Three independent descriptors summarising play style (labels shown in French), calibrated on the distribution of the world's best players.\n\n• Offensive (damage→kill conversion): from Dispersé (dispersed) to Chirurgical (surgical).\n• Defensive (damage absorbed per death): from Fragile to Inébranlable (unshakable).\n• Activity (absolute engagement): from Passif (passive) to Agressif (aggressive).\n\nActivity compares the player's event pace to their lobby's average player — an ABSOLUTE engagement, unlike the Engagement Score which compares the player to their own norm. The top bands match world-leader level: it's normal not to reach them. Shown from 15 matches with data.",
            formula:
              "Offensive (avg_oc) — thresholds 0.78 / 0.81 / 0.85 / 0.90.\nDefensive (avg_dr) — thresholds 1.20 / 1.35 / 1.50 / 1.65.\nActivity — mean(player_pace / lobby_pace), thresholds 0.80 / 0.92 / 1.08 / 1.25 (1.0 = lobby pace).",
            example:
              "OC 0.87 → Précis (precise) · DR 1.29 → Exposé (exposed) · ratio 0.99 → Mesuré (measured): a precise finisher who dies a bit fast and engages at the lobby average.",
          },
          {
            term: 'KDA',
            definition:
              'Net result of a match: kills, plus one third of assists, minus deaths. This is the value the Halo API returns directly for each match. It can go negative: a player who dies more than their effective kills goes below zero. One third reflects that helping to down an opponent is worth less than doing it yourself: three assists are worth one kill.\n\nOver several matches, KDA is the average of the per-match values: the net total (kills + assists / 3 − deaths) divided by the number of matches. It is never a quotient by deaths, and it is not K/D (kills / deaths), which is a separate measure.\n\nReading: negative = deficit, 0 to 1 = even, above 1 = surplus. A reference measure but volume-sensitive: a very active player can show the same KDA as a passive one. The performance score complements this reading with 12 other measures.',
            formula:
              'KDA of a match = kills + assists / 3 − deaths\nKDA over several matches = (kills + assists / 3 − deaths) / number of matches',
            example:
              '15 kills, 4 assists, 6 deaths → KDA = 15 + 4/3 − 6 ≈ 10.33\n4 kills, 3 assists, 9 deaths → KDA = 4 + 3/3 − 9 = −4.00 (below zero: more deaths than effective kills)\n0 kills, 0 assists, 0 deaths → KDA = 0.00\nOver the first two matches: KDA = (10.33 − 4.00) / 2 ≈ 3.17',
          },
          {
            term: 'Lead share',
            definition:
              "Share of the match time the player's team spends ALONE in the lead of the score, with the number of lead changes. A team leads when it is alone in front: when tied nobody leads, and the first time a team takes the lead is not a lead change.\n\nThe figure is read from the replay score, over the part of the match actually played (from kickoff to the end). A mode where the score moves too rarely (flag, hill, bomb) has no lead share: a dash replaces the percentage, never zero. The same goes for a match whose film was not read.\n\nOver several matches, the average only counts the matches that have a figure.",
            formula:
              'Lead share = time alone in the lead / played match duration\n\nLead change = change of leader (a tie suspends the leader, it does not close it)',
            example:
              "In a 10-minute match where the player's team is alone in the lead for 6 minutes and tied for 1 minute, the lead share is 60%.",
          },
          {
            term: 'Accuracy by weapon',
            definition:
              "The Accuracy block gives, for each weapon, its hits over its shots. The \"All weapons\" row comes from the game's counter; each weapon comes from the match film. An accuracy preceded by \"≈\" is estimated: the film does not allow an exact count of that weapon's shots or hits.\n\nThe bar reads from left to right: one segment per body zone hit (head, torso, pelvis, arms, legs, then \"No zone\"), whose length is its share of shots; the gray part on the right is the missed shots. When the film does not give zones, the bar has a single color and \"heads —\" replaces the head share.\n\nUnder the bar, \"heads\" is the share of hits that landed on the head. It counts every hit to the head, whatever the weapon and whether or not it deals extra damage. It is not the same measure as Halo's headshot kills, which only count the finishing shot.",
            formula:
              'Accuracy = hits / shots\nHead share = hits to the head / hits\nZone segment = accuracy × share of the zone in hits',
            example:
              '40 shots, 18 hits including 6 to the head: accuracy 45%, heads 33% of hits, head segment 15% of shots.',
          },
          {
            term: 'Hit zones',
            definition:
              "The silhouette shows where hits land: each body zone of the target is colored by its share of hits, in five steps (under 10%, 10 to 20%, 20 to 30%, 30 to 40%, 40% and above). The view is from the front: the target's right is on the left of the screen. Choosing a weapon in the Accuracy block shows its zones.\n\nHits whose zone the film does not give, often from explosions, are counted apart under \"No zone\". Zones come from the film: a match whose replay predates zone reading has unknown zones. Over a period that mixes both, shares are computed on the matches with known zones only.\n\nIn Trends, the \"Hit zones\" grid follows these shares month by month, then by horizon, for the chosen weapon.",
          },
        ],
      },
      {
        title: 'Participation Profile',
        entries: [
          {
            term: 'Impact',
            definition:
              'Normalised offensive conversion on shared squad matches. Measures offensive efficiency: how much damage is needed to convert a kill. The {{HP}} coefficient represents total Spartan health in the current title (on Halo Infinite: 229 points, the life read on the damage counter of the game). Above 0.90 (elite reference): efficient conversion. Below: wasted damage or unconverted assists.',
            formula: 'Impact = {{HP}} × (kills + assists/3) / damage dealt\nElite reference: 0.90',
            example: 'Worked example (Halo Infinite, 229 HP): 10 kills, 6 assists, 2 800 damage → 229 × 12 / 2 800 ≈ 0.98, above the elite reference.',
          },
          {
            term: 'Combat',
            definition:
              'Combat effectiveness on shared matches: rewards high-quality kills (headshots, perfect kills) and aiming accuracy. Headshots and perfect kills each count as half a kill, then the total is multiplied by an accuracy factor.',
            formula: 'Combat = (kills + ½ headshots + ½ perfect kills) × (1 + accuracy × 0.4)',
            example: '8 kills, 4 headshots, 1 perfect kill, 45% accuracy → (8 + 2 + 0.5) × 1.18 ≈ 12.4.',
          },
          {
            term: 'Survival',
            definition:
              'Normalised defensive resistance on shared matches. Measures ability to absorb damage before dying. Uses the same baseline as Impact: {{HP}} total health to down a Spartan in the current title (229 on Halo Infinite). Above 1.65 (elite reference): engagements are survived well beyond a full life. Below 1.0: death occurs early in most exchanges.',
            formula: 'Survival = damage taken / ({{HP}} × deaths)\nElite reference: 1.65',
            example: '5 deaths, 1 800 damage taken → 1 800 / 1 125 ≈ 1.60: close to the elite reference (1.65).',
          },
          {
            term: 'Support',
            definition:
              'Assist contribution on shared matches. Each assist is weighted by 50 — the same weight Halo assigns assists in the personal score — allowing Support to be compared with kill contribution on a common scale.',
            formula: 'Support = assists × 50',
            example: '12 assists → Support = 600.',
          },
          {
            term: 'Score',
            definition:
              'Residual personal score after subtracting direct kill and assist contribution. Captures added value from medals, streaks and game-mode actions (point defences, bonus captures, etc.) not counted in the other axes.',
            formula: 'Score = personal score − (kills × 100) − (assists × 50) − objective score, ≥ 0',
            example: 'Personal score 2 400, 8 kills, 4 assists, 200 objective pts → 2 400 − 800 − 200 − 200 = 1 200.',
          },
          {
            term: 'Objective',
            definition:
              'Objective participation OF EACH MATCH: the share the player takes of their team\'s objective, taking and supporting included (captures, grabs, returns, secures, capture assists, carrier kills counted at half…). Only objective matches count (Flag, Zones, King of the Hill, Oddball, Stockpile, Extraction, VIP): Slayer matches do not dilute the value, and the axis disappears when no objective match is in scope. The score is not compared with any history and does not depend on carry time: a player who escorts, returns or kills carriers is measured on their support. Over several matches, it is the average of the match scores. A match the player did not finish is left out of the average. On the Squad radar the axis is shown only when every selected player has a measured score; otherwise it is hidden for all players, never shown as 0.',
            formula:
              'Match score = 100 × min(1; share × N / 2), share = the higher of the player\'s objective share and support share in their team, N = players in the team\nAxis value = average of the objective-match scores',
            example:
              'Team of 4: a fair share (25%) is worth 50/100, double (50%) or more is worth 100/100. With no objective action at all in the team, the score is 0.',
          },
        ],
      },
      {
        title: 'Match Narrative Badges',
        entries: [
          {
            term: 'How Badges Are Computed',
            definition:
              'Badges are determined from the score curve reconstructed kill-by-kill for each match. Only Win or Loss matches receive a badge (Tie and DNF are excluded). Matches with bot teammates may be excluded based on the configured preferences. Default sensitivity: "standard" (leadPct = 40 %, comebackPct = 35 %).',
            formula:
              'Thresholds (standard sensitivity):\n• leadThreshold = final_max_score × 0.40\n• comebackThreshold = final_max_score × 0.35\n\nDetection priority:\n1. Counter-Comeback (highest priority)\n2. Comeback\n3. Collapse\n4. Domination\n5. Humiliation',
            example:
              'Final score 50–32 (final_max_score = 50):\nleadThreshold = 50 × 0.40 = 20 kills lead\ncomebackThreshold = 50 × 0.35 = 17.5 kills gap before a reversal triggers',
          },
          {
            term: 'Domination',
            definition:
              'Victory in which the team maintained a significant and consistent lead throughout the match, never truly threatened. A badge of total control.',
            formula:
              'Conditions: Win + max player lead ≥ leadThreshold\n(and no comeback swing ≥ comebackThreshold)',
            example:
              'Final 50–28. The team always led by 20+ kills → Domination. If at some point the enemy closed to −5, that\'s too narrow to trigger another badge.',
          },
          {
            term: 'Humiliation',
            definition:
              "Defeat in which the enemy maintained an overwhelming lead from start to finish. The team never had a real chance to turn things around.",
            formula:
              'Conditions: Loss + max enemy lead ≥ leadThreshold\n(and no comeback swing ≥ comebackThreshold)',
            example:
              'Final 32–50. The enemy always led by 20+ kills → Humiliation.',
          },
          {
            term: 'Comeback',
            definition:
              'Victory after being significantly behind. The team was in a losing position (deficit ≥ threshold) at some point before turning the match around and winning.',
            formula:
              'Conditions: Win + the enemy had a lead ≥ comebackThreshold before the end of the match',
            example:
              'Final 50–45. At mid-match the team was −18 kills behind. The match was turned around → Comeback.',
          },
          {
            term: 'Collapse',
            definition:
              'Defeat after being in a strong position. The team led significantly at some point before falling apart and losing.',
            formula:
              'Conditions: Loss + the team had a lead ≥ comebackThreshold before the end of the match',
            example:
              'Final 45–50. At mid-match the team led by +18 kills. The enemy caught up → Collapse.',
          },
          {
            term: 'Counter-Comeback',
            definition:
              'The rarest badge: victory after a double reversal. The team led, then was overtaken and fell behind, before reclaiming the advantage and winning. Both teams had a significant lead at some point.',
            formula:
              'Conditions: Win + the team had a lead ≥ comebackThreshold at some point\n+ the enemy also had a lead ≥ comebackThreshold at another point\n(highest priority — detected before Comeback)',
            example:
              'The team led +20 in the first half. The enemy came back and overtook it by −18. The team pushed back and won 50–47 → Counter-Comeback.',
          },
        ],
      },
      {
        title: 'Data & Sync',
        entries: [
          {
            term: 'Sync',
            definition:
              'Process that fetches matches from the Halo Waypoint API and writes them to the local DuckDB database. Once a player\'s history is complete, only new matches are fetched. Until then, each automatic sync catches up to 200 older matches, one pass every 10 minutes, until the whole history is stored. Custom games are not synced.',
            example:
              'With 5 matches played since the last sync, delta sync fetches only those 5 matches, leaving the 500 already stored untouched.',
          },
          {
            term: 'Backfill',
            definition:
              'Retroactive recalculation or population of missing data on already-synced history. Useful after an update that introduces a new field (e.g. shots_fired, skill rank, medals): backfill computes that field for all existing matches.',
            example:
              'After adding badge computation in v6.2, a backfill was run to calculate Comeback/Collapse/Counter-Comeback badges on all previously synced history.',
          },
          {
            term: 'Mode Normalisation',
            definition:
              'Resolution of a unique display name from the raw variants returned by the Waypoint API. The API may return "BTB Slayer", "BTB-Slayer" or "Big Team Battle Slayer" for the same mode — normalisation unifies them as "BTB — Slayer" via the mode_pair_overrides table.',
            example:
              'The mode_pair_overrides table in metadata.duckdb contains ~29 FR/EN overrides for ambiguous cases.',
          },
          {
            term: 'Refresh Frequencies',
            definition: 'LevelUp uses several data freshness levels depending on the page.',
            example:
              'Live (every page open): Home, Last Match.\nQuery cache 5–10 min: Stats, Palmares, Squad.\nManual sync: triggered by the "Sync now" button in Settings › Data & Media.\nAuto background: media is re-indexed after every sync.',
          },
        ],
      },
      {
        title: 'Ascension: Dimension Profile',
        entries: [
          {
            term: 'Ascension',
            definition:
              "The LevelUp section that answers three questions, one per tab:\n• Profile: how the player plays, measured on six dimensions and compared with the other players of the same matches.\n• Progress: what the player is working on (current focus, running objectives, coach suggestions, running arc).\n• Journey: what has been accomplished (rating over 12 months, prestige, game challenges, journal, records, streaks, next milestones).\n\nThe former Objectives, Training and Achievements tabs no longer exist: their content is spread across these three tabs.",
          },
          {
            term: 'Dimension',
            definition:
              "A group of in-game measures. Six dimensions:\n• Shooting: accuracy, main weapon accuracy, damage per kill, perfect kills.\n• Survival: average life duration, damage taken per death, shield recharges, deaths away from teammates.\n• Duels: opening duel balance, shieldless kills, revenge kills (kill distance and death distance: see Position).\n• Teamplay: assists, kills set up by a teammate, time near a teammate, distance to teammates, time as best player.\n• Objective: shares of objective captures, defenses and holding, objective kills, flag grabs.\n• Resources: power weapons taken, kills per power weapon taken, powerups activated, kills under powerups, uses per equipment taken.\n\nThe \"Dimension detail\" table lists the measures of one dimension at a time. A measure is shown only if the title provides it; a dimension left without any measure to show is removed.\n\nNot to be confused with the axes of the \"Participation Profile\" section (Squad page), which are a different reading.",
          },
          {
            term: 'Position',
            definition:
              "The place of a measure among the human players of the same matches, from 0 to 100. For each match, the player is ranked as a percentage among the players of the match who have the measure; the position is the average of these ranks over the matches of the period. 50 = the median; 80 = better than 8 players out of 10.\n\n• A measure where less is better (damage per kill, deaths away from teammates, distance to teammates) is inverted.\n• Ties take the average rank.\n• A match where the player is the only one with the measure does not count.\n• A measure only has a position from 20 matches counted.\n• The position of a dimension is the average of the positions of its measures.\n• Kill distance and death distance describe a style of play: they have a position, but enter neither the position of their dimension nor the strengths and points to work on.",
          },
          {
            term: 'Film-based measure',
            definition:
              "A measure computed from the match film. It only counts the matches whose film was read, and does not go back beyond 12 months. The other measures come from the match sheet and cover every match of the period. The detail table shows, for each measure, the number of matches counted; the profile header shows on how many matches the film was read.",
          },
          {
            term: 'Analysis period',
            definition:
              "The window of matches behind the profile: 30 days, 90 days (default), season or 12 months. Under 30 matches in the period, it is widened to the latest 50 matches, without going beyond 12 months; the header says so. Under 30 matches in total, the tab shows \"Profile in progress\" instead of the dimensions. Each position is also computed over the previous period of the same length, to spot a change.",
          },
          {
            term: 'Match scope',
            definition:
              "Which matches the profile uses: All, Ranked or Unranked, next to the analysis period. Positions, strengths and weaknesses, and maps and modes are recomputed on the matches of the scope only; the next tier does not change. Each choice shows its match count. A scope under 30 matches stays selectable and shows \"Profile in progress\"; a scope with no match is grayed out. The choice is carried by the page address.",
          },
          {
            term: 'Dimension evolution',
            definition:
              "One small line per dimension: the position (0 to 100, common scale, median at 50) over each equal-length slice of the period, from 2 to 12 slices depending on the number of matches. Hovering gives the slice dates, the position and the match count. A slice with fewer than 20 matches has no point; under 40 matches in the period, no line is drawn.",
          },
          {
            term: 'Frag distance by weapon',
            definition:
              "In the Shooting dimension detail: for the weapons with the most frags (8 at most), the frag distance read from the film, in meters. The bar runs from the first to the third quartile, the mark shows the median, and the scale is common to all weapons. A weapon needs enough frags with a distance read to appear; the block only exists if the title provides film-based measures.",
          },
          {
            term: 'Profile type',
            definition:
              "The label of the dimension with the highest position: Shooter (Shooting), Survivor (Survival), Duelist (Duels), Team player (Teamplay), Objective player (Objective) or Resource manager (Resources). On a tie, the order of the dimensions above decides.",
          },
          {
            term: 'Strengths and points to work on',
            definition:
              "Measures where the player stands out from the other players of the same matches, listed in \"Profile at a glance\" and each detailed by a card (the player's value against the other players' value).\n\n• Strength: position of 65 or more.\n• To work on: position of 35 or less.\n• Improving or declining: a measure in between whose position moved by 10 points or more compared with the previous period of the same length.\n• Lever toward the next tier: with a reliable rating, \"To work on\" starts with the two rating components that would earn the most points per match if the player matched the top of their own results, with the number of matches the gap to the tier represents at that pace. A player therefore always has an axis to work on to reach the next tier. Under each lever, its sub-levers: the profile measures that serve it (at most three, the lowest position first), with the player's value and the other players' value.\n\nAt least 20 matches counted per measure. At most three entries on each side, the farthest from 50. Zero is a valid result: \"No marked strength in the period\".",
          },
          {
            term: 'Next tier',
            definition:
              "The gap between the current rating and the next tier. In ranked matches, the gap is read in CSR points. In other modes, it is read in LUSR points, with the rating gain expected for each of the eight rating components (kills and deaths versus expected, win factor, damage efficiency, accuracy delta, medals, offensive conversion, defensive resistance) if it reached the top of the player's own results. See LUSR.",
          },
          {
            term: 'Maps and modes',
            definition:
              "The gap, in points, between the win rate on a map or mode and the player's overall win rate. Only maps and modes with enough matches are shown; \"No marked map or mode\" means none departs enough.",
          },
          {
            term: 'Level over a session',
            definition:
              "The average KDA of the match according to its rank in the play session (first match, second match, and so on). Shows whether performance rises or drops over an evening. See Sessions.",
          },
        ],
      },
      {
        title: 'Ascension: Objectives and Coach',
        entries: [
          {
            term: 'Current focus',
            definition:
              "The axis worked on first, one at a time. The block shows the level at the start, the current level and the target, with the smoothed series as a curve. The player picks it among the profile's points to work on. \"Change focus\" picks another axis (a radar axis or a rating component) and the targeted set of playlists; \"Pause\" suspends the focus (the block shows \"Paused\") and \"Resume\" restarts it; \"Close\" ends the focus, which appears in the Journey log with its result. Technically, the focus is the improvement campaign.",
          },
          {
            term: 'LevelUp objective',
            definition:
              "A measured figure with a target and a deadline, specific to LevelUp. Source: the coach, an arc, pilot mode or free creation (\"New objective\").\n\nEach line of the \"Running objectives\" block shows the source, the tier, the prestige points on success (when the objective earns any), the value against the target, the pace (target reached, not started yet, on track or behind the deadline, no deadline) and the deadline. \"Abandon\" removes an objective that does not come from an arc, with no points credited.\n\nA completed, expired or abandoned objective appears in the journey log; a completed-objective notification opens its row. Not to be confused with game challenges.",
          },
          {
            term: 'Objective tier',
            definition:
              "The difficulty level of an objective: Normal, Heroic, Legendary or Mythic. It is set at creation from the gap between the target and the player's usual level; when enough players have the measure, the position of the target among them caps it. The higher the tier, the more prestige points the objective earns. Not to be confused with the rating tier.",
          },
          {
            term: 'Game challenges',
            definition:
              "Official Halo challenges, offered by the game. They are separate from LevelUp objectives: the journal files them under \"Game challenges\" (one row per completed challenge, with the date and XP), and the \"Game challenges\" block of the Journey shows the challenges completed per week over 12 weeks, with the XP earned as a line on the right axis. The \"challenge completed\" and \"challenge added\" notifications open the journal on this type of event.",
          },
          {
            term: 'Coach suggestions',
            definition:
              "Objectives proposed by the coach, to accept or ignore. Nothing is created without acceptance, except in pilot mode. Each suggestion shows:\n• why: the profile measure behind it;\n• the measure and the reach: \"reached k times out of n\";\n• the tier and the prestige points.\n\nA suggestion is measurable (the server can count its measure) and reachable: the target was reached 3 to 12 times over the player's last 20 units (match, session or slice, depending on the objective model). Under 3, the target is too hard; over 12, too easy: in both cases nothing is proposed. \"Accept\" creates the objective; \"Ignore\" removes the suggestion. When nothing stands out, the block shows \"No suggestion\".",
          },
          {
            term: 'Proactive coach',
            definition:
              "A setting (Settings, Analysis) that turns on the coach suggestions: objectives and arcs calibrated on recent results. A suggestion only appears if its target has already been reached a few times recently, and comes with Accept and Ignore buttons. On by default.",
          },
          {
            term: 'Pilot mode',
            definition:
              "A switch in the \"Running objectives\" block. When on, the coach assigns objectives without approval, within daily, weekly and monthly caps. Objectives assigned this way carry the \"Pilot\" source.",
          },
          {
            term: 'Coach tracking (administration)',
            definition:
              "The Coach tab of the administration: what became of all coach proposals over 30 days, 90 days or 12 months, all players combined (proposed, accepted, succeeded, ignored, expired unanswered, superseded, obsolete), the share of candidates dropped by the reach rule (too easy or too hard), and a breakdown by profile measure with the success rate of accepted proposals.",
          },
          {
            term: 'Arc',
            definition:
              "A chain of objectives in order. Only the current step progresses; a missed step stays visible. Step statuses: done, current, upcoming, missed. An arc is picked from the title's preset arcs (\"Adopt\") or created (\"Create an arc\"). A freely created arc has no step and shows as \"Arc with no step\". \"Abandon the arc\" (with confirmation) deletes the arc; when it has a running objective, you choose to abandon those objectives (no points) or keep them (they become standalone and return to the running objectives); the block then goes back to choosing or creating an arc, and the coach may suggest the arc again. Completing an arc earns a prestige points bonus, equal to a fraction of the points of the arc's objectives. Each completed step and each completed arc appears in the journal.",
          },
          {
            term: 'Squad objective',
            definition:
              "An objective shared by a saved squad, shown in the \"Squad objectives\" block under the figures banner of the Squad page, whatever the tab. Each member has a progress bar toward the target, counted over the matches played together since launch; the bar turns green when the target is reached. A match counts if the whole squad roster plays in it and no teammate from another saved squad is in it; unknown players are ignored.\n\nThe objective succeeds when all registered members have reached the target. Each member then receives prestige points, once per objective, according to the tier chosen when joining the objective (Heroic by default). A member who has not registered does not block the success and is not credited; they appear dimmed as \"Not enrolled\" and are left out of the \"N of M\" count. The displayed progress is recomputed on load; the success and the points are recorded after each member's sync.\n\nWith no objective running, the block offers suggestions with their reason and reach (\"reached in k sessions out of n\" for a cumulative objective) and a \"Launch\" button. \"Join\" registers a member for a launched objective; \"Abandon\" asks for confirmation. If the chosen lineup is not a saved squad, the block offers to save it.",
          },
          {
            term: 'Squad orientation',
            definition:
              "Block of the same name in \"Squad objectives\": the squad position on the six Profile dimensions (Shooting, Survival, Duels, Teamplay, Objective, Resources), from 0 to 100, 50 being the median of the other players in the same matches. The solid dot is the squad, each small dot a measured member; hovering gives the player and the value. The dimension at 35 or below is marked \"To work on\", the one at 65 or above \"Strength\". A member without enough matches is listed without a dot, \"profile in progress\". When no dimension has a value, the block says so in a dashed box.",
          },
        ],
      },
      {
        title: 'Ascension: Journey and Prestige',
        entries: [
          {
            term: 'Journey log',
            definition:
              "All journey events in one place, newest first, filterable by kind: Objectives (completed, expired or abandoned, and squad objective successes), Arcs, Records, Milestones, Streaks, Tiers, Game challenges, Prestige levels. A notification for a completed objective, a completed arc, a prestige level gained or a game challenge opens its row directly. The journal creates no data: it reads the objectives, arcs, records, milestones, streaks, tiers and challenges already recorded.",
          },
          {
            term: 'Rating and events over 12 months',
            definition:
              "The LUSR rating curve over 12 months, with a marked point for each journey event; hovering gives the detail.",
          },
          {
            term: 'Prestige',
            definition:
              "LevelUp's own progression, independent of the official Halo rank. Prestige points come from completed objectives (according to their tier), completed arcs (bonus) and completed squad objectives. The harder an objective, the more it pays.\n\nThe Prestige block of the Journey shows:\n• the level, the points and the threshold of the next level (\"Maximum level\" at the top); levels are named point thresholds;\n• the current streak bonus (see Streak bonus);\n• the points earned per week over 12 weeks, by source: objectives, arcs, streak bonus, other sources;\n• friends' prestige: the total points of each followed friend, compared with the player's, with the level thresholds.\n\nEach level gained adds a \"Prestige levels\" row to the journal. A title with no prestige points shows \"Prestige disabled\".",
          },
          {
            term: 'Streak',
            definition:
              "A run of consecutive days or weeks that satisfy a condition. Four types: a match per day, a performance per day (main stat above the personal threshold), five matches per week, weekly KDA above the personal threshold. One shield per month protects a missed period: the streak then goes \"paused\" instead of being interrupted. Without a shield, it is interrupted; the interruption keeps its date, and the bonus restarts from zero.\n\nThe \"Activity and streaks\" block shows one square per day over 13 weeks and the list of streaks: running, paused or interrupted.",
          },
          {
            term: 'Streak bonus',
            definition:
              "A multiplier shown in the Prestige block, set by the length of the longest running streak (in days or weeks depending on the type): ×1.10 from 4, ×1.25 from 8, ×1.50 from 15, ×1.75 from 30; ×1 under 4. When an objective, an arc or a squad objective is completed, the player also receives the bonus points (points × (multiplier − 1), rounded) as a separate \"Streak bonus\" line; each squad member counts with their own streak. The journal files under \"Streaks\" one row per interrupted streak and one row per running streak that has a multiplier.",
          },
          {
            term: 'Record',
            definition:
              "The best value reached on a measure. The \"Records\" block compares, for each measure, the best match of the last 90 days with the career record. A broken record adds a \"Records\" row to the journal, with the record's period (30 days, 90 days or career).",
          },
          {
            term: 'Milestone',
            definition:
              "A volume threshold crossed automatically, with nothing to activate: matches played, wins, kills, headshots, assists. The catalog depends on the title. Example (Halo Infinite): 100 matches played earn the \"Centurion\" milestone. The \"Next milestones\" block shows the closest ones; earned milestones appear in the journal.",
          },
          {
            term: 'Rating tier',
            definition:
              "A tier promotion of the rating, traced by the promotion notification and filed under \"Tiers\" in the journal. Not to be confused with an objective tier.",
          },
        ],
      },
      {
        title: 'Navigation & Organisation',
        entries: [
          {
            term: 'Sessions',
            definition:
              'Automatic grouping of consecutive matches separated by less than 2 hours of inactivity. A session represents a continuous "gaming evening". Session analysis shows how performance evolves within a session (fatigue, warm-up, etc.).',
            example:
              '5 matches played between 8 PM and 10:30 PM → 1 session.\nA 6th match at 1 AM → a new, separate session.',
          },
          {
            term: 'Squad',
            definition:
              'A lineup of teammates analyzed together: Squad pages compute aggregated stats on matches played together (synergies, contributions, intensity heatmap). Several squads can be saved, named and reloaded.\n\nNot to be confused with Groups: a squad is an analysis lineup, it grants no data access.',
          },
          {
            term: 'Groups',
            definition:
              'Family/friend circles that define which databases can be accessed to explore stats. Inviting a member (via their Xbox sign-in) opens mutual access to each other’s data.\n\nNot to be confused with Squad: a group manages data ACCESS; a squad is a teammate analysis lineup.',
          },
          {
            term: 'Explorer',
            definition:
              'Drilldown view of all matches with cascade filters: map, mode, playlist, outcome, date, session. Enables fine-grained analysis and navigation to each match detail view.',
          },
          {
            term: 'Color Accessibility',
            definition:
              'Setting in the Accessibility tab (Settings) that switches the entire interface to the Okabe-Ito (2008) color palette. This palette uses 8 colors distinguishable by the three main types of color blindness (protanopia, deuteranopia, tritanopia). The preference is stored locally and does not affect other players.',
            example:
              'If the red/green performance bars look the same, the Okabe-Ito palette makes them distinguishable: the same performance levels are then encoded in sky blue, bluish green, yellow, orange and vermillion — distinct for all vision types.',
          },
          {
            term: 'Palmares',
            definition:
              'Section grouping rankings (local leaderboard by playlist/season), relationships (frequent allies, nemeses, frequent victims), player-vs-player comparison, and the Halo season pass.',
          },
        ],
      },
    ],
  },
} satisfies HelpText
