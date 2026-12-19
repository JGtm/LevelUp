const L=require('./lib_perf.js');
const idx=[...Array(30)].map((_,i)=>i+1);
const docs={};for(const i of idx){docs[i]=L.charger(i);}
const A=L.trouverActif(Object.values(docs));
const c1=require('../../detecteur_large/candidats.json');
let out=[];
for(const i of idx){const d=docs[i];const m=L.modele(d,A);
 const st=(d.shotStats||[]).find(s=>L.num(s.xuid)===A);
 // damage check
 let dmg=0;for(const g of d.damage||[])if(L.num(g.attacker)===A)dmg+=(g.shield||0)+(g.body||0);
 const c=c1.matchs[i-1].candidats[0];
 const clock=t=>{const s=Math.floor((t*m.fi+d.originMs-d.t0FilmMs)/1000);return Math.floor(s/60)+':'+String(s%60).padStart(2,'0')};
 out.push([i,'K',m.kills,'D',m.morts,'A',m.assists,'vies',m.nbVies,'vieMoy',m.vieMoyenne&&m.vieMoyenne.toFixed(0),'dmg',Math.round(dmg),'shotStats',st?Math.round(st.damageDealt):null,'obj',m.modeObjectif,'min',m.minutesJouees.toFixed(1),'clock',clock(c.image_debut),c.debut].join(' '));
}
console.log(out.join('\n'));
