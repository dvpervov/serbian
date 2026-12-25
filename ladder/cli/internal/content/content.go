package content

import (
	"encoding/json"
	"fmt"
	"os"
)

type Phrase struct {
	RU string `json:"ru"`
	SR string `json:"sr"`
}

type Step struct {
	New []Phrase `json:"new"`
	Phrase
}

type Lesson struct {
	Text   Phrase `json:"text"`
	Ladder []Step `json:"ladder"`
}

func Load(path string) (Lesson, error) {
	var lesson Lesson
	data, err := os.ReadFile(path)
	if err != nil {
		return lesson, err
	}
	if err := json.Unmarshal(data, &lesson); err != nil {
		return lesson, fmt.Errorf("parse %s: %w", path, err)
	}
	if len(lesson.Ladder) == 0 {
		return lesson, fmt.Errorf("%s: empty ladder", path)
	}
	return lesson, nil
}
