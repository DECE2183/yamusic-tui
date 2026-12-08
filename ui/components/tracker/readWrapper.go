package tracker

import (
	"io"
	"sync/atomic"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	mp3 "github.com/dece2183/go-stream-mp3"
	"github.com/dece2183/yamusic-tui/log"
	"github.com/dece2183/yamusic-tui/stream"
)

const (
	_PROGRESS_UPDATE_PERIOD = 850 * time.Millisecond
	// how many tracks in a row may fail to decode before playback stops
	_MAX_DECODER_FAILS = 3
)

type readWrapper struct {
	program        *tea.Program
	decoder        *mp3.Decoder
	trackBuffer    *stream.BufferedStream
	trackBuffered  bool
	trackDone      bool
	repeatOne      atomic.Bool
	lastUpdateTime time.Time
	decoderFails   int
}

func (w *readWrapper) NewReader(reader *stream.BufferedStream) {
	var err error

	w.trackBuffered = false
	w.trackDone = false
	w.trackBuffer = reader
	w.decoder, err = mp3.NewDecoder(w.trackBuffer)
	if err != nil {
		log.Print(log.LVL_ERROR, "failed to create mp3 decoder: %s", err)
		w.decoder = nil
		w.decoderFails++
		if w.decoderFails >= _MAX_DECODER_FAILS {
			log.Print(log.LVL_ERROR, "%d tracks in a row failed to decode, stopping", w.decoderFails)
			w.decoderFails = 0
			go w.program.Send(STOP)
		} else {
			go w.program.Send(NEXT)
		}
		return
	}

	w.decoderFails = 0

	w.lastUpdateTime = time.Now()
}

func (w *readWrapper) Close() {
	if w.decoder != nil {
		w.decoder.Seek(0, io.SeekStart)
	}

	if w.trackBuffer != nil {
		w.trackBuffer.Close()
	}
}

func (w *readWrapper) Read(dest []byte) (n int, err error) {
	if w.trackBuffer == nil || w.decoder == nil {
		err = io.EOF
		return
	}

	n, err = w.decoder.Read(dest)
	if err != nil && err != io.EOF {
		if w.trackBuffer.Error() != nil {
			err = w.trackBuffer.Error()
			log.Print(log.LVL_ERROR, "buffering error: %s", err)
			go w.program.Send(STOP)
			return
		}
		// bypass mp3 decoding error after rewinding
		log.Print(log.LVL_WARNIGN, "mp3 decoding error: %s", err)
		err = nil
	}

	if w.trackBuffer.IsBuffered() && !w.trackBuffered {
		w.trackBuffered = true
		go w.program.Send(BUFFERING_COMPLETE)
	}

	if w.trackBuffer.IsDone() && !w.trackDone {
		w.trackDone = true
		w.decoder.Seek(0, io.SeekStart)
		if w.repeatOne.Load() {
			// Seeking the buffered stream resets its read position and done state.
			// Keep the buffer open so the current track can be decoded again.
			w.trackDone = false
		} else {
			w.trackBuffer.Close()
			go w.program.Send(NEXT)
		}
	} else if !w.trackDone && time.Since(w.lastUpdateTime) > _PROGRESS_UPDATE_PERIOD {
		w.lastUpdateTime = time.Now()
		fraction := ProgressControl(w.trackBuffer.Progress())
		go w.program.Send(fraction)
	}

	return
}

func (w *readWrapper) Seek(offset int64, whence int) (int64, error) {
	w.lastUpdateTime = time.Now()
	if w.decoder == nil {
		return 0, io.EOF
	}
	return w.decoder.Seek(offset, whence)
}

func (w *readWrapper) Length() int64 {
	return w.trackBuffer.Length()
}

func (w *readWrapper) Progress() float64 {
	return w.trackBuffer.Progress()
}
