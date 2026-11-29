import { describe, expect, it } from 'vitest'
import type { DeptNode, PermissionNode } from '../api/types'
import { flattenDepts, flattenPermissions } from './tree'

describe('tree helpers', () => {
  it('flattens departments with indentation', () => {
    const nodes: DeptNode[] = [
      {
        id: 1,
        parentId: 0,
        name: '总部',
        code: 'ROOT',
        sort: 1,
        status: 1,
        children: [
          {
            id: 2,
            parentId: 1,
            name: '研发部',
            code: 'RD',
            sort: 1,
            status: 1,
          },
        ],
      },
    ]
    const flat = flattenDepts(nodes)
    expect(flat.map((item) => item.id)).toEqual([1, 2])
    expect(flat[1].label.endsWith('研发部')).toBe(true)
  })

  it('flattens permissions', () => {
    const nodes: PermissionNode[] = [
      {
        id: 1,
        parentId: 0,
        type: 'menu',
        code: 'menu:system',
        name: '系统管理',
        path: '/system',
        component: 'Layout',
        icon: '',
        sort: 1,
        visible: 1,
        status: 1,
        children: [
          {
            id: 2,
            parentId: 1,
            type: 'button',
            code: 'user:list',
            name: '查询用户',
            path: '',
            component: '',
            icon: '',
            sort: 1,
            visible: 0,
            status: 1,
          },
        ],
      },
    ]
    expect(flattenPermissions(nodes).map((item) => item.code)).toEqual([
      'menu:system',
      'user:list',
    ])
  })
})
