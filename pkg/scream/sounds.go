package scream

import (
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
)

type Screamer struct {
	RootDir string
}

func isSound(filename string) bool {
	allowedExtensions := []string{"mp3"}

	parts := strings.Split(filename, ".")
	ext := parts[len(parts)-1]

	return slices.Contains(allowedExtensions, ext)

}

func (s *Screamer) ListSounds() []string {
	entries, _ := os.ReadDir(s.RootDir)

	sounds := []string{}
	for _, e := range entries {
		name := e.Name()
		if isSound(name) {
			sounds = append(sounds, name)
		}
	}
	return sounds
}

func (s *Screamer) GetRandomSound() string {
	sounds := s.ListSounds()
	idx := rand.IntN(len(sounds))

	return filepath.Join(s.RootDir, sounds[idx])
}

func (s *Screamer) Scream() {
	filename := s.GetRandomSound()
	fmt.Printf("Playing: %s\n", filename)
	f, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	streamer, format, err := mp3.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	defer streamer.Close()

	speaker.Init(format.SampleRate, format.SampleRate.N(time.Second/10))

	done := make(chan bool)
	speaker.Play(beep.Seq(streamer, beep.Callback(func() {
		done <- true
	})))

	<-done
}

func NewPlayer(rootDir string) Screamer {
	return Screamer{RootDir: rootDir}
}
