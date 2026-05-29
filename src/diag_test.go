package main

import (
	"testing"

	htgotts "github.com/hegedustibor/htgo-tts"
	handlers "github.com/hegedustibor/htgo-tts/handlers"
	voices "github.com/hegedustibor/htgo-tts/voices"
)

func TestStockNative(t *testing.T) {
	s := htgotts.Speech{Folder: "audio", Language: voices.English, Handler: &handlers.Native{}}
	if err := s.Speak("Stock native handler test."); err != nil {
		t.Fatal(err)
	}
}
