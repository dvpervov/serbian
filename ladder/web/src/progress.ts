import { reactive, watch } from 'vue'

interface Progress {
  done: number[]
  place: Record<number, number>
}

const KEY = 'ladder-progress'

const saved = localStorage.getItem(KEY)
export const progress = reactive<Progress>(saved ? JSON.parse(saved) : { done: [], place: {} })

watch(progress, (value) => localStorage.setItem(KEY, JSON.stringify(value)), { flush: 'sync' })

export function finish(n: number) {
  if (!progress.done.includes(n)) progress.done.push(n)
  delete progress.place[n]
}
