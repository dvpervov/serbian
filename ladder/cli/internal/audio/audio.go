package audio

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Player struct {
	dir     string
	current *exec.Cmd
}

// For lessons/01.json the audio is in audio/01/01.mp3, audio/01/02.mp3, ...
func ForLesson(path string) *Player {
	name := strings.TrimSuffix(filepath.Base(path), ".json")
	return &Player{dir: filepath.Join(filepath.Dir(path), "..", "audio", name)}
}

func (p *Player) file(step int) string {
	return filepath.Join(p.dir, fmt.Sprintf("%02d.mp3", step+1))
}

func (p *Player) Has(step int) bool {
	_, err := os.Stat(p.file(step))
	return err == nil
}

func (p *Player) Play(step int) {
	p.Stop()
	if !p.Has(step) {
		return
	}
	cmd := exec.Command("ffplay", "-nodisp", "-autoexit", "-loglevel", "quiet", p.file(step))
	if cmd.Start() != nil {
		return
	}
	p.current = cmd
	go cmd.Wait()
}

func (p *Player) Stop() {
	if p.current != nil {
		p.current.Process.Kill()
		p.current = nil
	}
}
