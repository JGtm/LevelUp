// @vitest-environment node
/** Sans jsdom, rien à corriger : la préparation des tests laisse les classes de Node et `Object.prototype` intacts. */
describe('corps de fichiers dans l’environnement node', () => {
  it('n’ajoute rien à Object.prototype', () => {
    expect(Object.getOwnPropertyNames(Object.prototype)).not.toContain('formData')
  })

  it('laisse Node transmettre le fichier et son nom', async () => {
    const form = new FormData()
    form.append('file', new File(['abc'], 'clip.mp4'))
    const file = (await new Request('http://localhost/envoi', { method: 'POST', body: form }).formData()).get('file') as File
    expect([file.name, await file.text()]).toEqual(['clip.mp4', 'abc'])
  })
})
