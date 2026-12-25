# /// script
# dependencies = ["edge-tts"]
# ///
"""Озвучивает уроки: uv run audio.py web/public/lessons/02.json [web/public/lessons/03.json ...]"""

import asyncio
import json
import sys
from pathlib import Path

import edge_tts

VOICE = "sr-RS-NicholasNeural"
DIGRAPHS = {"dž": "џ", "lj": "љ", "nj": "њ", "Dž": "Џ", "Lj": "Љ", "Nj": "Њ"}
LETTERS = dict(zip("abvgdđežzijklmnoprstćufhcčš", "абвгдђежзијклмнопрстћуфхцчш"))
LETTERS |= {latin.upper(): cyrillic.upper() for latin, cyrillic in LETTERS.items()}


# The voice reads Latin-script Serbian as gibberish.
def to_cyrillic(text):
    for latin, cyrillic in DIGRAPHS.items():
        text = text.replace(latin, cyrillic)
    return "".join(LETTERS.get(c, c) for c in text)


async def say(limit, text, path):
    async with limit:
        for attempt in range(4):
            try:
                await edge_tts.Communicate(to_cyrillic(text), VOICE).save(str(path))
                return
            except Exception:
                if attempt == 3:
                    raise
                await asyncio.sleep(2**attempt)


async def main(lessons):
    limit = asyncio.Semaphore(8)
    jobs = []
    for lesson in map(Path, lessons):
        content = json.loads(lesson.read_text(encoding="utf-8"))
        out = lesson.resolve().parent.parent / "audio" / lesson.stem
        out.mkdir(parents=True, exist_ok=True)
        texts = [step["sr"] for step in content["ladder"]] + [content["text"]["sr"]]
        jobs += [say(limit, text, out / f"{i:02d}.mp3") for i, text in enumerate(texts, 1)]
    await asyncio.gather(*jobs)


asyncio.run(main(sys.argv[1:]))
