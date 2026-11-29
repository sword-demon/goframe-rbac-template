import type { DeptNode, PermissionNode } from '../api/types'

export interface FlatNode {
  id: number
  parentId: number
  label: string
  code?: string
}

export function flattenDepts(nodes: DeptNode[], depth = 0): FlatNode[] {
  const result: FlatNode[] = []
  for (const node of nodes) {
    result.push({
      id: node.id,
      parentId: node.parentId,
      code: node.code,
      label: `${'　'.repeat(depth)}${node.name}`,
    })
    if (node.children?.length) {
      result.push(...flattenDepts(node.children, depth + 1))
    }
  }
  return result
}

export function flattenPermissions(
  nodes: PermissionNode[],
  depth = 0
): FlatNode[] {
  const result: FlatNode[] = []
  for (const node of nodes) {
    result.push({
      id: node.id,
      parentId: node.parentId,
      code: node.code,
      label: `${'　'.repeat(depth)}${node.name} (${node.code})`,
    })
    if (node.children?.length) {
      result.push(...flattenPermissions(node.children, depth + 1))
    }
  }
  return result
}

export function collectPermissionCodes(nodes: PermissionNode[]): string[] {
  const result: string[] = []
  for (const node of nodes) {
    result.push(node.code)
    if (node.children?.length) {
      result.push(...collectPermissionCodes(node.children))
    }
  }
  return result
}
