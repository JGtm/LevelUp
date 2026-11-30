'use strict';
const fs = require('fs'), path = require('path');
const { M, cand, groupes } = require('./analyse');
const ANN = path.resolve(__dirname, '../..');
const c1 = require(path.join(ANN, 'detecteur_large/candidats.json')), c2 = require(path.join(ANN, 'detecteur_large/candidats_v2.json'));
const desc = {}; for (const m of c1.matchs) for (const c of m.candidats) desc[c.id] = c.description; for (const m of c2.matchs) for (const c of m.candidats) desc[c.id] = c.description + ' | ' + (c.situation || '');
const mmss = (s) => `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, '0')}`;
const show = (c) => `${c.id} v${c.version} ${mmss(c.a)}-${mmss(c.b)} ${c.vote} dFin ${Math.round(c.f.dFin)} serre0 ${c.f.serre0.toFixed(2)} montee ${c.f.montee.toFixed(2)} saut ${c.f.paceSaut60.toFixed(2)} dens30Saut ${c.f.dens30Saut.toFixed(2)} :: ${desc[c.id]}`;
console.log('--- M24 fin chronometree'); for (const c of cand.filter((c) => c.match === 'M24' && c.f.derniereMinuteHorloge)) console.log(show(c));
console.log('--- M11 fin serree'); for (const c of cand.filter((c) => c.match === 'M11' && c.f.dernieres120)) console.log(show(c));
console.log('--- plus fortes montees, bon'); for (const c of cand.filter((c) => c.vote === 'bon').sort((a, b) => b.f.montee - a.f.montee).slice(0, 5)) console.log(show(c));
console.log('--- plus fortes montees, tout vote'); for (const c of cand.sort((a, b) => b.f.montee - a.f.montee).slice(0, 8)) console.log(show(c));
console.log('--- serre0<=0.04 bon, 2e moitie'); for (const c of cand.filter((c) => c.vote === 'bon' && c.f.serre0 <= 0.04 && c.f.tauxMatch > 0.6).slice(0, 5)) console.log(show(c));
console.log('--- serieAdv60rel>=0.1'); for (const c of cand.filter((c) => c.f.serieAdv60rel >= 0.1)) console.log(show(c));
console.log('--- dernieres60 & serre0<=0.10'); for (const c of cand.filter((c) => c.f.dernieres60 && c.f.serre0 <= 0.10)) console.log(show(c));
// groupes concernes par la fin chronometree
console.log('groupes derniere minute horloge / prolongation :', groupes.filter((g) => g.f.derniereMinuteHorloge || g.f.enProlongation).length, 'dans', new Set(groupes.filter((g) => g.f.derniereMinuteHorloge || g.f.enProlongation).map((g) => g.match)).size, 'matchs');
// p-values binomiales unilaterales vs taux de base 57/139
const base = 57 / 139; const lg = (n) => { let s = 0; for (let i = 2; i <= n; i++) s += Math.log(i); return s; };
const binom = (n, k, p) => Math.exp(lg(n) - lg(k) - lg(n - k) + k * Math.log(p) + (n - k) * Math.log(1 - p));
const pv = (n, k) => { let s = 0; for (let i = k; i <= n; i++) s += binom(n, i, base); return Math.round(s * 1000) / 1000; };
for (const [nom, n, k] of [['serre0<=0.04', 34, 19], ['montee>=0.2', 41, 21], ['dens30Saut>=0.5', 28, 17], ['dernieres60&serre<=10%', 10, 6], ['serieAdv60rel>=0.1', 10, 6], ['matchIntense', 68, 34], ['M24 3/3', 3, 3], ['tiers median', 49, 28]]) console.log('p unilateral', nom, n, k, pv(n, k));
