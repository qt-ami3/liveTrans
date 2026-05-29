package main

import (
	"fmt"
	"os"

	htgotts "github.com/hegedustibor/htgo-tts"
)

// speakerDescription is the default PipeWire sink to play through when the
// config does not override it.
const speakerDescription = "Tiger Lake-LP Smart Sound Technology Audio Controller Speaker"

const configPath = "config.ini"

func main() {
	cfg, err := loadConfig(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Printf("no %s found; using defaults (target=%s voice=%s url=%s)\n",
				configPath, cfg.Target, cfg.Voice, cfg.URL)
		} else {
			panic(err)
		}
	}

	sink, err := sinkNameByDescription(cfg.Speaker)
	if err != nil {
		panic(err)
	}

	player := &preRollPlayer{sink: sink}
	speech := htgotts.Speech{Folder: "audio", Language: cfg.Voice, Handler: player}
	tr := newTranslator(cfg)

	words, err := typedWords()
	if err != nil {
		panic(err)
	}

	fmt.Printf("Ready. Translating %s->%s, speaking %q on %q. Type anywhere, then SPACE. Ctrl+C to quit.\n",
		cfg.Source, cfg.Target, cfg.Voice, cfg.Speaker)
	for word := range words {
		translated, err := tr.Translate(word)
		if err != nil {
			fmt.Println("translate error:", err)
			continue
		}
		fmt.Printf("%q -> %q\n", word, translated)
		if err := speech.Speak(translated); err != nil {
			fmt.Println("playback error:", err)
		}
	}
}
