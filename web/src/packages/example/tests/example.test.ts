import { describe, expect, it } from 'vitest'
import { greet } from '../index'

describe('example package', () => {
  it('greets through the public entry point', () => {
    expect(greet('  Ada   Lovelace ')).toBe('Hello, Ada Lovelace!')
  })

  it('falls back when the name is blank', () => {
    expect(greet('   ')).toBe('Hello, stranger!')
  })
})
