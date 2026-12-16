// SEERCAT-CUSTOM(fork-update)
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import VersionBadge from '../VersionBadge.vue'

const { app, versions, rollback, copy } = vi.hoisted(() => ({
  app: {
    currentVersion: '0.2.29-seerCat.2',
    latestVersion: '0.2.29-seerCat.2',
    releaseInfo: { html_url: 'https://github.com/Wei-Shaw/sub2api/releases/tag/v0.2.29' },
    buildType: 'release',
    hasUpdate: false,
    fetchVersion: vi.fn(),
    clearVersionCache: vi.fn()
  },
  versions: vi.fn(),
  rollback: vi.fn(),
  copy: vi.fn()
}))

vi.mock('@/stores', () => ({ useAuthStore: () => ({ isAdmin: true }), useAppStore: () => app }))
vi.mock('@/api/admin/system', () => ({ getRollbackVersions: versions, rollback }))
vi.mock('@/composables/useClipboard', () => ({ useClipboard: () => ({ copied: false, copyToClipboard: copy }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
enableAutoUnmount(afterEach)

async function openRollback(version: string) {
  versions.mockResolvedValue({ versions: [{ version, published_at: '' }] })
  const wrapper = mount(VersionBadge, { global: { stubs: { Icon: true } } })
  const button = (label: string) => wrapper.findAll('button').find(item => item.text() === label)!
  await wrapper.get('button').trigger('click')
  await button('version.rollback').trigger('click')
  await flushPromises()
  await button(`v${version}`).trigger('click')
  return { wrapper, button }
}

describe('VersionBadge fork releases', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('uses the fork for version links and Linux rollbacks, preserving the exact revision', async () => {
    const { wrapper, button } = await openRollback('0.2.29-seerCat.1')
    expect(wrapper.get('a').attributes('href')).toBe('https://github.com/gokele/sub2api/releases/tag/v0.2.29-seerCat.2')
    const command = wrapper.get('code').text()
    expect(command).toContain('https://raw.githubusercontent.com/gokele/sub2api/v0.2.29-seerCat.2/deploy/install.sh')
    expect(command).toMatch(/rollback v0\.2\.29-seerCat\.1$/)
    expect(wrapper.text()).not.toMatch(/docker|weishaw/i)
    await button('version.copyCommand').trigger('click')
    expect(copy).toHaveBeenCalledWith(command)
    rollback.mockResolvedValue({ need_restart: true })
    await button('version.rollbackConfirm').trigger('click')
    expect(rollback).toHaveBeenCalledWith('0.2.29-seerCat.1')
  })

  it('never interpolates a malformed release tag into the shell command', async () => {
    const { wrapper } = await openRollback('0.2.29-seerCat.1 extra')
    expect(wrapper.find('code').exists()).toBe(false)
  })
})
