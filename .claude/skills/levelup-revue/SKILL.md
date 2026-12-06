---
name: levelup-revue
description: Complément LevelUp des skills adversarial-review et adversarial-audit (calibrage par dossier, lentilles et axes maison anti-ART, multi-titre, couches, données, front, doctrine de référence, dette assumée, emplacement du registre). À lire avec adversarial-review avant de relire un diff LevelUp, et avec adversarial-audit avant d'auditer du code LevelUp.
---

# LevelUp : complément des revues et des audits

Ce skill ne remplace pas `adversarial-review` ni `adversarial-audit`. Il fournit ce qu'un relecteur générique ne connaît pas : les pièges de LevelUp.

Chaque lentille ci-dessous se colle **telle quelle** dans le prompt d'un relecteur ou d'un auditeur, une par sous-agent.

## 1. Calibrage LevelUp

| Le diff touche… | Revue |
|---|---|
| `persist/`, `sync/`, `migration/`, dblease, tables append-only | Obligatoire, lentille L1, relecteur Sonnet ciblé |
| `platform/auth`, jetons, mise en commun (`Pool`), ownership, `PlayerDirectory` | Obligatoire, relecteur ciblé |
| Nouvelle capability, nouvel adapter, frontière multi-titre | Obligatoire, lentille L2 |
| Indicateur, LUSR, note de performance, agrégat | Obligatoire, lentille L4 |
| Page, graphe, hook web | Lentille L5, en fin de jalon |

## 2. Lentilles et axes

Les lentilles L1 à L5 servent à la revue d'un diff. Elles servent aussi d'axes d'audit, sous les noms A-ART, A-MULTI, A-COUCHES, A-DONNEES et A-FRONT.

**L1 / A-ART : écritures DuckDB (bug ART #23645).**
- Toute écriture per-match sur une base partagée passe par `persist.BatchBuilder.Submit()` puis un `Persister`, en INSERT seulement.
- Pas d'UPSERT ni de `ON CONFLICT DO UPDATE` concurrent sur les tables critiques.
- Toute lecture d'une table append-only passe par la vue `<table>_latest` : une lecture brute sert des lignes périmées.
- Un seul process écrivain par base : jamais une ouverture RO et une RW sur le même fichier.
- Pour lire une base qu'un autre peut tenir en RW : `OpenReadForQuery`, jamais `OpenReadOnly` forcé.
- `duckdb.OpenReadWrite` n'est appelé que depuis la liste datée de l'ADR 0030.
- `shared_social` : `SharedSocialPersister` suivi d'un `CHECKPOINT`.
- Résumés du journal des morts : écrits par `insertKillSummaryRows` dans la transaction de leur passe (ADR 0039).
- Un garde-fou élargi (liste d'exceptions, motif assoupli) sans justification datée est un P0.

**L2 / A-MULTI : multi-titre.**
- Jamais `slug == "..."` : brancher sur `HasCapability` / `CapabilityMap` (cliquet `no_slug_comparison_test.go`).
- Jamais `filepath.Join(..., "data", ...)` : tout chemin passe par `PathResolver`.
- Aucun libellé FR ou EN en dur côté Go : `TitleSemanticAdapter` + TOML, ou catalogue `i18n.Msg`.
- Une capability absente produit `ErrCapabilityNotSupported` géré, jamais une panique ni les données d'un autre titre.
- Aucun import d'un paquet `internal/games/<titre>/` dans `analysis/`, `service/` ni `api/handlers`.

**L3 / A-COUCHES : frontières de couches.**
- Les gardes de `internal/archlint/` (table « Frontières de couches » de `CLAUDE.md`) : pas de SQL dans `api/`, `service/`, `analysis/` ; handlers sans `sync`, `persist` ni `platform/duckdb`.
- `os.Getenv` seulement dans `internal/config` et `cmd/`.
- Absence de ligne : `errors.Is(err, port.ErrNotFound)`, jamais `sql.ErrNoRows`.
- Web : imports entre features (`tools/lint-cross-feature-imports.mjs`), `echarts` seulement sous `components/charts/`, `fetch` seulement dans `lib/api/` et `lib/desktop/`, aucun `useQuery` dans un `.tsx` de `features/`.
- Les 10 anti-patterns de `CLAUDE.md` : code mort, compatibilité sans date, fichier de plus de 500 lignes ou fonction de plus de 80, littéral répété, ouverture DuckDB directe, nombre magique, logique métier dans un handler ou un composant, factorisation abandonnée, doc inversée, erreur ignorée.

**L4 / A-DONNEES : justesse des données.**
- Le KDA n'est jamais le quotient. Par match : la valeur native de l'API. Agrégat : `((frags + assists/3) - morts) / nb_matchs`. Le KDR (frags/morts) est distinct (ADR 0006). À l'écran : « FDA ».
- Tout filtre ou tri temporel passe par `COALESCE(x.start_time_utc, x.start_time AT TIME ZONE 'UTC')`, via `sqlfrag`.
- Les lecteurs de notes lisent les vues `_latest`. LUSR v2 seulement.
- Formule de LUSR ou de note de performance changée : la constante de révision (`PerformanceScoreRev` ou `LUSRRev`, ADR 0047) change dans le même commit.
- Modes à manches : le score affiché vient des manches (`analysis.ReadTeamScore`, ADR 0032).
- Les agrégats réutilisent les KPI dérivés existants. Unités 0..1 cohérentes de la base à l'UI.
- Les bots comptent partout.

**L5 / A-FRONT : web.**
- Aucune valeur hex ni classe Tailwind de couleur dans `features/` ou `components/` : tokens sémantiques seulement.
- Chaque texte existe dans chaque langue de `config/locales.toml`. Jamais `=== 'fr'` ni de liste de langues en dur (ADR 0040).
- Query keys dans `lib/query/keys.ts`. Tableaux par TanStack Table avec `useColumnSort`.
- `routeTree.gen.ts` n'est jamais édité à la main.
- FR sans anglicismes. Pas de bordure colorée à gauche d'une fiche.

## 3. Doctrine de référence pour un audit

Extraits à coller selon l'axe :
- `CLAUDE.md` : « Règles » (1 à 19), « Règles critiques — écritures DuckDB », « Frontières de couches », « Diagnostic de revue de code ».
- ADR (`docs/adr/`) les plus souvent concernées : 0006 (indicateurs), 0008 (chemins), 0013 et 0016 (écrivain unique), 0019, 0026 et 0030 (anti-ART), 0023 et 0038 (jetons), 0025 (title-agnostic), 0035 (annuaire des joueurs), 0036 (lectures par périmètre), 0040 (i18n), 0047 (révision des notes).
- Le skill du domaine : `arch-rules`, `db-schema`, `canonical-types`, `frontend-patterns`, `color-tokens`.

## 4. Dette connue et assumée : ne pas remonter

À coller dans chaque prompt d'auditeur. À relire avant chaque audit, car ce bloc vieillit.

```
DETTE CONNUE ET ASSUMÉE — NE PAS REMONTER
- Baseline golangci-lint : la dette existante est gelée ; ce n'est pas un constat.
- Les exemptions de seuil qui portent un commentaire de justification sont valides.
- Player DBs legacy sans contraintes : le motif SELECT-then-UPDATE-or-INSERT est la
  solution retenue, pas un défaut.
- Les entrées d'allowlist datées et justifiées des gardes (archlint, sync, platform/duckdb)
  sont valides.
- Décodeur de film (brique publique) : un champ que LevelUp ne lit pas y est normal.
```

## 5. Registre d'audit

Emplacement : `.ai/AUDIT_<PERIMETRE>_<AAAA-MM-JJ>.md`. Entrée au journal `.ai/thought_log.md`. Les P2 retenus vont dans `.ai/BACKLOG.md`.

## 6. Campagne de revue générale

Revue de qualité d'ensemble d'une plage de versions (exemple : `v8.2.0..HEAD`) : le code est-il cohérent, efficace, propre, pérenne et solide, et l'architecture tient-elle ce que les ADR promettent ? C'est une campagne au sens de `adversarial-audit` §1, pas un audit unique.

**Pilote** : un agent Fable, effort `high`, qui cadre, lance les auditeurs, arbitre et écrit la synthèse. **Auditeurs et vérificateurs** : Sonnet, 8 auditeurs au plus. Annoncer le coût à l'utilisateur avant de lancer.

### 6.1 Axes de qualité d'ensemble

Ces axes s'ajoutent aux lentilles du §2 et aux axes généraux de `adversarial-audit` §3. Le pilote les tient lui-même, après lecture des registres des auditeurs.

- **A-ARCHI cohérence** : le même problème est-il résolu de deux façons dans le périmètre (deux caches, deux ouvertures de base, deux formats d'erreur, deux états de chargement) ? Une abstraction est-elle à moitié migrée ?
- **A-ARCHI ADR contre code** : chaque ADR du périmètre est-elle tenue par le code et par un garde-rail nommé ? Une règle affirmée sans test est un constat.
- **A-ARCHI séquencement** : les couches sont-elles construites dans le bon sens (domaine, port, plateforme, service, api, web) ? Du code web compense-t-il un manque du serveur ? De la logique métier vit-elle côté client ou dans la coquille de bureau (règle 2, ADR 0045) ? Une brique aval dépend-elle d'une version non figée ?
- **A-ARCHI pérennité** : couplages cachés, fichiers ou fonctions qui grossissent, dette qui s'accroît, commentaires qui racontent l'histoire au lieu du contrat (règle 17), données servies sans lecteur (règle 18).
- **A-EFFICACITE** : coût sur un chemin chaud (requête par ligne, chargement non borné, rendu qui recalcule tout), seulement s'il est montré par le code ou une mesure.

### 6.2 Complément au bloc de dette assumée

À ajouter au bloc du §4 dans chaque prompt d'auditeur :

```
- Ce qui figure déjà dans .ai/BACKLOG.md n'est pas un constat neuf.
- Briques (décodeur, lecteurs de fichiers, images de carte, API Halo) : leur code vit
  dans leurs dépôts dédiés, hors périmètre. Seule leur utilisation par LevelUp compte.
- Pas de remarque de nommage, de style ou de confort de test.
```

### 6.3 Prompt du pilote

Remplacer `<PLAGE>`, `<BRANCHE>`, `<DATE>` et la liste d'ADR, puis coller tel quel.

````
Tu pilotes une campagne d'audit du code de LevelUp, en lecture seule. Tu ne corriges
rien. Tu ne commites rien et tu ne pousses rien. Le seul fichier que tu écris est le
registre décrit en fin de prompt.

## Objectif
Dire si le code livré sur <PLAGE> est cohérent, efficace, propre, pérenne et solide :
du code professionnel. Dire aussi si l'architecture et l'ordre de construction tiennent
ce que les décisions d'architecture (ADR) promettent.

## Périmètre
Branche <BRANCHE>, diff `git diff <PLAGE>`. Seul le code compte : Go, TypeScript, Rust,
TOML de config/, SQL. Exclus : .ai/, data/, static/, docs/ (sauf les ADR, lues comme
doctrine), fichiers générés (generated.ts, routeTree.gen.ts, *_gen.go,
lib/i18n/generated/). Un dépôt n'est pas un périmètre : tu découpes.

## À lire avant de cadrer
1. CLAUDE.md en entier.
2. Les skills adversarial-audit et levelup-revue (dont le §6). Tu suis la méthode de
   adversarial-audit.
3. Les ADR <LISTE> en entier, puis celles que citent les fichiers audités.
4. Les entrées de .ai/thought_log.md et les plans de la plage, pour comprendre ce qui
   a été voulu et dans quel ordre.
5. .ai/BACKLOG.md : ce qui y figure n'est pas un constat neuf.

## Cadrage
1. Avec `git diff --dirstat` et `--numstat`, découpe le diff en 5 à 7 sous-périmètres
   nommés (exemples : sync, persist et migration ; service, analysis et api ; bureau
   et rejeu 3D ; web, rejeu ; web, autres features et lib ; montées de briques).
2. Associe à chaque sous-périmètre les axes pertinents : lentilles de levelup-revue §2,
   axes généraux de adversarial-audit §3. 8 auditeurs au plus, un sous-périmètre et un
   ou deux axes proches chacun, priorisés sur le risque (écritures en base, auth,
   données affichées, puis le reste). Écris dans le registre les couples non passés et
   pourquoi.
3. Tu tiens toi-même les axes A-ARCHI et A-EFFICACITE de levelup-revue §6.1.

## Prompt de chaque auditeur (Sonnet, sans l'historique)
Collés, pas en lien : son sous-périmètre (liste de fichiers), son ou ses axes,
l'extrait de doctrine correspondant (CLAUDE.md, ADR, lentille), le bloc de dette
assumée de levelup-revue §4 avec son complément §6.2, le texte de recevabilité de
adversarial-audit §5 mot pour mot. Il ne modifie rien. Sortie : une liste structurée.

## Vérification adverse
Chaque P0 et P1 passe devant un vérificateur Sonnet frais chargé de le réfuter
(adversarial-audit §6, texte collé mot pour mot). Une seule ronde.

## Gravité
Barème de adversarial-audit §8. Un P2 n'est retenu que s'il a un effet visible pour le
joueur ou un vrai risque (donnée fausse, dette qui grossit). Ce qui touche une ADR, un
contrat d'API ou un schéma remonte à l'utilisateur sans proposer d'action.

## Interdits
Ni navigateur, ni code d'appareil, ni serveur lancé. Aucune ouverture en écriture d'une
base de data/. Ni make gate-push, ni suite de tests complète : pour reproduire, une
recherche, une lecture ou le test ciblé d'un paquet. Aucune modification hors du
registre. Aucun commit.

## Rendu
Registre .ai/AUDIT_<PERIMETRE>_<DATE>.md au format de adversarial-audit §7 (cadrage,
constats retenus, constats écartés obligatoires, axes sans constat, suite). En tête,
une « Synthèse d'architecture » de 30 lignes au plus : verdict en 3 phrases, ce qui est
solide et doit rester tel quel, les 5 risques majeurs avec renvoi au constat, les
décisions d'architecture à soumettre à l'utilisateur.

Français simple, en résultats pour le joueur ou le mainteneur, sans code interne non
expliqué. Chaque affirmation qui compte est marquée « vérifié » ou « déduit » (avec ce
qui permettrait de vérifier).

Réponse finale en 20 lignes au plus : chemin du registre, constats retenus par gravité,
constats écartés, verdict, les 3 points qui demandent une décision de l'utilisateur.
````
