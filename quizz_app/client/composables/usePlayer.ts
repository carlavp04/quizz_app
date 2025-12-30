import { ref } from 'vue'

type Player = { name: string; email: string } | null

const player = ref<Player>(null)

export function usePlayer() {
  function load() {
    if (typeof window === 'undefined') return

    const name = localStorage.getItem('playerName') || ''
    const email = localStorage.getItem('playerEmail') || ''

    // Solo consideramos "logueado" si hay nombre y email
    if (name.trim() && email.trim()) {
      player.value = { name, email }
    } else {
      player.value = null
    }
  }

  function signIn(payload: { name: string; email: string }) {
    if (typeof window === 'undefined') return

    const name = payload?.name?.trim() || ''
    const email = payload?.email?.trim() || ''

    localStorage.setItem('playerName', name)
    localStorage.setItem('playerEmail', email)

    player.value = name && email ? { name, email } : null
  }

  function signOut() {
    if (typeof window === 'undefined') return

    localStorage.removeItem('playerName')
    localStorage.removeItem('playerEmail')
    player.value = null
  }

  return { player, load, signIn, signOut }
}
