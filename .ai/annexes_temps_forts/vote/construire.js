#!/usr/bin/env node
// Construit index.html (page de vote, item 0.2, ronde 2) a partir de :
//   - ../detecteur_large/candidats_v2.json  (moments classes par le detecteur v2 ; aucun identifiant)
//   - ../detecteur_large/ids.local.json     (index -> id court et id de match ; LOCAL, jamais embarque dans la page)
//   - registre.local.tsv                    (date, carte, pair_name, issue du joueur actif ; lecture seule de la base)
//   - modele.html                           (page, marqueur /*DONNEES*/)
// Ecrit index.html (VERSIONNABLE : ni id de match, ni pseudo, ni xuid, aucun lien) et ids.local.json
// (cle neutre Mnn -> id de match, LOCAL, ignore par git).
// Node seul. Jetable.
'use strict';
const fs = require('fs');
const path = require('path');

const MODES = {
  'Strongholds': 'Bases', 'CTF': 'Capture du drapeau', 'Team Slayer': 'Assassin par équipes',
  'Slayer': 'Assassin', 'Legacy Slayer BR': 'Assassin classique (fusil de combat)',
};
const ISSUES = { 1: 'Égalité', 2: 'Victoire', 3: 'Défaite', 4: 'Abandon' };

const cand = JSON.parse(fs.readFileSync(path.join(__dirname, '../detecteur_large/candidats_v2.json'), 'utf8'));
const ids = JSON.parse(fs.readFileSync(path.join(__dirname, '../detecteur_large/ids.local.json'), 'utf8'));
const tsv = fs.readFileSync(path.join(__dirname, 'registre.local.tsv'), 'utf8').split(/\r?\n/).filter((l) => l.includes('\t'));
const entete = tsv.shift().split('\t');
const registre = {};
for (const l of tsv) {
  const v = l.split('\t'); const o = {};
  entete.forEach((c, i) => { o[c] = v[i]; });
  registre[o.id8] = o;
}

const mmss = (s) => `${Math.floor(s / 60)}:${String(Math.floor(s % 60)).padStart(2, '0')}`;
function dateParis(brut) { // "2026-06-03 21:25:30.167+02" -> "03/06/2026 21:25"
  const m = /^(\d{4})-(\d\d)-(\d\d) (\d\d):(\d\d)/.exec(brut || '');
  return m ? `${m[3]}/${m[2]}/${m[1]} ${m[4]}:${m[5]}` : 'date inconnue';
}
function carte(o) { return (o.map_name && o.map_name !== 'NULL') ? o.map_name : 'carte inconnue'; }
function mode(o, repli) {
  const pair = (o.pair_name || '').split(' on ')[0];
  const parts = pair.split(':');
  const nom = parts.find((p) => MODES[p]);
  let lib = nom ? MODES[nom] : repli;
  if (parts.includes('Super Fiesta')) lib += ', Super Fiesta';
  return lib;
}

const cles = {};
const matchs = cand.matchs.map((m) => {
  const k = 'M' + String(m.index).padStart(2, '0');
  const idm = ids.find((x) => x.index === m.index);
  cles[k] = idm.match_id;
  const o = registre[idm.id_court];
  if (!o) throw new Error('registre manquant pour ' + k);
  return {
    k,
    date: dateParis(o.debut_utc),
    carte: carte(o),
    mode: mode(o, m.mode),
    resultat: ISSUES[Number(o.outcome)] || 'inconnu',
    duree: mmss(m.duree_s),
    dureeMs: Math.round(m.duree_s * 1000),
    proposes: m.candidats.length,
    cands: m.candidats.map((c) => ({
      k: c.id,
      r: c.rang,
      d: c.debut,
      f: c.fin,
      t: c.description,
      x: c.situation,
      a: c.avant,
    })),
  };
}).sort((a, b) => (a.date.slice(6, 10) + a.date.slice(3, 5) + a.date.slice(0, 2) + a.date.slice(11)) <
  (b.date.slice(6, 10) + b.date.slice(3, 5) + b.date.slice(0, 2) + b.date.slice(11)) ? -1 : 1);

const BS = String.fromCharCode(92); // barre oblique inverse
const json = JSON.stringify({ nbChoix: 12, matchs })
  .split('<').join(BS + 'u003c')
  .split(String.fromCharCode(0x2028)).join(BS + 'u2028')
  .split(String.fromCharCode(0x2029)).join(BS + 'u2029');
const modele = fs.readFileSync(path.join(__dirname, 'modele.html'), 'utf8');
fs.writeFileSync(path.join(__dirname, 'index.html'), modele.replace('/*DONNEES*/', () => json));
fs.writeFileSync(path.join(__dirname, 'ids.local.json'), JSON.stringify(cles, null, 1) + '\n');
console.log('matchs', matchs.length, 'moments proposes', matchs.reduce((a, m) => a + m.proposes, 0));
for (const m of matchs) console.log(m.k, m.date, m.carte, '|', m.mode, '|', m.resultat, m.duree, m.proposes);
