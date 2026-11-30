#!/usr/bin/env node
// Injecte ../propositions_page.json dans le bloc <script id="donnees"> de index.html.
// Le "<" est ecrit < pour que le JSON ne puisse jamais fermer la balise. Node seul.
'use strict';
const fs = require('fs');
const path = require('path');

const donnees = JSON.parse(fs.readFileSync(path.join(__dirname, '..', 'propositions_page.json'), 'utf8'));
const BS = String.fromCharCode(92); // barre oblique inverse
const json = JSON.stringify(donnees)
  .replace(/</g, BS + "u003c")
  .split(String.fromCharCode(0x2028)).join(BS + "u2028")
  .split(String.fromCharCode(0x2029)).join(BS + "u2029");

const fichier = path.join(__dirname, 'index.html');
const page = fs.readFileSync(fichier, 'utf8');
const motif = /(<script type="application\/json" id="donnees">)[\s\S]*?(<\/script>)/;
if (!motif.test(page)) throw new Error('bloc donnees introuvable dans index.html');
fs.writeFileSync(fichier, page.replace(motif, (_, a, b) => a + json + b));
console.log('propositions=%d a_rejuger=%d clutch=%d',
  donnees.propositions.length, donnees.a_rejuger.length, donnees.clutch_a_voter.length);
