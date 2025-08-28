package rewriter

import (
	"os"
	"testing"
	"time"
)

func TestNewReopenWriter(t *testing.T) {
	testFile := "test.log"
	defer os.Remove(testFile)

	rw, err := NewReopenWriter(testFile)
	if err != nil {
		t.Fatalf("Failed to create ReWriter: %v", err)
	}
	defer rw.Close()

	if rw.Path() != testFile {
		t.Errorf("Expected path %s, got %s", testFile, rw.Path())
	}
}

func TestWrite(t *testing.T) {
	testFile := "test_write.log"
	defer os.Remove(testFile)

	rw, err := NewReopenWriter(testFile)
	if err != nil {
		t.Fatalf("Failed to create ReWriter: %v", err)
	}
	defer rw.Close()

	data := []byte("test write")
	n, err := rw.Write(data)
	if err != nil {
		t.Errorf("Write failed: %v", err)
	}

	if n != len(data) {
		t.Errorf("Wrote %d bytes, expected %d", n, len(data))
	}
}

func TestReopen(t *testing.T) {
	testFile := "test_reopen.log"
	defer os.Remove(testFile)

	rw, err := NewReopenWriter(testFile)
	if err != nil {
		t.Fatalf("Failed to create ReWriter: %v", err)
	}
	defer rw.Close()

	firstOpen := rw.LastOpenTime()

	// 等待一小段时间，确保时间戳不同
	time.Sleep(10 * time.Millisecond)

	err = rw.ReOpen()
	if err != nil {
		t.Errorf("Reopen failed: %v", err)
	}

	secondOpen := rw.LastOpenTime()
	if !secondOpen.After(firstOpen) {
		t.Error("Reopen did not update last open time")
	}
}
