package rewriter

import (
	"errors"
	"os"
	"sync"
	"time"
)

// ReWriter define a writer
type ReWriter struct {
	path     string   // filepath
	file     *os.File // FD
	mu       sync.Mutex
	lastOpen time.Time
}

// NewReopenWriter create a ReWriter instance
func NewReopenWriter(path string) (*ReWriter, error) {
	rw := &ReWriter{
		path: path,
	}

	// open the file first
	if err := rw.openFile(); err != nil {
		return nil, err
	}

	return rw, nil
}

func (w *ReWriter) openFile() error {
	file, err := os.OpenFile(w.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}

	w.file = file
	w.lastOpen = time.Now()
	return nil
}

// ReOpen close current FD and open it again
// For example, the FD after being processed by logrotate
func (w *ReWriter) ReOpen() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	return w.reopenWithoutLock()
}

func (w *ReWriter) reopenWithoutLock() error {
	if w.file != nil {
		if err := w.file.Close(); err != nil {
			w.file = nil
			return err
		}
	}

	return w.openFile()
}

// Write implement io.Writer
func (w *ReWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.file == nil {
		return 0, errors.New("file not open")
	}

	return w.file.Write(p)
}

func (w *ReWriter) Close() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.file != nil {
		return w.file.Close()
	}

	return nil
}

func (w *ReWriter) Path() string {
	return w.path
}

func (w *ReWriter) LastOpenTime() time.Time {
	return w.lastOpen
}
