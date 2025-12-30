<template>
  <main style="padding:24px; font-family:system-ui; max-width: 900px; margin: 0 auto;">
    <h1 style="margin:0 0 8px; font-size:44px;">
      Play<span v-if="gameName"> — {{ gameName }}</span>
    </h1>

    <p style="margin:0 0 18px; opacity:.75; font-size:16px;">
      Answer 5 questions. Your score will be saved automatically.
    </p>

    <p v-if="qPending" style="opacity:.8;">Loading questions...</p>
    <p v-else-if="qError" style="color:#b00020;">Failed to load questions.</p>

    <div v-else>
      <!-- If user is not "signed in" yet -->
      <div
        v-if="!hasDefaultProfile"
        style="
          border:1px solid #e6e6e6;
          border-radius:16px;
          padding:22px;
          background:#fff;
          box-shadow:0 8px 20px rgba(0,0,0,.06);
        "
      >
        <h2 style="margin:0 0 10px; font-size:22px;">Sign in required</h2>
        <p style="margin:0 0 12px; opacity:.75;">
          Please sign in to save your score.
        </p>

        <NuxtLink
          to="/login"
          style="
            display:inline-block;
            padding:10px 14px;
            border-radius:12px;
            border:1px solid #ddd;
            text-decoration:none;
            color:inherit;
            background:#f7f7f7;
          "
        >
          Go to Sign in
        </NuxtLink>

        <p style="margin-top:14px;">
          <NuxtLink to="/">← Back to games</NuxtLink>
        </p>
      </div>

      <!-- 1) FIRST SCREEN: player for THIS match (prefilled from defaults) -->
      <div
        v-else-if="!started"
        style="
          border:1px solid #e6e6e6;
          border-radius:16px;
          padding:22px;
          background:#fff;
          box-shadow:0 8px 20px rgba(0,0,0,.06);
        "
      >
        <h2 style="margin:0 0 10px; font-size:22px;">Player for this match</h2>
        <p style="margin:0 0 14px; opacity:.75;">
          Prefilled from your Sign in. You can change them for this match.
        </p>

        <label style="display:block; margin-bottom:12px;">
          <span style="display:block; font-weight:600; margin-bottom:6px;">Name</span>
          <input
            v-model="playerName"
            placeholder="Your name"
            style="
              display:block; width:100%;
              padding:12px;
              border:1px solid #ddd;
              border-radius:12px;
              outline:none;
            "
          />
        </label>

        <label style="display:block; margin-bottom:12px;">
          <span style="display:block; font-weight:600; margin-bottom:6px;">Email</span>
          <input
            v-model="playerEmail"
            placeholder="you@example.com"
            style="
              display:block; width:100%;
              padding:12px;
              border:1px solid #ddd;
              border-radius:12px;
              outline:none;
            "
          />
        </label>

        <p v-if="playerError" style="color:#b00020; margin:0 0 12px;">
          {{ playerError }}
        </p>

        <button
          @click="startGame"
          style="
            padding:10px 14px;
            border-radius:12px;
            border:1px solid #ddd;
            cursor:pointer;
            background:#f7f7f7;
            font-weight:600;
          "
        >
          Start
        </button>

        <p style="margin-top:14px;">
          <NuxtLink to="/">← Back to games</NuxtLink>
        </p>
      </div>

      <!-- 2) FINISHED SCREEN -->
      <div
        v-else-if="finished"
        style="
          border:1px solid #e6e6e6;
          border-radius:16px;
          padding:22px;
          background:#fff;
          box-shadow:0 8px 20px rgba(0,0,0,.06);
        "
      >
        <h2 style="margin:0 0 10px; font-size:26px; color:#0a7a0a;">🎉 Finished!</h2>

        <div style="display:grid; gap:8px; margin-bottom:10px;">
          <div>Correct: <strong>{{ correctCount }}</strong> / {{ questions.length }}</div>
          <div>Points: <strong>{{ points }}</strong></div>
        </div>

        <p v-if="saving" style="opacity:.8;">Saving score...</p>
        <p v-else-if="saveError" style="color:#b00020;">Failed to save score.</p>
        <p v-else style="color:#0a7a0a;">Score saved.</p>

        <div style="margin-top:14px; display:flex; gap:12px; flex-wrap:wrap; align-items:center;">
          <NuxtLink :to="`/leaderboard/${gameId}`">View leaderboard</NuxtLink>

          <button
            @click="restart"
            style="
              padding:10px 14px;
              border-radius:12px;
              border:1px solid #ddd;
              cursor:pointer;
              background:#f7f7f7;
              font-weight:600;
            "
          >
            Play again
          </button>

          <NuxtLink to="/">Back to games</NuxtLink>
        </div>
      </div>

      <!-- 3) GAME SCREEN -->
      <div
        v-else
        style="
          border:1px solid #e6e6e6;
          border-radius:16px;
          padding:22px;
          background:#fff;
          box-shadow:0 8px 20px rgba(0,0,0,.06);
        "
      >
        <div style="display:flex; justify-content:space-between; align-items:baseline; gap:12px;">
          <h2 style="margin:0; font-size:22px;">
            Question {{ index + 1 }} / {{ questions.length }}
          </h2>
          <span style="opacity:.7;">Correct so far: {{ correctCount }}</span>
        </div>

        <p style="font-size:18px; margin:14px 0 14px; font-weight:600;">
          {{ current?.text }}
        </p>

        <div style="display:grid; gap:10px;">
          <button
            v-for="(c, i) in (current?.choices ?? [])"
            :key="i"
            @click="answer(i)"
            style="
              text-align:left;
              padding:14px;
              border-radius:12px;
              border:1px solid #ddd;
              cursor:pointer;
              background:#f7f7f7;
              font-size:16px;
            "
          >
            {{ c }}
          </button>
        </div>

        <p style="margin-top:16px;">
          <NuxtLink to="/">← Back to games</NuxtLink>
        </p>
      </div>
    </div>
  </main>
</template>

<script setup>
import { computed, ref } from 'vue'

const route = useRoute()
const gameId = Number(route.params.id)

// ---------- Default profile (from /login) ----------
const defaultName = ref('')
const defaultEmail = ref('')

if (process.client) {
  defaultName.value = localStorage.getItem('playerName') || ''
  defaultEmail.value = localStorage.getItem('playerEmail') || ''
}

const hasDefaultProfile = computed(() => !!defaultName.value && !!defaultEmail.value)

// ---------- Match player (editable per match) ----------
const started = ref(false)
const playerName = ref(defaultName.value)
const playerEmail = ref(defaultEmail.value)
const playerError = ref('')

function startGame() {
  playerError.value = ''

  if (!playerName.value.trim()) {
    playerError.value = 'Name is required.'
    return
  }
  if (!playerEmail.value.trim() || !playerEmail.value.includes('@')) {
    playerError.value = 'Valid email is required.'
    return
  }

  started.value = true
  startedAt.value = Date.now()
}

// ------------ Game name ------------
const { data: gamesData } = await useFetch('http://localhost:8080/api/games', { default: () => [] })
const gameName = computed(() => {
  const g = (gamesData.value ?? []).find(x => Number(x.id) === gameId)
  return g?.name ?? ''
})

// ------------ Questions ------------
const { data: questionsData, pending: qPending, error: qError, refresh: refreshQuestions } =
  await useFetch(`http://localhost:8080/api/games/${gameId}/questions`, { default: () => [] })

const questions = computed(() => questionsData.value ?? [])
const index = ref(0)
const correctCount = ref(0)
const startedAt = ref(Date.now())

const finished = computed(() => index.value >= questions.value.length && questions.value.length > 0)
const current = computed(() => questions.value[index.value])

const points = computed(() => {
  const base = correctCount.value * 300
  const durationSec = Math.max(1, Math.floor((Date.now() - startedAt.value) / 1000))
  const speedBonus = Math.max(0, 600 - durationSec)
  return base + speedBonus
})

const saving = ref(false)
const saveError = ref(false)

function answer(choiceIndex) {
  const q = current.value
  if (!q) return

  if (choiceIndex === q.answer) correctCount.value += 1
  index.value += 1

  if (index.value >= questions.value.length) {
    saveScore()
  }
}

async function saveScore() {
  saving.value = true
  saveError.value = false

  // Validate again (safe)
  if (!playerName.value.trim() || !playerEmail.value.trim() || !playerEmail.value.includes('@')) {
    saveError.value = true
    saving.value = false
    return
  }

  const durationSeconds = Math.max(1, Math.floor((Date.now() - startedAt.value) / 1000))

  try {
    await $fetch('http://localhost:8080/api/scores', {
      method: 'POST',
      body: {
        game_id: gameId,
        points: points.value,
        duration_seconds: durationSeconds,
        email: playerEmail.value.trim(),
        name: playerName.value.trim()
      }
    })
  } catch (e) {
    saveError.value = true
  } finally {
    saving.value = false
  }
}

async function restart() {
  index.value = 0
  correctCount.value = 0
  startedAt.value = Date.now()
  saving.value = false
  saveError.value = false
  started.value = false

  // Reset match player to defaults again (prefilled)
  playerName.value = defaultName.value
  playerEmail.value = defaultEmail.value

  await refreshQuestions()
}
</script>
