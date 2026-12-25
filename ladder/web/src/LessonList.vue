<script setup lang="ts">
import { LESSON_COUNT } from './lessons'
import { progress } from './progress'

const state = (n: number) =>
  n in progress.place ? 'started' : progress.done.includes(n) ? 'done' : ''

const label = (n: number) =>
  ({ started: `Урок ${n}, начат`, done: `Урок ${n}, пройден`, '': `Урок ${n}` })[state(n)]
</script>

<template>
  <main class="list">
    <h1 lang="sr-Latn">Govorim srpski</h1>
    <nav>
      <a v-for="n in LESSON_COUNT" :key="n" :href="`#/${n}`" :class="state(n)" :aria-label="label(n)">
        {{ n }}
      </a>
    </nav>
  </main>
</template>

<style scoped>
.list {
  max-width: 40rem;
  margin: 0 auto;
  padding: 3rem 1.25rem;
}

h1 {
  margin: 0 0 2rem;
  font-size: 1.75rem;
}

nav {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(3.25rem, 1fr));
  gap: 0.5rem;
}

nav a {
  display: grid;
  place-items: center;
  aspect-ratio: 1;
  border: 1px solid var(--line);
  border-radius: 0.5rem;
  color: inherit;
  text-decoration: none;
  font-variant-numeric: tabular-nums;
}

nav a:hover {
  border-color: var(--accent);
}

nav a.done {
  border-color: transparent;
  background: var(--done);
}

nav a.started {
  border: 2px solid var(--accent);
}
</style>
