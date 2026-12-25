<script setup lang="ts">
import { ref } from 'vue'
import LessonList from './LessonList.vue'
import LessonView from './LessonView.vue'
import { LESSON_COUNT } from './lessons'

const fromHash = () => {
  const n = Number(location.hash.slice(2))
  return Number.isInteger(n) && n >= 1 && n <= LESSON_COUNT ? n : null
}

const lesson = ref(fromHash())
addEventListener('hashchange', () => (lesson.value = fromHash()))
</script>

<template>
  <LessonView v-if="lesson" :key="lesson" :n="lesson" />
  <LessonList v-else />
</template>
