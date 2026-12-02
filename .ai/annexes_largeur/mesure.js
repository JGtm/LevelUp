async () => {
  const W = window.__W
  const H = Math.round((W * 9) / 16)
  const P = '/fr/t/halo_infinite/players/<joueur>'
  const M = '38900a5e-aea1-4730-8ddc-3fd10e903ab9'
  const pages = {
    accueil: `${P}/home`,
    recherche: `${P}/explorer`,
    synthese: `${P}/stats/synthesis`,
    stats: `${P}/stats`,
    sessions: `${P}/stats/sessions`,
    match: `${P}/matches/${M}`,
    rejeu: `${P}/matches/${M}/replay`,
    tactique: `${P}/ascension/tactique`,
    reglages: '/settings',
    cible: `${P}/explorer?mode=player&target=<joueur-cible>`,
    passe: `${P}/career/season-pass`,
  }
  const only = window.__ONLY
  const res = {}
  for (const [k, url] of Object.entries(pages)) {
    if (only && !only.includes(k)) continue
    const f = document.createElement('iframe')
    f.style.cssText = `position:absolute;left:0;top:0;width:${W}px;height:${H}px;border:0`
    document.body.appendChild(f)
    const charge = new Promise((ok) => { f.onload = ok })
    f.src = url
    if (window.__BUREAU) {
      for (let i = 0; i < 2000; i++) {
        const w = f.contentWindow
        try {
          if (w && (w.location.pathname + w.location.search) === url && !w.__patch) {
            const of = w.fetch.bind(w)
            w.__patch = true
            w.fetch = async (input, init) => {
              const res = await of(input, init)
              const u = typeof input === 'string' ? input : (input && input.url) || ''
              if (!u.includes('/bootstrap')) return res
              const j = await res.clone().json()
              if (j && j.capabilities) j.capabilities.can_use_compact_chrome = true
              return new w.Response(JSON.stringify(j), { status: res.status, headers: res.headers })
            }
            break
          }
        } catch (e) { /* document en transition */ }
        await new Promise((ok) => setTimeout(ok, 1))
      }
    }
    await charge
    await new Promise((ok) => setTimeout(ok, k === 'rejeu' || k === 'tactique' ? 16000 : window.__WAIT || 8000))
    if (window.__COMPARER && k === 'sessions') {
      const b = [...f.contentDocument.querySelectorAll('button, [role="switch"], input[type="checkbox"]')].find((e) => /compar/i.test(e.textContent + ' ' + (e.getAttribute('aria-label') || '')))
      if (b) b.click()
      await new Promise((ok) => setTimeout(ok, 8000))
      res.comparaisonOuverte = !!b
    }
    res[k] = await mesurer(f.contentWindow, f.contentDocument)
    f.remove()
  }
  return res

  async function mesurer(win, doc) {
    const main = doc.querySelector('main') || doc.body
    const box = doc.querySelector('.gabarit-boite') || doc.querySelector('.app-shell-width') || main
    const r = (el) => el.getBoundingClientRect()
    const out = { url: win.location.pathname.replace(P, ''), bureau: !!win.__patch && !doc.querySelector('header nav a[href*="explorer"]') , contenu: Math.round(r(box).width), main: Math.round(r(main).width) }
    const grids = []
    for (const el of main.querySelectorAll('*')) {
      const cs = win.getComputedStyle(el)
      if (cs.display !== 'grid' || el.children.length < 2) continue
      const b = r(el)
      if (b.width < 200 || b.height < 20) continue
      const cols = cs.gridTemplateColumns.split(' ').filter((t) => t && t !== '0px').length
      const tid = el.closest('[data-testid]')?.getAttribute('data-testid') || ''
      grids.push(`${tid}|${Math.round(b.width)}|${cols}`)
    }
    out.grilles = grids
    let best = null
    for (const el of main.querySelectorAll('canvas, svg, img')) {
      const b = r(el)
      if (b.width < 200 || b.height < 200) continue
      const s = Math.min(b.width, b.height)
      if (!best || s > best.s) best = { s: Math.round(s), w: Math.round(b.width), h: Math.round(b.height), tag: el.tagName }
    }
    out.canevas = best
    // Cibles précises : carte du rejeu (plus grand canevas par aire), plan de la Tactique
    let cv = null
    for (const el of main.querySelectorAll('canvas')) { const b = r(el); if (!cv || b.width * b.height > cv.w * cv.h) cv = { w: Math.round(b.width), h: Math.round(b.height) } }
    out.carte = cv ? { ...cv, cote: Math.min(cv.w, cv.h) } : null
    const pl = doc.querySelector('[data-testid="tactical-plan-canvas"], [data-testid="tactical-plan-surface"]')
    out.plan = pl ? { w: Math.round(r(pl).width), h: Math.round(r(pl).height), cote: Math.round(Math.min(r(pl).width, r(pl).height)) } : null
    out.tableaux = [...main.querySelectorAll('table')].map((t) => {
      let wrap = t.parentElement
      while (wrap && wrap !== main && win.getComputedStyle(wrap).overflowX === 'visible') wrap = wrap.parentElement
      const wr = r(wrap || t).right
      const ths = [...t.querySelectorAll('thead th')]
      return `${ths.filter((th) => r(th).right <= wr + 1).length}/${ths.length}`
    })
    const nat = (src) => new Promise((ok) => { const i = new Image(); i.onload = () => ok([i.naturalWidth, i.naturalHeight]); i.onerror = () => ok(null); i.src = src })
    const imgs = []
    for (const el of main.querySelectorAll('*')) {
      const bg = win.getComputedStyle(el).backgroundImage
      const m = bg && bg.match(/url\("?([^")]+)"?\)/)
      const b = r(el)
      if (!m || b.width < 300 || win.getComputedStyle(el).filter.includes('blur')) continue
      const n = await nat(m[1])
      if (n) imgs.push(`${m[1].split('/').pop().slice(0, 40)}|${Math.round(b.width)}x${Math.round(b.height)}|${n[0]}x${n[1]}|${Math.round(Math.max(b.width / n[0], b.height / n[1]) * 100)}%`)
    }
    for (const el of main.querySelectorAll('img')) {
      const b = r(el)
      if (b.width < 300 || !el.naturalWidth || win.getComputedStyle(el).filter.includes('blur') || (el.parentElement && win.getComputedStyle(el.parentElement).filter.includes('blur'))) continue
      imgs.push(`${el.src.split('/').pop().slice(0, 40)}|${Math.round(b.width)}x${Math.round(b.height)}|${el.naturalWidth}x${el.naturalHeight}|${Math.round(Math.max(b.width / el.naturalWidth, b.height / el.naturalHeight) * 100)}%`)
    }
    out.images = imgs
    return out
  }
}
