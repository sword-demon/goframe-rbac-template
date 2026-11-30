import type { RegionItem } from '../api/types'

export interface ReferenceChoice {
  id: number
  label: string
  code?: string
  name?: string
}

export interface RegionNode extends RegionItem {
  isLeaf: boolean
}

// Options only list enabled records. When the edited user still holds a
// disabled rank or post, keep it selectable and mark it as disabled instead of
// rendering a bare id.
export function withDisabledChoices(
  choices: ReferenceChoice[],
  current: ReferenceChoice[]
): ReferenceChoice[] {
  const merged = [...choices]
  for (const item of current) {
    if (!merged.some((choice) => choice.id === item.id)) {
      merged.push({ ...item, label: `${item.label}（已停用）` })
    }
  }
  return merged
}

// A region node is a leaf at the third level; earlier levels expand lazily.
export function regionNode(item: RegionItem): RegionNode {
  return { ...item, isLeaf: item.level >= 3 }
}
