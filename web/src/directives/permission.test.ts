// @vitest-environment jsdom
import { describe, expect, it } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { permissionDirective } from './permission'
import { useAuthStore } from '../stores/auth'

function applyDirective(
  code: string,
  permissions: string[] = ['user:list'],
  roles: string[] = []
): boolean {
  const pinia = createPinia()
  setActivePinia(pinia)
  const auth = useAuthStore()
  auth.permissions = permissions
  auth.roles = roles
  const element = document.createElement('button')
  document.body.appendChild(element)
  ;(permissionDirective as any).mounted(element, { value: code })
  const exists = document.body.contains(element)
  element.remove()
  return exists
}

describe('v-permission', () => {
  it('keeps elements when permission is granted', () => {
    expect(applyDirective('user:list')).toBe(true)
  })

  it('removes elements when permission is missing', () => {
    expect(applyDirective('role:delete')).toBe(false)
  })

  it('keeps elements for super administrators', () => {
    expect(applyDirective('role:delete', [], ['super_admin'])).toBe(true)
  })
})
