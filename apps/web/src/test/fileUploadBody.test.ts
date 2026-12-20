/**
 * L'environnement de test transmet le contenu réel d'un fichier envoyé par `fetch`.
 *
 * Vitest convertit les `Blob` de jsdom en `Blob` de Node en lisant un champ interne de jsdom. Quand ce champ change de
 * nom, le corps envoyé devient la chaîne « undefined », ou l'envoi échoue : les tests d'envoi de fichiers ne prouvent
 * alors plus rien. Ces cas le voient.
 */
import { http, HttpResponse } from 'msw'

import { server } from './setup'

const CONTENT = 'contenu du fichier'

describe('corps d’un envoi de fichier', () => {
  it('garde le contenu d’un fichier placé dans un FormData', async () => {
    const form = new FormData()
    form.append('file', new File([CONTENT], 'clip.mp4', { type: 'video/mp4' }))

    const sent = await new Request('http://localhost:3000/envoi', { method: 'POST', body: form }).formData()

    expect(await (sent.get('file') as Blob).text()).toBe(CONTENT)
  })

  it('garde le contenu d’un Blob envoyé seul', async () => {
    let received = ''
    server.use(
      http.put('http://localhost:3000/envoi', async ({ request }) => {
        received = await request.text()
        return new HttpResponse(null, { status: 204 })
      }),
    )

    await fetch(new Request('http://localhost:3000/envoi', { method: 'PUT', body: new Blob([CONTENT]) }))

    expect(received).toBe(CONTENT)
  })
})
