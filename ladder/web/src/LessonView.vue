<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { audioUrl, loadLesson, type Lesson } from './lessons'
import { finish, progress } from './progress'

type Stage = 'pieces' | 'question' | 'revealed'

const props = defineProps<{ n: number }>()

const lesson = ref<Lesson>()
const failed = ref(false)
const step = ref(progress.place[props.n] ?? 0)
const stage = ref<Stage>('question')
let audio: HTMLAudioElement | undefined

// The step after the last one is the whole story.
const last = computed(() => lesson.value?.ladder.length ?? 0)
const pieces = computed(() => lesson.value?.ladder[step.value]?.new ?? [])
const phrase = computed(() => lesson.value?.ladder[step.value] ?? lesson.value?.text)

function goTo(to: number) {
  audio?.pause()
  step.value = to
  stage.value = pieces.value.length ? 'pieces' : 'question'
  audio = new Audio(audioUrl(props.n, to))
}

function play() {
  if (!audio) return
  audio.currentTime = 0
  audio.play().catch(() => {})
}

function next() {
  if (!lesson.value) return
  if (stage.value === 'pieces') {
    stage.value = 'question'
  } else if (stage.value === 'question') {
    stage.value = 'revealed'
    play()
  } else if (step.value < last.value) {
    goTo(step.value + 1)
    progress.place[props.n] = step.value
  } else {
    finish(props.n)
    location.hash = ''
  }
}

function onKey(event: KeyboardEvent) {
  if (event.repeat || event.ctrlKey || event.metaKey || event.altKey) return
  if (event.key === 'Enter' && !(event.target as Element).closest('a, .replay')) {
    event.preventDefault()
    next()
  } else if (event.code === 'KeyR' && stage.value === 'revealed') {
    play()
  }
}

onMounted(async () => {
  addEventListener('keydown', onKey)
  try {
    lesson.value = await loadLesson(props.n)
    goTo(Math.min(step.value, last.value))
  } catch {
    failed.value = true
  }
})

onUnmounted(() => {
  removeEventListener('keydown', onKey)
  audio?.pause()
})
</script>

<template>
  <main class="lesson">
    <header>
      <a href="#">← Уроки</a>
      <span>{{ n }}</span>
    </header>
    <progress :value="step" :max="last || 1" aria-label="Пройдено в уроке" />

    <p v-if="failed">Урок не загрузился. Обновите страницу.</p>

    <template v-else-if="phrase">
      <section aria-live="polite">
        <dl v-if="stage === 'pieces'">
          <div v-for="piece in pieces" :key="piece.sr">
            <dt lang="sr-Latn">{{ piece.sr }}</dt>
            <dd>{{ piece.ru }}</dd>
          </div>
        </dl>
        <template v-else>
          <p>{{ phrase.ru }}</p>
          <p v-if="stage === 'revealed'" class="answer" lang="sr-Latn">{{ phrase.sr }}</p>
        </template>
      </section>

      <footer>
        <button v-if="stage === 'revealed'" class="replay" @mousedown.prevent @click="play">
          Ещё раз <kbd>R</kbd>
        </button>
        <button class="next" @click="next">
          {{ stage === 'question' ? 'Показать' : stage === 'revealed' && step === last ? 'Готово' : 'Дальше' }}
          <kbd>Enter</kbd>
        </button>
      </footer>
    </template>
  </main>
</template>

<style scoped>
.lesson {
  display: flex;
  flex-direction: column;
  max-width: 40rem;
  min-height: 100dvh;
  margin: 0 auto;
  padding: 1.25rem;
}

header {
  display: flex;
  justify-content: space-between;
  color: var(--dim);
}

header a {
  color: inherit;
  text-decoration: none;
}

progress {
  appearance: none;
  width: 100%;
  height: 3px;
  margin-top: 1rem;
  border: 0;
  background: var(--line);
}

progress::-webkit-progress-bar {
  background: var(--line);
}

progress::-webkit-progress-value {
  background: var(--accent);
}

progress::-moz-progress-bar {
  background: var(--accent);
}

section {
  flex: 1;
  padding: 18vh 0 2rem;
  font-size: clamp(1.25rem, 4.5vw, 1.625rem);
  line-height: 1.45;
}

p,
dl,
dd {
  margin: 0;
}

.answer {
  margin-top: 1.5rem;
  font-weight: 650;
}

dl {
  display: grid;
  gap: 1rem;
}

dt {
  font-weight: 650;
}

dd {
  color: var(--dim);
  font-size: 0.8em;
}

footer {
  position: sticky;
  bottom: 0;
  display: flex;
  justify-content: flex-end;
  gap: 0.75rem;
  padding: 1rem 0;
  background: var(--page);
}

button {
  padding: 0.75rem 1.25rem;
  border: 1px solid var(--line);
  border-radius: 0.5rem;
  background: none;
  color: inherit;
  font: inherit;
  cursor: pointer;
}

.next {
  border-color: var(--accent);
  background: var(--accent);
  color: var(--page);
}

kbd {
  margin-left: 0.35rem;
  font: inherit;
  font-size: 0.75em;
  opacity: 0.7;
}

@media (pointer: coarse) {
  kbd {
    display: none;
  }

  button {
    flex: 1;
  }
}
</style>
