import type { MenuNode } from '../api/types'
import {
  catalogEntryForPath,
  componentForMenu,
  normalizeRoutePath,
} from './catalog'

const reservedPaths = new Set([
  '/',
  '/login',
  '/profile',
  '/welcome',
  '/403',
  '/404',
])

function canInstall(node: MenuNode): boolean {
  const path = normalizeRoutePath(node.path)
  if (reservedPaths.has(path)) {
    return false
  }
  const entry = catalogEntryForPath(path)
  return Boolean(
    componentForMenu(node.component) ??
    (entry ? componentForMenu(entry.component) : undefined)
  )
}

export function filterVisibleMenus(menus: MenuNode[]): MenuNode[] {
  const kept: MenuNode[] = []
  for (const node of menus) {
    const installable = canInstall(node)
    const children = node.children?.length
      ? filterVisibleMenus(node.children)
      : []
    const isContainer = node.component === 'Layout'
    if (!installable && !children.length && !isContainer) {
      console.warn(
        `[router] menu ${node.path} uses unknown component ${node.component}`
      )
    }
    if (installable || children.length) {
      kept.push({ ...node, children: children.length ? children : undefined })
    }
  }
  return kept
}
