package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
)

// Linux evdev constants (see linux/input-event-codes.h).
const (
	evKey        = 0x01 // EV_KEY
	keyBackspace = 14
	keyEnter     = 28
	keySpace     = 57
	keyKPEnter   = 96
)

// inputEvent mirrors struct input_event on 64-bit Linux:
// struct timeval (two 64-bit words) + type + code + value = 24 bytes.
type inputEvent struct {
	Sec   int64
	Usec  int64
	Type  uint16
	Code  uint16
	Value int32
}

const inputEventSize = 24

// keyChars maps evdev key codes to the character they produce (lower case,
// no shift handling — case does not matter for speech).
var keyChars = map[uint16]rune{
	2: '1', 3: '2', 4: '3', 5: '4', 6: '5', 7: '6', 8: '7', 9: '8', 10: '9', 11: '0',
	16: 'q', 17: 'w', 18: 'e', 19: 'r', 20: 't', 21: 'y', 22: 'u', 23: 'i', 24: 'o', 25: 'p',
	30: 'a', 31: 's', 32: 'd', 33: 'f', 34: 'g', 35: 'h', 36: 'j', 37: 'k', 38: 'l',
	44: 'z', 45: 'x', 46: 'c', 47: 'v', 48: 'b', 49: 'n', 50: 'm',
	40: '\'', // apostrophe, e.g. "don't"
	12: '-',
}

// typedWords returns a channel that emits the word the user just finished
// typing each time they press space, regardless of which window has focus.
// It reads the kernel's evdev devices directly (no terminal focus needed),
// tracking typed characters into a buffer and flushing the buffer as a word
// on space.
func typedWords() (<-chan string, error) {
	devices, err := filepath.Glob("/dev/input/event*")
	if err != nil {
		return nil, err
	}

	// All device goroutines feed raw key codes into one channel so a single
	// owner goroutine can maintain the word buffer without locking.
	keys := make(chan uint16, 64)
	opened := 0
	for _, dev := range devices {
		f, err := os.Open(dev)
		if err != nil {
			// Skip devices we lack permission for or that vanished.
			continue
		}
		opened++
		go readKeys(f, keys)
	}
	if opened == 0 {
		return nil, os.ErrPermission
	}

	words := make(chan string)
	go buildWords(keys, words)
	return words, nil
}

// buildWords assembles typed characters into words, emitting the current
// word on each space press.
func buildWords(keys <-chan uint16, words chan<- string) {
	var buf []rune
	for code := range keys {
		switch code {
		case keySpace:
			if len(buf) > 0 {
				words <- string(buf)
				buf = buf[:0]
			}
		case keyEnter, keyKPEnter:
			buf = buf[:0]
		case keyBackspace:
			if len(buf) > 0 {
				buf = buf[:len(buf)-1]
			}
		default:
			if c, ok := keyChars[code]; ok {
				buf = append(buf, c)
			}
		}
	}
}

// readKeys reads input events from f and sends each key-down key code on
// keys. It closes f when reading stops.
func readKeys(f *os.File, keys chan<- uint16) {
	defer f.Close()

	buf := make([]byte, inputEventSize)
	for {
		if _, err := readFull(f, buf); err != nil {
			return
		}

		typ := binary.LittleEndian.Uint16(buf[16:18])
		code := binary.LittleEndian.Uint16(buf[18:20])
		value := int32(binary.LittleEndian.Uint32(buf[20:24]))

		// value 1 = key press (2 = autorepeat, 0 = release).
		if typ == evKey && value == 1 {
			keys <- code
		}
	}
}

// readFull reads exactly len(buf) bytes from f.
func readFull(f *os.File, buf []byte) (int, error) {
	total := 0
	for total < len(buf) {
		n, err := f.Read(buf[total:])
		if err != nil {
			return total, err
		}
		total += n
	}
	return total, nil
}
