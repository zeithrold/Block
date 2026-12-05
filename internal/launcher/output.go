package launcher

import (
	"bytes"
	"io"
	"sync"
)

type redactingWriter struct {
	lock    *sync.Mutex
	out     io.Writer
	token   []byte
	pending []byte
}

func (w *redactingWriter) Write(data []byte) (int, error) {
	w.lock.Lock()
	defer w.lock.Unlock()
	if len(w.token) == 0 {
		return w.out.Write(data)
	}
	size := len(data)
	data = append(w.pending, data...)
	w.pending = w.pending[:0]
	for {
		i := bytes.Index(data, w.token)
		if i < 0 {
			break
		}
		if _, err := w.out.Write(data[:i]); err != nil {
			return 0, err
		}
		if _, err := io.WriteString(w.out, "[redacted]"); err != nil {
			return 0, err
		}
		data = data[i+len(w.token):]
	}
	tail := min(len(data), len(w.token)-1)
	for tail > 0 && !bytes.HasSuffix(data, w.token[:tail]) {
		tail--
	}
	if _, err := w.out.Write(data[:len(data)-tail]); err != nil {
		return 0, err
	}
	w.pending = append(w.pending, data[len(data)-tail:]...)
	return size, nil
}

func (w *redactingWriter) flush() error {
	_, err := w.out.Write(w.pending)
	return err
}
