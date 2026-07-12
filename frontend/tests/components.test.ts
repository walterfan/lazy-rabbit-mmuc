import { describe, it, expect } from 'vitest'
import { mount } from '@vue/test-utils'
import EntryScreen from '../src/components/EntryScreen.vue'
import ChatScreen from '../src/components/ChatScreen.vue'
import NavBar from '../src/components/NavBar.vue'
import AppFooter from '../src/components/AppFooter.vue'
import AuthView from '../src/components/AuthView.vue'
import SettingsView from '../src/components/SettingsView.vue'

describe('EntryScreen', () => {
  it('disables Join until a valid room (6-9 digits) and name are filled', async () => {
    const wrapper = mount(EntryScreen)
    const btn = wrapper.get('[data-test="join"]')
    expect((btn.element as HTMLButtonElement).disabled).toBe(true)

    // Too-short room number stays invalid.
    await wrapper.get('[data-test="room"]').setValue('123')
    await wrapper.get('[data-test="name"]').setValue('alice')
    expect((btn.element as HTMLButtonElement).disabled).toBe(true)
    expect(wrapper.find('[data-test="room-invalid"]').exists()).toBe(true)

    // Valid 6-digit room enables Join (password optional).
    await wrapper.get('[data-test="room"]').setValue('123456')
    expect((btn.element as HTMLButtonElement).disabled).toBe(false)
  })

  it('emits join with room, name, password', async () => {
    const wrapper = mount(EntryScreen)
    await wrapper.get('[data-test="room"]').setValue('123456')
    await wrapper.get('[data-test="name"]').setValue('alice')
    await wrapper.get('[data-test="password"]').setValue('secret')
    await wrapper.get('form').trigger('submit')
    expect(wrapper.emitted('join')?.[0]).toEqual(['123456', 'alice', 'secret'])
  })

  it('hides the name field and joins as the logged-in user', async () => {
    const wrapper = mount(EntryScreen, {
      props: { loggedIn: true, currentUser: 'alice' },
    })
    expect(wrapper.find('[data-test="name"]').exists()).toBe(false)
    await wrapper.get('[data-test="room"]').setValue('123456')
    await wrapper.get('form').trigger('submit')
    expect(wrapper.emitted('join')?.[0]).toEqual(['123456', 'alice', ''])
  })

  it('renders an error message', () => {
    const wrapper = mount(EntryScreen, { props: { errorMessage: 'name already in use' } })
    expect(wrapper.get('[data-test="error"]').text()).toContain('name already in use')
  })

  it('prefills the room number from initialRoom (e.g. /rooms/111222)', async () => {
    const wrapper = mount(EntryScreen, { props: { initialRoom: '111222' } })
    const roomInput = wrapper.get('[data-test="room"]').element as HTMLInputElement
    expect(roomInput.value).toBe('111222')
    // Join is enabled once a name is provided (room already valid).
    await wrapper.get('[data-test="name"]').setValue('alice')
    expect((wrapper.get('[data-test="join"]').element as HTMLButtonElement).disabled).toBe(false)
  })

  it('joins the prefilled room from the URL', async () => {
    const wrapper = mount(EntryScreen, { props: { initialRoom: '111222' } })
    await wrapper.get('[data-test="name"]').setValue('alice')
    await wrapper.get('form').trigger('submit')
    expect(wrapper.emitted('join')?.[0]).toEqual(['111222', 'alice', ''])
  })
})

describe('ChatScreen', () => {
  const base = {
    room: '1234',
    currentUser: 'alice',
    occupants: [
      { name: 'alice', role: 'owner' },
      { name: 'bob', role: 'participant' },
    ],
    messages: [{ seq: 1, sender: 'bob', body: 'hi' }],
  }

  it('renders occupants and messages', () => {
    const wrapper = mount(ChatScreen, { props: base })
    expect(wrapper.findAll('[data-test="occupant"]')).toHaveLength(2)
    expect(wrapper.get('[data-test="message"]').text()).toContain('bob')
    expect(wrapper.get('[data-test="message"]').text()).toContain('hi')
  })

  it('emits send with the composed body', async () => {
    const wrapper = mount(ChatScreen, { props: base })
    await wrapper.get('[data-test="composer"]').setValue('hello')
    await wrapper.get('form').trigger('submit')
    expect(wrapper.emitted('send')?.[0]).toEqual(['hello'])
  })

  it('renders the left quick menu and emits leave/clear/save', async () => {
    const wrapper = mount(ChatScreen, { props: base })
    expect(wrapper.find('[data-test="quick-menu"]').exists()).toBe(true)
    await wrapper.get('[data-test="qm-leave"]').trigger('click')
    await wrapper.get('[data-test="qm-clear"]').trigger('click')
    await wrapper.get('[data-test="qm-save"]').trigger('click')
    expect(wrapper.emitted('leave')).toBeTruthy()
    expect(wrapper.emitted('clear')).toBeTruthy()
    expect(wrapper.emitted('save')).toBeTruthy()
  })

  it('shows Kickoff only to the host and emits the selected occupant', async () => {
    const host = mount(ChatScreen, { props: base })
    expect(host.find('[data-test="qm-kickoff"]').exists()).toBe(true)
    // Select bob, then kickoff.
    await host.findAll('input[type="radio"]')[0].setValue()
    await host.get('[data-test="qm-kickoff"]').trigger('click')
    expect(host.emitted('kickoff')?.[0]).toEqual(['bob'])

    // A participant does not see Kickoff.
    const guest = mount(ChatScreen, { props: { ...base, currentUser: 'bob' } })
    expect(guest.find('[data-test="qm-kickoff"]').exists()).toBe(false)
  })

  it('hides audio controls when audio is disabled', () => {
    const wrapper = mount(ChatScreen, { props: base })
    expect(wrapper.find('[data-test="qm-audio-join"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="qm-audio-mute"]').exists()).toBe(false)
  })

  it('shows Join Audio and emits audioJoin when enabled', async () => {
    const wrapper = mount(ChatScreen, { props: { ...base, audioEnabled: true } })
    const btn = wrapper.get('[data-test="qm-audio-join"]')
    await btn.trigger('click')
    expect(wrapper.emitted('audioJoin')).toBeTruthy()
  })

  it('shows Mute and emits audioMute when audio is active', async () => {
    const wrapper = mount(ChatScreen, {
      props: { ...base, audioEnabled: true, audioActive: true },
    })
    expect(wrapper.find('[data-test="qm-audio-join"]').exists()).toBe(false)
    await wrapper.get('[data-test="qm-audio-mute"]').trigger('click')
    expect(wrapper.emitted('audioMute')).toBeTruthy()
  })

  it('renders an audio indicator for publishing occupants', () => {
    const wrapper = mount(ChatScreen, {
      props: {
        ...base,
        occupants: [
          { name: 'alice', role: 'owner', publishing: false },
          { name: 'bob', role: 'participant', publishing: true },
        ],
      },
    })
    expect(wrapper.findAll('[data-test="audio-indicator"]')).toHaveLength(1)
  })

  it('hides video controls when video is disabled', () => {
    const wrapper = mount(ChatScreen, { props: base })
    expect(wrapper.find('[data-test="qm-video-start"]').exists()).toBe(false)
    expect(wrapper.find('[data-test="qm-video-stop"]').exists()).toBe(false)
  })

  it('shows Start Video and emits videoJoin when enabled', async () => {
    const wrapper = mount(ChatScreen, { props: { ...base, videoEnabled: true } })
    await wrapper.get('[data-test="qm-video-start"]').trigger('click')
    expect(wrapper.emitted('videoJoin')).toBeTruthy()
  })

  it('shows Stop Video and emits videoStop when video is active', async () => {
    const wrapper = mount(ChatScreen, {
      props: { ...base, videoEnabled: true, videoActive: true },
    })
    expect(wrapper.find('[data-test="qm-video-start"]').exists()).toBe(false)
    await wrapper.get('[data-test="qm-video-stop"]').trigger('click')
    expect(wrapper.emitted('videoStop')).toBeTruthy()
  })

  it('renders a video indicator for occupants publishing video', () => {
    const wrapper = mount(ChatScreen, {
      props: {
        ...base,
        occupants: [
          { name: 'alice', role: 'owner', publishingVideo: false },
          { name: 'bob', role: 'participant', publishingVideo: true },
        ],
      },
    })
    expect(wrapper.findAll('[data-test="video-indicator"]')).toHaveLength(1)
  })
})

describe('NavBar', () => {
  it('shows Login/Signup when logged out and emits events', async () => {
    const wrapper = mount(NavBar, { props: { loggedIn: false } })
    expect(wrapper.find('[data-test="nav-login"]').exists()).toBe(true)
    expect(wrapper.find('[data-test="nav-signup"]').exists()).toBe(true)
    await wrapper.get('[data-test="nav-home"]').trigger('click')
    expect(wrapper.emitted('navigate')?.[0]).toEqual(['home'])
    await wrapper.get('[data-test="nav-login"]').trigger('click')
    expect(wrapper.emitted('login')).toBeTruthy()
  })

  it('shows Logout when logged in', () => {
    const wrapper = mount(NavBar, { props: { loggedIn: true, userName: 'alice' } })
    expect(wrapper.find('[data-test="nav-logout"]').exists()).toBe(true)
    expect(wrapper.get('[data-test="nav-user"]').text()).toContain('alice')
  })
})

describe('AppFooter', () => {
  it('renders a copyright notice', () => {
    const wrapper = mount(AppFooter)
    expect(wrapper.get('[data-test="footer"]').text()).toContain('lazy-rabbit-mmuc')
    expect(wrapper.get('[data-test="footer"]').text()).toMatch(/©|\d{4}/)
  })
})

describe('AuthView', () => {
  it('emits submit with username and password', async () => {
    const wrapper = mount(AuthView, { props: { mode: 'login' } })
    await wrapper.get('[data-test="auth-username"]').setValue('alice')
    await wrapper.get('[data-test="auth-password"]').setValue('secret1')
    await wrapper.get('form').trigger('submit')
    expect(wrapper.emitted('submit')?.[0]).toEqual(['alice', 'secret1'])
  })

  it('shows the auth error and can switch mode', async () => {
    const wrapper = mount(AuthView, {
      props: { mode: 'login', errorMessage: 'invalid credentials' },
    })
    expect(wrapper.get('[data-test="auth-error"]').text()).toContain('invalid credentials')
    await wrapper.get('[data-test="auth-switch"]').trigger('click')
    expect(wrapper.emitted('switchMode')?.[0]).toEqual(['signup'])
  })
})

describe('SettingsView', () => {
  it('displays the effective settings', () => {
    const settings = {
      allowGuests: false,
      enforceRoomPassword: true,
      passwordRule: 'digits' as const,
      roomNumberMin: 6,
      roomNumberMax: 9,
      passwordMin: 6,
      passwordMax: 9,
    }
    const wrapper = mount(SettingsView, { props: { settings } })
    expect(wrapper.get('[data-test="set-guests"]').text()).toContain('No')
    expect(wrapper.get('[data-test="set-enforce"]').text()).toContain('Yes')
    expect(wrapper.get('[data-test="set-pwrule"]').text()).toContain('digits')
  })
})
