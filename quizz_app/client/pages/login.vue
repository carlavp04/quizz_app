<template>
  <main style="padding:24px; font-family:system-ui; max-width:700px; margin:0 auto;">
    <h1 style="font-size:48px; margin:20px 0 10px;">Sign in</h1>
    <p style="opacity:.8; margin:0 0 18px;">
      Enter your name and email to save scores.
    </p>

    <label style="display:block; margin-bottom:12px;">
      Name
      <input
        v-model="name"
        placeholder="Your name"
        style="display:block; width:100%; padding:12px; border:1px solid #ddd; border-radius:12px; margin-top:6px;"
      />
    </label>

    <label style="display:block; margin-bottom:12px;">
      Email
      <input
        v-model="email"
        placeholder="you@example.com"
        style="display:block; width:100%; padding:12px; border:1px solid #ddd; border-radius:12px; margin-top:6px;"
      />
    </label>

    <p v-if="error" style="color:#b00020; margin:0 0 12px;">
      {{ error }}
    </p>

    <button
      @click="onSubmit"
      style="padding:10px 14px; border-radius:10px; border:1px solid #ddd; cursor:pointer;"
    >
      Continue
    </button>

    <p style="margin-top:14px;">
      <NuxtLink to="/">← Back</NuxtLink>
    </p>
  </main>
</template>

<script setup>
import { ref, onMounted } from 'vue'

const { player, load, signIn } = usePlayer()

const name = ref('')
const email = ref('')
const error = ref('')

onMounted(() => {
  load()

  // Si ya hay usuario, volvemos a home
  if (player.value) {
    navigateTo('/')
    return
  }

  // Prefill desde localStorage
  if (typeof window !== 'undefined') {
    name.value = localStorage.getItem('playerName') || ''
    email.value = localStorage.getItem('playerEmail') || ''
  }
})

function onSubmit() {
  error.value = ''

  const n = name.value.trim()
  const e = email.value.trim()

  if (!n) {
    error.value = 'Name is required.'
    return
  }

  if (!e || !e.includes('@')) {
    error.value = 'Valid email is required.'
    return
  }

  // ✅ ESTA ERA LA CLAVE: SE PASA UN OBJETO
  signIn({
    name: n,
    email: e
  })

  navigateTo('/')
}
</script>
