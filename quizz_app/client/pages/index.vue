<template>
  <main style="padding:24px; font-family:system-ui; max-width: 1000px; margin: 0 auto;">
    <h1 style="font-size:52px; margin:18px 0 10px; letter-spacing:-.5px;">
      Quiz App
    </h1>
    <p style="margin:0 0 22px; opacity:.75;">
      Choose a game and try to reach the top of the leaderboard.
    </p>

    <div v-if="pending" style="opacity:.8;">Loading games...</div>
    <div v-else-if="error" style="color:#b00020;">Error loading games.</div>

    <div
      v-else
      style="
        display:grid;
        grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
        gap:16px;
      "
    >
      <div
        v-for="g in games"
        :key="g.id"
        style="
          border:1px solid #e6e6e6;
          border-radius:18px;
          background:#fff;
          box-shadow:0 8px 20px rgba(0,0,0,.06);
          padding:16px;
          display:flex;
          flex-direction:column;
          gap:10px;
        "
      >
        <div style="display:flex; justify-content:space-between; align-items:flex-start; gap:12px;">
          <div style="min-width:0;">
            <div style="font-size:20px; font-weight:800; margin-bottom:4px;">
              {{ g.name }}
            </div>
            <div style="opacity:.8; line-height:1.35;">
              {{ g.description }}
            </div>
          </div>

          <span :style="pillStyle(g.difficulty)">
            {{ g.difficulty }}
          </span>
        </div>

        <div style="display:flex; gap:10px; flex-wrap:wrap; margin-top:6px;">
          <NuxtLink
            :to="`/games/${g.id}`"
            style="
              display:inline-block;
              padding:10px 12px;
              border-radius:12px;
              border:1px solid #ddd;
              background:#f7f7f7;
              text-decoration:none;
              color:inherit;
              font-weight:700;
            "
          >
            ▶ Play
          </NuxtLink>

          <NuxtLink
            :to="`/leaderboard/${g.id}`"
            style="display:inline-block; padding:10px 12px; border-radius:12px; border:1px solid #ddd; text-decoration:none; color:inherit;"
          >
            View leaderboard
          </NuxtLink>
        </div>
      </div>
    </div>

    <p style="margin-top:18px; opacity:.65; font-size:14px;">
      Backend: http://localhost:8080 • Frontend: http://localhost:3000
    </p>
  </main>
</template>

<script setup>
const { data: games, pending, error } = await useFetch('http://localhost:8080/api/games', {
  default: () => []
})

function pillStyle(difficulty) {
  const base =
    'display:inline-block; padding:6px 10px; border-radius:999px; border:1px solid #ddd; font-weight:700; font-size:13px; white-space:nowrap;'
  const d = String(difficulty || '').toLowerCase()

  if (d.includes('easy') || d.includes('fácil')) return base + ' background:#eefbf1; border-color:#bfe8c9;'
  if (d.includes('medium') || d.includes('media')) return base + ' background:#fff8e6; border-color:#f0db9a;'
  if (d.includes('hard') || d.includes('difícil')) return base + ' background:#ffecec; border-color:#f1b5b5;'

  return base + ' background:#f7f7f7;'
}
</script>
