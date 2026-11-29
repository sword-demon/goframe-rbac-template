import type { Directive } from 'vue'
import { useAuthStore } from '../stores/auth'

export const permissionDirective: Directive<HTMLElement, string> = {
  mounted(el, binding) {
    if (binding.value && !useAuthStore().hasPermission(binding.value)) {
      el.remove()
    }
  },
}
