package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/hajimehoshi/go-mp3"
)

// preRollPlayer plays MP3 files by decoding them to PCM and piping the samples
// to `paplay`, pinned to a specific sink. oto's ALSA path is unreliable on this
// PipeWire system (it intermittently fails to open the device or streams
// silence), whereas paplay talks to the Pulse server directly and honours -d.
//
// A short silence is prepended so the sink has time to wake before the actual
// audio starts; without it the first ~100-300ms of each utterance is clipped.
type preRollPlayer struct {
	// sink is the PipeWire/PulseAudio sink name to play through. Empty means
	// the default sink.
	sink string
}

const (
	preRollDuration = 250 * time.Millisecond
	channels        = 2 // go-mp3 always decodes to stereo
	bitDepth        = 2 // 16-bit samples
)

func (p *preRollPlayer) Play(fileName string) error {
	fileBytes, err := os.ReadFile(fileName)
	if err != nil {
		return err
	}

	dec, err := mp3.NewDecoder(bytes.NewReader(fileBytes))
	if err != nil {
		return err
	}
	sampleRate := dec.SampleRate()

	silenceBytes := sampleRate * channels * bitDepth * int(preRollDuration) / int(time.Second)
	stream := io.MultiReader(bytes.NewReader(make([]byte, silenceBytes)), dec)

	args := []string{
		"--raw",
		"--format=s16le",
		"--rate=" + strconv.Itoa(sampleRate),
		"--channels=" + strconv.Itoa(channels),
	}
	if p.sink != "" {
		args = append(args, "--device="+p.sink)
	}

	cmd := exec.Command("paplay", args...)
	cmd.Stdin = stream
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("paplay: %w", err)
	}
	return nil
}
