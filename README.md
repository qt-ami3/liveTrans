# liveTrans

Live, type-anywhere word translation with spoken output, for Linux.

Type in **any** window. When you press the spacebar, liveTrans takes the word
you just finished, translates it with a local
[LibreTranslate](https://github.com/LibreTranslate/LibreTranslate) instance,
and speaks the translation aloud through a chosen audio output. For example,
with `source = en` and `target = nb`, typing `hello␣` says *"hei"* in
Norwegian.

## Contributing

If you have any feature requests or wanna contribute yourself, raise an issue or dm me @ discord; finallyachurger.

## How it works

1. **Global key capture** (`keyboard.go`) — reads the kernel's evdev devices
   (`/dev/input/event*`) directly, so it works regardless of which window has
   focus (no terminal needed). Typed characters are buffered into the current
   word; space flushes the word, backspace/enter edit it.
2. **Translation** (`translate.go`) — sends the word to a local LibreTranslate
   `POST /translate` and reads back `translatedText`.
3. **Speech** (`player.go`) — fetches TTS audio for the translated text via
   `htgo-tts`, decodes the MP3, and pipes PCM to `paplay`, pinned to a specific
   sink. (oto's ALSA path proved unreliable on PipeWire — it would
   intermittently fail to open the device or stream silence — so playback goes
   through `paplay` instead.)
4. **Output routing** (`audio.go`) — resolves a sink's friendly description
   (e.g. *"FiiO KA3 Pro"*) to its PipeWire/PulseAudio sink name for `paplay
   --device`.

## Requirements

- **Linux** with **PipeWire** or **PulseAudio** — `paplay` and `pactl` must be
  on `PATH` (from `pulseaudio-utils` / `pipewire-pulse`).
- **Go** (see `go.mod` for the version).
- **Read access to `/dev/input/event*`** — be a member of the `input` group:
  ```sh
  sudo usermod -aG input "$USER"   # then re-login
  ```
- **Python 3** — `run.sh` installs LibreTranslate into a venv on first run.
- **Internet** — `htgo-tts` fetches voice audio from Google's TTS endpoint
  (cached in `audio/`). LibreTranslate itself runs locally.

## Configuration — `config.ini`

```ini
url     = http://localhost:5000   # local LibreTranslate API
api_key =                          # only if your instance requires one
source  = en                       # LibreTranslate source code (or "auto")
target  = nb                       # LibreTranslate target code (Norwegian Bokmål)
voice   = no                       # htgo-tts/Google-TTS voice (falls back to target)
speaker = FiiO KA3 Pro             # output sink description (see `pactl list sinks`)
```

Note that LibreTranslate and Google-TTS use different codes for some languages
(Norwegian is `nb` for translation but `no` for the voice), which is why
`target` and `voice` are separate.

## Usage

```sh
./run.sh
```

`run.sh` will, reading settings from `config.ini`:

1. ensure LibreTranslate is installed (venv at `~/.venv/libretranslate`) and
   running, loading only the `source,target` language models;
2. `go build` the program;
3. launch it.

Then type a word in any application and press space to hear its translation.
Press `Ctrl+C` to quit. LibreTranslate keeps running for the next launch; stop
it with `pkill -f libretranslate`.

## Credits

This project is built on the work of others:

- **[LibreTranslate](https://github.com/LibreTranslate/LibreTranslate)** —
  self-hosted translation API (powered by
  [Argos Translate](https://github.com/argosopentech/argos-translate)).
- **[htgo-tts](https://github.com/hegedustibor/htgo-tts)** by Tibor Hegedűs —
  text-to-speech via the Google Translate TTS endpoint.
- **[go-mp3](https://github.com/hajimehoshi/go-mp3)** by Hajime Hoshi — pure-Go
  MP3 decoder.
- **[oto](https://github.com/hajimehoshi/oto)** by Hajime Hoshi — audio library
  pulled in by `htgo-tts` (this project plays through `paplay` instead).
- **[PipeWire](https://pipewire.org/)** / **[PulseAudio](https://www.freedesktop.org/wiki/Software/PulseAudio/)**
  — `paplay` / `pactl` for audio output and device routing.

Audio output and voice synthesis are subject to the terms of the respective
upstream services and projects.
