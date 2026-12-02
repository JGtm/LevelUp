import { describe, it, expect } from 'vitest'
import { bytesToGiB, gibToBytes, isActive, isQuestionPending, parseCapGiB } from './replay3dLogic'

describe('replay3dLogic', () => {
  it('la question est due tant que l’état est « non_demande », et seulement alors', () => {
    expect(isQuestionPending({ etat: 'non_demande' })).toBe(true)
    expect(isQuestionPending({ etat: 'refuse' })).toBe(false)
    expect(isQuestionPending({ etat: 'actif' })).toBe(false)
    expect(isQuestionPending(undefined)).toBe(false)
  })

  it('le rejeu 3D n’est activé que par l’état « actif »', () => {
    expect(isActive({ etat: 'actif' })).toBe(true)
    expect(isActive({ etat: 'refuse' })).toBe(false)
    expect(isActive({ etat: 'non_demande' })).toBe(false)
    expect(isActive(undefined)).toBe(false)
  })

  it('compte le plafond en multiples de 2^30', () => {
    expect(gibToBytes(20)).toBe(20 * 2 ** 30)
    expect(bytesToGiB(20 * 2 ** 30)).toBe(20)
    expect(bytesToGiB(gibToBytes(7.5))).toBe(7.5)
  })

  it('lit la saisie du plafond : virgule ou point, minimum 1 Go', () => {
    expect(parseCapGiB('12')).toBe(12)
    expect(parseCapGiB(' 7,5 ')).toBe(7.5)
    expect(parseCapGiB('7.5')).toBe(7.5)
    expect(parseCapGiB('0,5')).toBeNull()
    expect(parseCapGiB('')).toBeNull()
    expect(parseCapGiB('beaucoup')).toBeNull()
  })
})
