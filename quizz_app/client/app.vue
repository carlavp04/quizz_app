<template>
  <div>
    <header
      style="display:flex; justify-content:space-between; align-items:center; padding:14px 18px; border-bottom:1px solid #eee;"
    >
      <NuxtLink to="/" style="text-decoration:none; color:inherit; font-weight:700;">
        Quiz App
      </NuxtLink>

      <div style="display:flex; gap:12px; align-items:center;">
        <!-- SI HAY USUARIO -->
        <span v-if="player && player.name" style="opacity:.8;">
          Signed in as <strong>{{ player.name }}</strong>
        </span>

        <button
          v-if="player && player.name"
          @click="onSignOut"
          style="border:1px solid #ddd; background:white; padding:8px 12px; border-radius:10px; cursor:pointer;"
        >
          Sign out
        </button>

        <!-- SI NO HAY USUARIO -->
        <NuxtLink v-else to="/login">
          Sign in
        </NuxtLink>
      </div>
    </header>

    <NuxtPage />
  </div>
</template>

<script setup>
const { player, load, signOut } = usePlayer()

onMounted(() => {
  load()
})

function onSignOut() {
  signOut()
  navigateTo('/')
}
</script>
