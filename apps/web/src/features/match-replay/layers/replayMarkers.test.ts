/**
 * replayMarkers.test.ts — CE QUE LE MARQUEUR ÉMET, vérifié sans navigateur.
 *
 * Même outil que le reste du rendu (contexte enregistreur, `test/recordingContext.ts`) :
 * on observe la GÉOMÉTRIE ÉMISE — quelles primitives, combien, avec quels réglages — jamais
 * un pixel. Ce fichier garde les décisions d'habillage du 2026-08-16 :
 *   - le NOM sous le point est cerné AVANT d'être rempli (D4 : lisible du blanc au noir) ;
 *   - le BÂTON n'existe plus (D3 : le calque de visée n'émet plus aucun segment) ;
 *   - la FORME dit l'identité (D5 : losange pour un ami, anneau de plus pour « moi ») ;
 *   - le calque des noms s'éteint (D4 : un BTB à 24 joueurs doit pouvoir le taire) ;
 *   - le STYLE DE LA PLANCHE validée le soir même (§1bis du plan) : plus de halo, traînée
 *     dessinée segment par segment à opacité croissante, croix de mort de taille FIXE, cône
 *     de visée à 0,42 rad de demi-ouverture.
 */
import { describe, expect, it } from "vitest";

import { drawTracksLayer, type MarkerStyle } from "./replayMarkers";
import type { ReplayTrackReady } from "../../../lib/replay/replayNormalize";
import type { PlayerMarkKind } from "../../../lib/replay/playerMarks";
import { edgeMarkFor, OFFSCREEN_MARGIN_PX } from "../model/edgeClamp";
import {
  count,
  recordingContext,
  valuesOf,
  type CanvasOp,
} from "../test/recordingContext";
import { flushNames } from "../test/flushNames";

const VIEW = {
  bounds: { minX: 0, minY: 0, maxX: 10, maxY: 10 },
  width: 200,
  height: 100,
  pad: 4,
};

/**
 * UNE vie d'UN SEUL point : la traînée a besoin de deux positions pour tracer un segment,
 * donc ce gabarit garantit qu'aucun `lineTo` de traînée ne vient polluer les comptages de
 * forme et de visée. `h` est le regard, la mesure dont le cône se sert.
 */
function singlePointTrack(
  slot: number,
  over: Partial<ReplayTrackReady> = {},
): ReplayTrackReady {
  return {
    slot,
    team: -1,
    xuid: "A",
    startFrame: 0,
    endFrame: 100,
    points: [{ t: 50, x: 5, y: 5, z: 0, h: 90 }],
    ...over,
  };
}

function style(over: Partial<MarkerStyle> = {}): MarkerStyle {
  return {
    colorOfSlot: () => "rgb(1 2 3)",
    outline: { band: "rgb(9 9 9)", rim: "rgb(250 250 250)" },
    // Frame LOIN du départ de la vie : l'anneau d'apparition ne doit pas s'ajouter aux
    // comptages d'arcs (il vit 0,8 s après le spawn).
    frame: 50,
    timing: { trail: 30, aimHold: 60, death: 20, spawn: 5 },
    // Amplitude verticale connue et joueur AU SOL : aucun anneau d'étage ne s'ajoute aux
    // comptages de formes (une carte plate rendrait, elle, l'étage médian).
    z: { min: 0, max: 10 },
    k: 1,
    showAim: false,
    markOfSlot: () => undefined,
    nameOfSlot: () => "Spartan",
    showTrail: true,
    selfInk: "rgb(4 4 4)",
    deathInk: "rgb(5 5 5)",
    labelStroke: "rgb(8 12 18)",
    offscreenLabelOf: (name, meters) => `${name} · ${Math.round(meters)} m`,
    ...over,
  };
}

/**
 * Un point BIEN HORS des bornes du cadrage (`VIEW` : monde 0..10, toile 200x100, pad 4) — à
 * droite, dans la bande verticale utile, pour rester loin des coins et garder les tests de
 * suppression lisibles (un seul axe borné).
 */
const OFFSCREEN_POINT = { t: 50, x: 1000, y: 5, z: 0, h: 90 };

/** trace rend les primitives émises par le calque pour une vie et un style donnés. */
function trace(
  over: Partial<MarkerStyle> = {},
  track = singlePointTrack(512),
): CanvasOp[] {
  const { ops, ctx } = recordingContext();
  drawTracksLayer(ctx, [track], VIEW, style(over));
  flushNames(ctx, VIEW);
  return ops;
}

/** indexOfOp rend le rang du premier appel d'une primitive (-1 si elle n'est pas émise). */
const indexOfOp = (ops: CanvasOp[], op: string): number =>
  ops.findIndex((o) => o.op === op);

describe("étiquette de nom (D4)", () => {
  it("cerne le nom AVANT de le remplir, avec des jonctions rondes", () => {
    const ops = trace();
    const stroke = indexOfOp(ops, "strokeText");
    const fill = indexOfOp(ops, "fillText");
    expect(stroke).toBeGreaterThanOrEqual(0);
    expect(fill).toBeGreaterThan(stroke);
    expect(ops[stroke].args[0]).toBe("Spartan");
    expect(ops[fill].args[0]).toBe("Spartan");
    // Le contour est posé APRÈS la mise en place du lineJoin rond : sans lui, les jonctions
    // de lettres font des pointes qui grossissent le nom.
    const joins = ops.filter(
      (o) => o.op === "set lineJoin" && o.args[0] === "round",
    );
    expect(joins.length).toBeGreaterThan(0);
    expect(ops.indexOf(joins[joins.length - 1])).toBeLessThan(stroke);
  });

  it("centre le texte sous le point par son encre et le pose SOUS lui (la ligne de base descend, jamais elle ne remonte)", () => {
    const ops = trace();
    // Le texte part de la gauche (l'abscisse centre l'encre mesurée) et se pose par sa ligne de base.
    expect(
      ops.some((o) => o.op === "set textAlign" && o.args[0] === "left"),
    ).toBe(true);
    expect(
      ops.some((o) => o.op === "set textBaseline" && o.args[0] === "alphabetic"),
    ).toBe(true);
    const fill = ops[indexOfOp(ops, "fillText")];
    const arc = ops[indexOfOp(ops, "arc")];
    expect(fill.args[1] as number).toBeLessThan(arc.args[0] as number);
    expect(fill.args[2] as number).toBeGreaterThan(arc.args[1] as number);
  });

  // Le calque des noms n a plus de bascule depuis le 2026-09-02 : il ecrit TOUJOURS. Le seul
  // cas ou rien ne s ecrit est le suivant — une vie dont on ignore le proprietaire.

  it("n écrit rien pour une vie sans propriétaire (aucun nom à donner)", () => {
    const ops = trace({ nameOfSlot: () => null });
    expect(count(ops, "fillText")).toBe(0);
  });
});

describe("visée (D3/D3prime) — le bâton a disparu, le cône s ouvre à 0,42 rad", () => {
  it("aucun segment ne PART du marqueur : le bâton reste supprimé", () => {
    const ops = trace({ showAim: true });
    // La règle D3 porte sur l'AXE — un trait issu du point : aucun `lineTo` ne doit suivre un
    // `moveTo` posé sur le centre du marqueur.
    const centre = ops.find((o) => o.op === "arc")!.args as number[];
    ops.forEach((o, i) => {
      if (o.op !== "lineTo") return;
      const prev = ops[i - 1];
      if (prev?.op !== "moveTo") return;
      const [mx, my] = prev.args as number[];
      expect(Math.hypot(mx - centre[0], my - centre[1])).toBeGreaterThan(1);
    });
    expect(count(ops, "createRadialGradient")).toBe(1);
  });

  it("le calque de visée n émet AUCUN segment — le tick d élévation a été retiré", () => {
    // 2026-08-29 : le trait collé à la pointe du cône se lisait comme un défaut de tracé. Il
    // n'existait que pour lever l'ambiguïté du cosinus (pair) ; la longueur porte désormais le
    // signe elle-même, donc ce garde-fou interdit son retour. Marqueur ORDINAIRE : le disque
    // n'émet aucun `lineTo`, tout segment relevé viendrait du cône.
    expect(count(trace({ showAim: true }), "lineTo")).toBe(0);
  });

  it("ouvre le secteur de 0,42 rad de part et d autre du regard", () => {
    // Marqueur en LOSANGE : il n'émet aucun `arc`, donc le seul du relevé est le secteur.
    const ops = trace({ showAim: true, markOfSlot: () => "friend" });
    const sector = ops.find((o) => o.op === "arc");
    expect(sector).toBeDefined();
    const [, , radius, from, to] = sector!.args as number[];
    expect(to - from).toBeCloseTo(0.84, 6);
    // Rayon de la planche « un peu plus prononcé » : 52 px d'écran (k = 1 dans ce test).
    expect(radius).toBeCloseTo(52, 6);
  });
});

/**
 * L'ÉLÉVATION (schéma 13) : la LONGUEUR du cône, et elle seule, dit où le joueur regarde.
 *
 * `AIM_LENGTH` (52) est la longueur d'une visée à plat — la référence, pas le maximum :
 * l'élévation la multiplie par `1 + 0,55 × sin(p)`, court vers le bas, long vers le haut. Le
 * rayon du secteur est donc le SEUL observable de cette suite, et c'est tout l'enjeu de la
 * refonte du 2026-08-29 : le cosinus d'avant, étant pair, exigeait un repère de sens à côté.
 */
describe("élévation de visée (schéma 13)", () => {
  /** viséeInclinée : une vie d'un point, cap plein est (h = 0), élévation donnée. */
  const inclinee = (p?: number) =>
    singlePointTrack(512, {
      points: [
        { t: 50, x: 5, y: 5, z: 0, h: 360, ...(p === undefined ? {} : { p }) },
      ],
    });

  /** rayonDuCone : le 3e argument du seul `arc` du relevé (marqueur losange = zéro autre arc). */
  const rayonDuCone = (p?: number): number => {
    const ops = trace(
      { showAim: true, markOfSlot: () => "friend" },
      inclinee(p),
    );
    return (ops.find((o) => o.op === "arc")!.args as number[])[2];
  };

  it("garde sa longueur de RÉFÉRENCE à plat, et quand l artefact ne porte pas d élévation", () => {
    expect(rayonDuCone(0)).toBeCloseTo(52, 6);
    // Artefact antérieur au schéma 13 : `p` absent se lit « à plat », jamais « inconnu ».
    expect(rayonDuCone(undefined)).toBeCloseTo(52, 6);
  });

  it("S ALLONGE vers le haut et RACCOURCIT vers le bas — 30° = ±27,5 %", () => {
    expect(rayonDuCone(30)).toBeCloseTo(52 * 1.275, 6);
    expect(rayonDuCone(-30)).toBeCloseTo(52 * 0.725, 6);
  });

  it("est STRICTEMENT CROISSANT : la longueur seule ordonne les visées", () => {
    // C'est l'invariant qui remplace le tick. Le cosinus d'avant était PAIR — il rendait cette
    // suite plate de part et d'autre de zéro, et aucune longueur ne pouvait dire le sens.
    const echelle = [-90, -60, -30, -5, 0, 5, 30, 60, 90].map(rayonDuCone);
    echelle.forEach((r, i) => {
      if (i > 0) expect(r).toBeGreaterThan(echelle[i - 1]);
    });
  });

  it("va de 45 % à 155 % de la référence aux verticales (les deux restent lisibles)", () => {
    expect(rayonDuCone(90)).toBeCloseTo(52 * 1.55, 6);
    // 23 px en pleine plongée : aucun plancher à border, la formule tient toute seule.
    expect(rayonDuCone(-90)).toBeCloseTo(52 * 0.45, 6);
  });

  it("ÉCRÊTE au-delà de la verticale — sinon la lecture s inverserait", () => {
    // `sin` redescend après 90°, et la formule publiée de `p` couvre ±180° sous réserve (cf.
    // `AimPitchDeg` côté Go). Sans bornage, une visée à 120° rendrait un cône PLUS COURT qu'à
    // 90°, c'est-à-dire « regarde plus bas » pour un joueur qui regarde plus haut.
    expect(rayonDuCone(120)).toBeCloseTo(rayonDuCone(90), 6);
    expect(rayonDuCone(-120)).toBeCloseTo(rayonDuCone(-90), 6);
  });

  it("n émet aucun segment, quelle que soit l élévation (le tick a été retiré)", () => {
    // Marqueur ORDINAIRE (pas le losange qui sert au rayon) : le disque n'émet aucun `lineTo`,
    // donc tout segment relevé ici serait un repère collé au cône.
    for (const p of [undefined, 0, 1.9, 30, -30, 90, -90]) {
      expect(count(trace({ showAim: true }, inclinee(p)), "lineTo")).toBe(0);
    }
  });

  it("prend l élévation du MÊME instant que le cap, jamais une plus ancienne", () => {
    // Le cap est frais (t = 50), l'élévation ne vit que sur un point BIEN plus vieux : la
    // publier reviendrait à poser une plongée périmée sur une visée à plat actuelle.
    const perimee = singlePointTrack(512, {
      points: [
        { t: 10, x: 5, y: 5, z: 0, h: 360, p: -70 },
        { t: 50, x: 5, y: 5, z: 0, h: 360 },
      ],
    });
    const ops = trace({ showAim: true }, perimee);
    const secteur = ops.find(
      (o) => o.op === "arc" && (o.args as number[]).length === 5,
    )!;
    // 52 px = la longueur de référence : l'élévation périmée n'a PAS raccourci le cône.
    expect((secteur.args as number[])[2]).toBeCloseTo(52, 6);
  });
});

/**
 * Les arcs d'un pion au sol : le cerne en pose TROIS (le filet est un anneau, donc deux cercles
 * remplis en pair-impair ; la bande en est un), le noyau un.
 */
const ARCS_DU_PION = 4;

describe("formes d identité (D5)", () => {
  const markOf = (kind: PlayerMarkKind | undefined) => () => kind;

  it("un marqueur ordinaire n est fait que d arcs", () => {
    const ops = trace({ markOfSlot: markOf(undefined) });
    expect(count(ops, "lineTo")).toBe(0);
    // Cerne (filet, bande) + noyau, aucun anneau d'étage (le joueur est au sol) et PLUS DE
    // HALO — la lueur diffuse a été supprimée par la planche du 2026-08-16.
    expect(count(ops, "arc")).toBe(ARCS_DU_PION);
  });

  it("un AMI est un losange : quatre segments par chemin, cerne et noyau", () => {
    const ops = trace({ markOfSlot: markOf("friend") });
    // Trois losanges de cerne (3 segments chacun après le moveTo, le chemin se ferme par closePath)
    // et le noyau (4 segments : il revient à son point de départ).
    expect(count(ops, "lineTo")).toBe(13);
    expect(count(ops, "closePath")).toBe(4);
    // Aucun disque ne subsiste : le halo qui en dessinait un a disparu avec la planche.
    expect(count(ops, "arc")).toBe(0);
  });

  // V1 (2026-08-18) : l'anneau externe unique est devenu un DOUBLE CONTOUR posé sur un HALO —
  // trois arcs de plus, parce que la couleur ne doit jamais porter seule l'identité.
  it("MOI porte TROIS arcs de plus que le marqueur ordinaire — double contour et halo", () => {
    const plain = count(trace({ markOfSlot: markOf(undefined) }), "arc");
    const mine = count(trace({ markOfSlot: markOf("me") }), "arc");
    expect(mine).toBe(plain + 3);
  });
});

/** alphaBefore rend l'opacité en vigueur au moment d'une primitive donnée (rang `at`). */
function alphaBefore(ops: CanvasOp[], at: number): number {
  for (let i = at - 1; i >= 0; i--) {
    if (ops[i].op === "set globalAlpha") return ops[i].args[0] as number;
  }
  return 1;
}

describe("style de la planche (§1bis)", () => {
  it("dessine la traînée SEGMENT PAR SEGMENT, opacité croissante vers le présent", () => {
    const walking = singlePointTrack(512, {
      points: [
        { t: 40, x: 1, y: 1, z: 0, h: 90 },
        { t: 45, x: 3, y: 3, z: 0, h: 90 },
        { t: 50, x: 5, y: 5, z: 0, h: 90 },
      ],
    });
    const ops = trace({}, walking);
    // Trois positions = deux segments = deux `stroke` (le marqueur, lui, se REMPLIT).
    const strokes = ops
      .map((o, i) => ({ o, i }))
      .filter((e) => e.o.op === "stroke");
    expect(strokes).toHaveLength(2);
    const alphas = strokes.map((e) => alphaBefore(ops, e.i));
    expect(alphas[0]).toBeCloseTo(0.355, 6);
    expect(alphas[1]).toBeCloseTo(0.63, 6);
    // Un seul `stroke` global à opacité constante était l'ancien rendu : il ne disait pas le
    // SENS du déplacement.
    expect(alphas[1]).toBeGreaterThan(alphas[0]);
    expect(valuesOf(ops, "lineWidth")).toContain(1.6);
  });

  it("la croix de mort garde sa TAILLE en s estompant (elle ne grandit plus)", () => {
    const dead = singlePointTrack(512, { endFrame: 50 });
    const early = trace({ frame: 55 }, dead);
    const late = trace({ frame: 65 }, dead);
    expect(count(early, "moveTo")).toBe(2);
    expect(count(early, "lineTo")).toBe(2);
    const corners = (ops: CanvasOp[]) =>
      ops
        .filter((o) => o.op === "moveTo" || o.op === "lineTo")
        .map((o) => o.args);
    expect(corners(late)).toEqual(corners(early));
    // Seule l'opacité bouge : plus la mort est ancienne, plus la croix est pâle.
    const alphaOf = (ops: CanvasOp[]) =>
      alphaBefore(
        ops,
        ops.findIndex((o) => o.op === "stroke"),
      );
    expect(alphaOf(late)).toBeLessThan(alphaOf(early));
  });

  /**
   * A1 (2026-08-18) — LA CROIX EST PLUS PETITE, PLUS ÉPAISSE, ET TOUJOURS ROUGE.
   *
   * Les trois tiennent ensemble : réduire la croix sans l'épaissir la ferait disparaître, et
   * lui laisser la couleur d'équipe la ferait lire comme un marqueur de joueur. Ce test épingle
   * les trois d'un coup, sur la même croix.
   */
  it("la croix de mort est plus petite, plus épaisse, et à l ENCRE DE MORT", () => {
    const dead = singlePointTrack(512, { endFrame: 50 });
    const ops = trace({ frame: 55 }, dead);
    expect(valuesOf(ops, "lineWidth")).toContain(2.6);
    expect(valuesOf(ops, "lineWidth")).not.toContain(1.6);
    // Demi-taille : l'écart entre les deux extrémités d'une diagonale vaut 2 x 3,6 px.
    const xs = ops
      .filter((o) => o.op === "moveTo" || o.op === "lineTo")
      .map((o) => Number(o.args[0]));
    expect(Math.abs(xs[1] - xs[0])).toBeCloseTo(7.2, 6);
    // ROUGE, jamais la couleur d'équipe du défunt.
    const strokeStyles = ops
      .filter((o) => o.op === "set strokeStyle")
      .map((o) => o.args[0]);
    expect(strokeStyles).toContain("rgb(5 5 5)");
    expect(strokeStyles).not.toContain("rgb(1 2 3)");
  });

  it("une vie SANS couleur de slot ne dessine aucune croix non plus", () => {
    const dead = singlePointTrack(512, { endFrame: 50 });
    const ops = trace({ frame: 55, colorOfSlot: () => null }, dead);
    // Le calque pose ses jointures avant de boucler : aucune PRIMITIVE de tracé ne suit.
    expect(count(ops, "stroke")).toBe(0);
    expect(count(ops, "moveTo")).toBe(0);
  });

  /**
   * A1 (2026-08-18) — L'ANNEAU D'ÉTAGE PREND LA COULEUR DU PION.
   *
   * Il était à l'encre du thème pour ne pas faire dire deux choses à la couleur ; à l'écran,
   * cette neutralité le détachait de son point. C'est le NOMBRE d'anneaux qui dit la hauteur,
   * et lui seul : la couleur ne dit toujours que le camp.
   */
  it("marque l étage par un anneau à la COULEUR DU PION", () => {
    // Joueur en HAUT d'une carte d'amplitude connue : l'étage le plus élevé porte ses anneaux.
    const ops = trace(
      { z: { min: 0, max: 10 } },
      singlePointTrack(512, {
        points: [{ t: 50, x: 5, y: 5, z: 10, h: 90 }],
      }),
    );
    const strokeStyles = ops
      .filter((o) => o.op === "set strokeStyle")
      .map((o) => o.args[0]);
    expect(strokeStyles).toContain("rgb(1 2 3)");
    expect(valuesOf(ops, "lineWidth")).toContain(1);
  });

  it("ne pose AUCUN anneau sur un terrain plat (aligné sur les objectifs, 2026-09-18)", () => {
    // Bornes Z égales (artefact sans Z, ou plateau sans relief) : `floorOf` seul rendrait
    // l'étage 1 à tout le monde. Le pion porte un z, mais rien n'est plus haut que rien :
    // cerne + noyau, et pas un arc de plus.
    const ops = trace(
      { z: { min: 0, max: 0 } },
      singlePointTrack(512, {
        points: [{ t: 50, x: 5, y: 5, z: 7, h: 90 }],
      }),
    );
    expect(count(ops, "arc")).toBe(ARCS_DU_PION);
  });
});

describe("couleur par SLOT (D1)", () => {
  it("une vie dont le slot n a pas de couleur n est pas dessinée du tout", () => {
    const ops = trace({ colorOfSlot: () => null });
    expect(count(ops, "arc")).toBe(0);
    expect(count(ops, "fillText")).toBe(0);
  });

  it("demande la couleur du SLOT de la vie, jamais de son rang dans le document", () => {
    const asked: number[] = [];
    trace(
      {
        colorOfSlot: (slot) => {
          asked.push(slot);
          return "rgb(1 2 3)";
        },
      },
      singlePointTrack(517),
    );
    expect(asked).toEqual([517]);
  });

  it("résout l identité à une image BORNÉE à la fenêtre de la vie, jamais à l image courante", () => {
    // Une vie [0,50] dessinée à l'image 55 (croix de mort, 5 frames après la fin). Un slot de
    // biped est réattribué entre manches : à l'image courante il peut être LIBRE ou repris par
    // un AUTRE joueur — y résoudre effacerait la croix (null) ou lui prêterait une autre teinte.
    // Le double ci-dessous ne rend une couleur que DANS la fenêtre de la vie ; la croix ne se
    // dessine donc que si la porte a été interrogée à une image bornée à [start, end].
    const dead = singlePointTrack(512, { startFrame: 0, endFrame: 50 });
    const askedFrames: number[] = [];
    const ops = trace(
      {
        frame: 55,
        colorOfSlot: (_slot, frame) => {
          askedFrames.push(frame);
          return frame <= 50 ? "rgb(1 2 3)" : null;
        },
      },
      dead,
    );
    // La croix EST dessinée, à l'encre de mort — la porte a donc reçu une image dans la vie.
    expect(count(ops, "moveTo")).toBeGreaterThan(0);
    expect(
      ops.filter((o) => o.op === "set strokeStyle").map((o) => o.args[0]),
    ).toContain("rgb(5 5 5)");
    // CONTRE-ÉPREUVE : jamais l'image courante 55 (hors de la vie), toujours dans [0, 50].
    expect(askedFrames).not.toContain(55);
    expect(askedFrames.every((f) => f >= 0 && f <= 50)).toBe(true);
  });
});

/**
 * V1 (retour utilisateur du 2026-08-18) — LA TRAÎNÉE EST UNE OPTION, et LE JOUEUR DE LA PAGE
 * se distingue par sa FORME avant sa couleur.
 *
 * Ce qui est vérifié ici est exactement ce qui a été promis : éteindre la traînée n'enlève
 * QUE la traînée ; le marqueur « moi » porte DEUX anneaux et un halo, tous trois à l'encre
 * dédiée, et son NOYAU garde la couleur d'ÉQUIPE — sans quoi la couleur porterait seule.
 */
describe("traînée en option et joueur de la page (V1, 2026-08-18)", () => {
  /** Une vie de trois points : de quoi tracer deux segments de traînée. */
  const moving = (): ReplayTrackReady => ({
    slot: 512,
    team: -1,
    xuid: "A",
    startFrame: 0,
    endFrame: 100,
    points: [
      { t: 48, x: 4, y: 5, z: 0 },
      { t: 49, x: 4.5, y: 5, z: 0 },
      { t: 50, x: 5, y: 5, z: 0, h: 90 },
    ],
  });

  it("traînée allumée : la polyligne est tracée segment par segment", () => {
    const ops = trace({ showTrail: true }, moving());
    expect(count(ops, "lineTo")).toBeGreaterThan(0);
  });

  it("traînée éteinte : plus AUCUN segment, et le marqueur reste dessiné", () => {
    const off = trace({ showTrail: false }, moving());
    expect(count(off, "lineTo")).toBe(0);
    // Le point, lui, est toujours là (liseré + noyau) : on n'a éteint que la trace.
    expect(count(off, "arc")).toBeGreaterThan(0);
    expect(count(off, "fillText")).toBe(1);
  });

  it("joueur de la page : DEUX anneaux et un halo, à l encre dédiée", () => {
    const mine = trace({
      markOfSlot: (): PlayerMarkKind => "me",
      selfInk: "rgb(7 7 7)",
    });
    // Le double contour : deux `stroke` à l'encre dédiée, de rayons DIFFÉRENTS.
    const strokeStyles = mine
      .filter((o) => o.op === "set strokeStyle")
      .map((o) => o.args[0]);
    expect(
      strokeStyles.filter((s) => s === "rgb(7 7 7)").length,
    ).toBeGreaterThanOrEqual(1);
    const rayons = mine
      .filter((o) => o.op === "arc")
      .map((o) => o.args[2] as number);
    expect(new Set(rayons).size).toBeGreaterThanOrEqual(3);
    // Le halo : un dégradé radial, que seul le joueur de la page émet.
    expect(count(mine, "createRadialGradient")).toBe(1);
  });

  it("LA COULEUR N EST JAMAIS SEULE : le noyau du joueur de la page garde sa couleur d équipe", () => {
    const mine = trace({
      markOfSlot: (): PlayerMarkKind => "me",
      selfInk: "rgb(7 7 7)",
    });
    expect(
      mine.filter((o) => o.op === "set fillStyle").map((o) => o.args[0]),
    ).toContain("rgb(1 2 3)");
  });

  it("un joueur ORDINAIRE n a ni double anneau ni halo", () => {
    const autre = trace({ markOfSlot: () => undefined, selfInk: "rgb(7 7 7)" });
    expect(count(autre, "createRadialGradient")).toBe(0);
    expect(
      autre.filter((o) => o.op === "set strokeStyle").map((o) => o.args[0]),
    ).not.toContain("rgb(7 7 7)");
  });
});

describe('pion embarqué (lot véhicules, C7, 2026-09-02)', () => {
  it('embarqué à cette image : RIEN n est dessiné pour ce slot (ni marqueur, ni nom, ni traînée)', () => {
    const ops = trace({ embarkedAtSlot: () => true }, singlePointTrack(512))
    // Seuls les réglages FIXES du calque (posés une fois, hors boucle par vie) survivent :
    // aucune primitive de tracé (arc, texte, ligne) ne doit sortir pour ce slot supprimé.
    expect(ops.map((o) => o.op)).toEqual(['set lineCap', 'set lineJoin', 'set globalAlpha'])
    expect(count(ops, 'arc')).toBe(0)
    expect(count(ops, 'fillText')).toBe(0)
    expect(count(ops, 'lineTo')).toBe(0)
  })

  it('pas embarqué : le comportement est INCHANGÉ (le prédicat est demandé, mais dit non)', () => {
    let asked: [number, number] | null = null
    const withPredicate = trace({
      embarkedAtSlot: (slot, frame) => {
        asked = [slot, frame]
        return false
      },
    })
    const withoutPredicate = trace()
    expect(withPredicate.map((o) => o.op)).toEqual(withoutPredicate.map((o) => o.op))
    expect(asked).toEqual([512, 50])
  })

  it('absent (aucun véhicule au document) : comportement inchangé, comme avant ce lot', () => {
    const ops = trace({ embarkedAtSlot: undefined })
    expect(ops.length).toBeGreaterThan(0)
  })

  it('une croix de mort ne remplace PAS le pion supprimé : le slot embarqué reste muet', () => {
    // Vie déjà terminée à l'image courante (frame 50 > endFrame 40) : sans le prédicat, ce
    // serait la branche croix de mort qui dessinerait. Avec lui, rien ne doit sortir.
    const dead = singlePointTrack(512, { endFrame: 40 })
    const ops = trace({ embarkedAtSlot: () => true }, dead)
    expect(count(ops, 'moveTo')).toBe(0) // la croix de mort trace deux `moveTo`/`lineTo`
    expect(count(ops, 'stroke')).toBe(0)
  })

  it('une vie qui finit À BORD ne laisse pas de croix à la position de montée du bipède', () => {
    // La vie finit à la mort écrite (frame 50), bien après le dernier point (frame 20) : le
    // bipède est monté à bord et c'est le véhicule qui dit où il est mort. À la frame 55, hors
    // du véhicule, la croix ne se pose donc pas ; un slot non embarqué à sa fin l'a toujours.
    const dead = singlePointTrack(512, { endFrame: 50, points: [{ t: 20, x: 5, y: 5, z: 0, h: 90 }] })
    const aBord = trace({ frame: 55, embarkedAtSlot: (_slot, frame) => frame <= 50 }, dead)
    expect(count(aBord, 'moveTo')).toBe(0)
    expect(count(aBord, 'stroke')).toBe(0)
    const aPied = trace({ frame: 55, embarkedAtSlot: () => false }, dead)
    expect(count(aPied, 'moveTo')).toBe(2)
  })
})

/**
 * BORNAGE HORS CADRE (plan escouade hors cadre, chantier B, phase B2, 2026-09-10).
 *
 * Le gabarit de la flèche (`offscreenChevron.ts`) est lui-même testé à part (4 sommets,
 * échelle écran, pivot, couleur) : ici, on vérifie seulement le CÂBLAGE — qu'un joueur hors
 * cadre EST bien redirigé vers la flèche, et qu'il ne dessine PLUS RIEN d'autre.
 */
describe('bornage hors cadre — joueur VIVANT (B2.1)', () => {
  it('hors fenêtre : dessine la flèche (rotate + gabarit), et RIEN d’autre (ni traînée, ni cône, ni anneau d’apparition, ni marqueur d’étage)', () => {
    // Vie EN COURS D'APPARITION (startFrame = frame courant) et EN HAUTEUR (z = z.max) : si le
    // moindre bout du marqueur normal survivait à la branche hors cadre, l'anneau d'apparition
    // et l'anneau d'étage se verraient dans le relevé.
    const offscreenAtFloor10 = { ...OFFSCREEN_POINT, z: 10 }
    const track = singlePointTrack(512, {
      startFrame: 50,
      points: [
        { t: 45, x: 4, y: 5, z: 10, h: 90 },
        offscreenAtFloor10,
      ],
    })
    const ops = trace({ showAim: true, showTrail: true, z: { min: 0, max: 10 } }, track)
    // La flèche EST dessinée : signature exclusive du gabarit (aucun autre tracé de ce calque
    // n'appelle `rotate`), à ses 4 sommets exacts (cf. offscreenChevron.test.ts).
    expect(count(ops, 'rotate')).toBe(1)
    expect(
      ops.filter((o) => o.op === 'moveTo' || o.op === 'lineTo').map((o) => o.args),
    ).toEqual([
      [1, 0],
      [-0.75, -0.7],
      [-0.35, 0],
      [-0.75, 0.7],
    ])
    // RIEN D'AUTRE : aucun `arc` (marqueur, anneaux d'étage, anneau d'apparition, cône de
    // visée — tous en émettent), et le nom reste écrit (D2 : la flèche porte le nom). La
    // distance attendue vient de la MÊME géométrie que `edgeClamp.test.ts` (pas d'arithmétique
    // recopiée à la main ici) : le câblage se vérifie, pas la formule.
    expect(count(ops, 'arc')).toBe(0)
    expect(count(ops, 'createRadialGradient')).toBe(0)
    const mark = edgeMarkFor(offscreenAtFloor10, VIEW, OFFSCREEN_MARGIN_PX, 1)
    expect(mark).not.toBeNull()
    expect(ops.find((o) => o.op === 'fillText')?.args[0]).toBe(
      `Spartan · ${Math.round(mark!.distanceM)} m`,
    )
  })

  it('dedans : comportement INCHANGÉ (aucune flèche, aucune régression du marqueur normal)', () => {
    const ops = trace()
    expect(count(ops, 'rotate')).toBe(0)
    expect(count(ops, 'arc')).toBeGreaterThan(0)
  })

  it('sans nom résolu : la flèche se dessine SEULE, sans étiquette (comme le marqueur normal)', () => {
    const track = singlePointTrack(512, { points: [OFFSCREEN_POINT] })
    const ops = trace({ nameOfSlot: () => null }, track)
    expect(count(ops, 'rotate')).toBe(1)
    expect(count(ops, 'fillText')).toBe(0)
  })
})

describe('bornage hors cadre — CROIX DE MORT (B2.3, décision D6)', () => {
  it('hors fenêtre : la croix est plaquée à la marge, au MÊME fondu, SANS nom ni distance', () => {
    const dead = singlePointTrack(512, {
      endFrame: 50,
      points: [OFFSCREEN_POINT],
    })
    const early = trace({ frame: 55 }, dead)
    const late = trace({ frame: 65 }, dead)
    // La flèche remplace la croix en X, mais garde le MÊME calcul de fondu (DEATH_ALPHA * fade,
    // strictement décroissant avec l'âge) — vérifié en comparant les deux instants, comme le
    // fait déjà le test de la croix normale.
    expect(count(early, 'rotate')).toBe(1)
    expect(count(late, 'rotate')).toBe(1)
    const alphaOf = (ops: CanvasOp[]) => {
      const i = ops.findIndex((o) => o.op === 'rotate')
      for (let j = i - 1; j >= 0; j--) {
        if (ops[j].op === 'set globalAlpha') return ops[j].args[0] as number
      }
      return 1
    }
    expect(alphaOf(late)).toBeLessThan(alphaOf(early))
    // TOUJOURS À L'ENCRE DE MORT, jamais la couleur d'équipe (même règle que la croix normale).
    expect(
      early.filter((o) => o.op === 'set fillStyle').map((o) => o.args[0]),
    ).toContain('rgb(5 5 5)')
    // SANS NOM NI DISTANCE (D6) : aucun texte, contrairement au joueur vivant hors cadre.
    expect(count(early, 'fillText')).toBe(0)
    expect(count(early, 'strokeText')).toBe(0)
  })

  it('dedans : comportement INCHANGÉ (la croix en X normale, aucune flèche)', () => {
    const dead = singlePointTrack(512, { endFrame: 50 })
    const ops = trace({ frame: 55 }, dead)
    expect(count(ops, 'rotate')).toBe(0)
    expect(count(ops, 'moveTo')).toBe(2)
  })
})
