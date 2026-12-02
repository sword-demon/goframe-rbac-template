import { describe, expect, it } from 'vitest'
import { componentForMenu, generatedComponentForPath } from './catalog'

describe('componentForMenu', () => {
  it('keeps resolving the legacy static catalog', () => {
    expect(componentForMenu('system/user/index')).toBeTypeOf('function')
  })

  it('resolves a view discovered by the generated-module glob', () => {
    expect(componentForMenu('system/codegen-fixture/index')).toBeTypeOf(
      'function'
    )
  })

  it('returns undefined for an unknown component key', () => {
    expect(componentForMenu('system/missing/index')).toBeUndefined()
  })
})

describe('generatedComponentForPath', () => {
  it('maps a generated menu path to its view', () => {
    expect(generatedComponentForPath('/system/codegen-fixture')).toBe(
      'system/codegen-fixture/index'
    )
  })

  it('ignores paths outside the generated module convention', () => {
    expect(generatedComponentForPath('/login')).toBeUndefined()
    expect(generatedComponentForPath('/system/missing')).toBeUndefined()
  })
})
