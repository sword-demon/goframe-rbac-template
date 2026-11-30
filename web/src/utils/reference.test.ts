import { describe, expect, it } from 'vitest'
import { regionNode, withDisabledChoices } from './reference'

describe('reference choices', () => {
  it('keeps enabled choices and appends disabled ones with a marker', () => {
    const merged = withDisabledChoices(
      [{ id: 1, label: 'P5（p5）' }],
      [
        { id: 1, label: 'P5（p5）' },
        { id: 9, label: '旧职级（old）' },
      ]
    )
    expect(merged).toHaveLength(2)
    expect(merged[1]).toEqual({ id: 9, label: '旧职级（old）（已停用）' })
  })

  it('returns only enabled choices when nothing is held', () => {
    const merged = withDisabledChoices([{ id: 1, label: 'P5（p5）' }], [])
    expect(merged).toEqual([{ id: 1, label: 'P5（p5）' }])
  })
})

describe('region nodes', () => {
  const base = { code: '110000', parentCode: '000000', name: '北京市', sort: 1 }

  it('marks province and city nodes as expandable', () => {
    expect(regionNode({ ...base, level: 1 }).isLeaf).toBe(false)
    expect(regionNode({ ...base, code: '110100', level: 2 }).isLeaf).toBe(false)
  })

  it('marks district nodes as leaves', () => {
    expect(regionNode({ ...base, code: '110101', level: 3 }).isLeaf).toBe(true)
  })
})
