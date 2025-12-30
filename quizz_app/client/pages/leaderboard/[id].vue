<template>
  <main style="padding:24px; font-family:system-ui; max-width: 900px; margin: 0 auto;">
    <h1 style="margin:0 0 8px; font-size:44px;">
      Leaderboard<span v-if="gameName"> — {{ gameName }}</span>
    </h1>
    <p style="margin:0 0 18px; opacity:.75;">
      Top scores for this game.
    </p>

    <div v-if="pending" style="opacity:.8;">Loading leaderboard...</div>

    <div v-else-if="error" style="color:#b00020;">
      Error loading leaderboard.
      <div style="margin-top:10px;">
        <button
          @click="refresh()"
          style="padding:10px 14px; border-radius:12px; border:1px solid #ddd; background:#f7f7f7; cursor:pointer;"
        >
          Retry
        </button>
      </div>
    </div>

    <div v-else style="display:grid; gap:14px;">
      <div
        style="
          border:1px solid #e6e6e6;
          border-radius:16px;
          background:#fff;
          box-shadow:0 8px 20px rgba(0,0,0,.06);
          overflow:hidden;
        "
      >
        <div style="padding:16px 18px; border-bottom:1px solid #eee; display:flex; justify-content:space-between; gap:12px; align-items:baseline;">
          <div style="font-weight:700;">Ranking</div>
          <div style="opacity:.7; font-size:14px;">
            Showing {{ rows.length }} result{{ rows.length === 1 ? '' : 's' }}
          </div>
        </div>

        <div v-if="rows.length === 0" style="padding:18px; opacity:.8;">
          No scores yet for this game.
        </div>

        <table v-else style="width:100%; border-collapse:collapse;">
          <thead>
            <tr style="background:#fafafa;">
              <th style="text-align:left; padding:12px 14px; border-bottom:1px solid #eee; width:72px;">#</th>
              <th style="text-align:left; padding:12px 14px; border-bottom:1px solid #eee;">Player</th>
              <th style="text-align:right; padding:12px 14px; border-bottom:1px solid #eee; width:140px;">Points</th>
              <th style="text-align:right; padding:12px 14px; border-bottom:1px solid #eee; width:160px;">Time</th>
              <th style="text-align:right; padding:12px 14px; border-bottom:1px solid #eee; width:220px;">Played</th>
            </tr>
          </thead>

          <tbody>
            <tr
              v-for="(row, i) in rows"
              :key="i"
              :style="rowStyle(i)"
            >
              <td style="padding:12px 14px; border-bottom:1px solid #f0f0f0;">
                <span :style="badgeStyle(i)">{{ i + 1 }}</span>
              </td>

              <td style="padding:12px 14px; border-bottom:1px solid #f0f0f0;">
                <div style="font-weight:700;">{{ row.user_name }}</div>
                <div v-if="row.email" style="opacity:.65; font-size:13px;">{{ row.email }}</div>
              </td>

              <td style="padding:12px 14px; border-bottom:1px solid #f0f0f0; text-align:right; font-weight:800;">
                {{ row.points }}
              </td>

              <td style="padding:12px 14px; border-bottom:1px solid #f0f0f0; text-align:right; opacity:.85;">
                {{ formatDuration(row.duration_seconds) }}
              </td>

              <td style="padding:12px 14px; border-bottom:1px solid #f0f0f0; text-align:right; opacity:.75;">
                {{ formatDate(row.played_at) }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div style="display:flex; gap:12px; flex-wrap:wrap; align-items:center;">
        <NuxtLink :to="`/games/${gameId}`">Play this game</NuxtLink>
        <NuxtLink to="/">← Back to games</NuxtLink>

        <button
          @click="refresh()"
          style="margin-left:auto; padding:10px 14px; border-radius:12px; border:1px solid #ddd; background:#f7f7f7; cursor:pointer;"
        >
          Refresh
        </button>
      </div>
    </div>
  </main>
</template>

<script setup>
import { computed } from 'vue'

const route = useRoute()
const gameId = Number(route.params.id)

// game name
const { data: gamesData } = await useFetch('http://localhost:8080/api/games', { default: () => [] })
const gameName = computed(() => {
  const g = (gamesData.value ?? []).find(x => Number(x.id) === gameId)
  return g?.name ?? ''
})

// leaderboard
const { data, pending, error, refresh } = await useFetch(
  `http://localhost:8080/api/games/${gameId}/leaderboard`,
  { default: () => [] }
)

const rows = computed(() => data.value ?? [])

// --- UI helpers ---
function badgeStyle(i) {
  // top 3 nicer badge
  const base = 'display:inline-block; min-width:34px; text-align:center; padding:6px 10px; border-radius:999px; font-weight:800;'
  if (i === 0) return base + ' background:#fff7cc; border:1px solid #f1df7a;'
  if (i === 1) return base + ' background:#f1f1f1; border:1px solid #d9d9d9;'
  if (i === 2) return base + ' background:#ffe6d6; border:1px solid #f1c2a8;'
  return base + ' background:#f7f7f7; border:1px solid #e1e1e1;'
}

function rowStyle(i) {
  // subtle highlight for top rows
  if (i === 0) return 'background:#fffdf0;'
  if (i === 1) return 'background:#fcfcfc;'
  if (i === 2) return 'background:#fff7f1;'
  return ''
}

function formatDuration(v) {
  // backend currently sends duration_seconds as a string (because fmt.Sprint + %q)
  if (v == null) return '—'
  const n = Number(v)
  if (!Number.isFinite(n) || n <= 0) return '—'
  const m = Math.floor(n / 60)
  const s = n % 60
  if (m <= 0) return `${s}s`
  return `${m}m ${s}s`
}

function formatDate(v) {
  if (!v) return '—'
  const d = new Date(v)
  if (Number.isNaN(d.getTime())) return String(v)
  // short format
  return d.toLocaleString()
}
</script>
