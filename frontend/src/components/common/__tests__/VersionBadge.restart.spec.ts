import { mount } from '@vue/test-utils'
import { expect, it, vi } from 'vitest'

import VersionBadge from '../VersionBadge.vue'

vi.mock('@/stores', () => ({
  useAuthStore: () => ({ isAdmin: true }),
  useAppStore: () => ({
    currentVersion: '0.2.30', latestVersion: '0.2.31', hasUpdate: true, buildType: 'release',
    fetchVersion: vi.fn(), clearVersionCache: vi.fn()
  })
}))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copied: false, copyToClipboard: vi.fn() }) }))

it('keeps the administrator version menu read-only even on a release build', async () => {
  const wrapper = mount(VersionBadge)
  await wrapper.get('button').trigger('click')
  expect(wrapper.text()).not.toMatch(/restartService|performUpdate|rollback/i)
  wrapper.unmount()
})
