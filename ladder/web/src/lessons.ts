export const LESSON_COUNT = 50

export interface Phrase {
  ru: string
  sr: string
}

export interface Step extends Phrase {
  new?: Phrase[]
}

export interface Lesson {
  text: Phrase
  ladder: Step[]
}

const pad = (n: number) => String(n).padStart(2, '0')

export async function loadLesson(n: number): Promise<Lesson> {
  const response = await fetch(`${import.meta.env.BASE_URL}lessons/${pad(n)}.json`)
  return response.json()
}

export const audioUrl = (n: number, step: number) =>
  `${import.meta.env.BASE_URL}audio/${pad(n)}/${pad(step + 1)}.mp3`
