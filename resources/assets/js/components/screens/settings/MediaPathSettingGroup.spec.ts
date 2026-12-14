import { describe, expect, it } from 'vite-plus/test'
import { createHarness } from '@/__tests__/TestHarness'
import { settingStore } from '@/stores/settingStore'
import Router from '@/router'
import { screen, waitFor } from '@testing-library/vue'
import { DialogBoxStub, MessageToasterStub } from '@/__tests__/stubs'
import { eventBus } from '@/utils/eventBus'

import Component from './MediaPathSettingGroup.vue'

describe('mediaPathSettingGroup.vue', () => {
  const h = createHarness()

  const renderComponent = () => {
    return h.render(Component)
  }

  it('submits the settings form', async () => {
    const updateMock = h.mock(settingStore, 'updateMediaPath')
    const goMock = h.mock(Router, 'go')

    settingStore.state.media_path = ''
    renderComponent()

    await h.type(screen.getByPlaceholderText('/path/to/your/music'), '/media')
    await h.user.click(screen.getByTestId('submit'))

    await waitFor(() => {
      expect(updateMock).toHaveBeenCalledWith('/media')
      expect(goMock).toHaveBeenCalledWith('/#/home', true)
    })
  })

  it('confirms upon media path change', async () => {
    const updateMock = h.mock(settingStore, 'updateMediaPath')
    const goMock = h.mock(Router, 'go')
    const confirmMock = h.mock(DialogBoxStub.value, 'confirm')

    settingStore.state.media_path = '/old'
    h.render(Component)

    await h.type(screen.getByPlaceholderText('/path/to/your/music'), '/new')
    await h.user.click(screen.getByTestId('submit'))

    await waitFor(() => {
      expect(updateMock).not.toHaveBeenCalled()
      expect(goMock).not.toHaveBeenCalled()
      expect(confirmMock).toHaveBeenCalled()
    })
  })

  it('shows the scan in a loading toast', async () => {
    h.mock(settingStore, 'updateMediaPath').mockResolvedValue(false)
    h.mock(Router, 'go')
    const toastMock = h.mock(MessageToasterStub.value, 'promise')

    settingStore.state.media_path = ''
    renderComponent()

    await h.type(screen.getByPlaceholderText('/path/to/your/music'), '/media')
    await h.user.click(screen.getByTestId('submit'))

    await waitFor(() => expect(toastMock).toHaveBeenCalled())
    await expect(toastMock.mock.calls[0][0]).resolves.toBeUndefined()
  })

  const submitWithBackgroundScan = async () => {
    h.mock(settingStore, 'updateMediaPath').mockResolvedValue(true)
    const goMock = h.mock(Router, 'go')
    const toastMock = h.mock(MessageToasterStub.value, 'promise').mockReturnValue('scan-toast')

    settingStore.state.media_path = ''
    renderComponent()

    await h.type(screen.getByPlaceholderText('/path/to/your/music'), '/media')
    await h.user.click(screen.getByTestId('submit'))
    await waitFor(() => expect(goMock).toHaveBeenCalledWith('/#/home', true))

    return { scanningLibrary: toastMock.mock.calls[0][0] as Promise<void> }
  }

  it('shows the progress of a background scan until it completes', async () => {
    const updateToastMock = h.mock(MessageToasterStub.value, 'update')
    const { scanningLibrary } = await submitWithBackgroundScan()

    eventBus.emit('LIBRARY_SCAN_PROGRESSED', 1, 2)

    expect(updateToastMock).toHaveBeenCalledWith('scan-toast', expect.anything())

    eventBus.emit('LIBRARY_SCAN_COMPLETED')

    await expect(scanningLibrary).resolves.toBeUndefined()
  })

  it('shows when a background scan fails', async () => {
    const { scanningLibrary } = await submitWithBackgroundScan()

    eventBus.emit('LIBRARY_SCAN_FAILED')

    await expect(scanningLibrary).rejects.toThrow()
  })
})
