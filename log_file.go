package klogx

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type LogFile struct {
	Name    string
	Content []byte
}

// GetFiles returns a list of log files.
func (l *Logger) GetFiles() ([]LogFile, error) {
	if l.filename == "" {
		return nil, fmt.Errorf("log filename is not set")
	}

	if l.isCompressed {
		return nil, fmt.Errorf("compressed logs are not supported")
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	dir := filepath.Dir(l.filename)
	name := filepath.Base(l.filename)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	files := make([]LogFile, 0, len(entries))

	for _, entry := range entries {
		if !entry.Type().IsRegular() {
			continue
		}

		if !isLogFile(entry.Name(), name) {
			continue
		}

		content, err := readLogFile(
			filepath.Join(dir, entry.Name()),
		)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}

		files = append(files, LogFile{
			Name:    entry.Name(),
			Content: content,
		})
	}

	// Sort the files by timestamp, with the oldest first.
	sort.Slice(files, func(i, j int) bool {
		if files[i].Name == name {
			return false
		}
		if files[j].Name == name {
			return true
		}

		return files[i].Name < files[j].Name
	})

	return files, nil
}

func isLogFile(name, filename string) bool {
	if name == filename {
		return true
	}

	ext := filepath.Ext(filename)
	prefix := strings.TrimSuffix(filename, ext) + "-"

	if !strings.HasPrefix(name, prefix) ||
		!strings.HasSuffix(name, ext) {
		return false
	}

	timestamp := strings.TrimSuffix(
		strings.TrimPrefix(name, prefix), ext,
	)

	_, err := time.Parse("2006-01-02T15-04-05.000", timestamp)
	return err == nil
}

func readLogFile(path string) ([]byte, error) {
	original, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}

	if !original.Mode().IsRegular() {
		return nil, fmt.Errorf("not a regular file: %s", path)
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return nil, err
	}

	if !os.SameFile(original, info) {
		return nil, fmt.Errorf("log file changed: %s", path)
	}

	content := make([]byte, info.Size())
	_, err = io.ReadFull(file, content)

	return content, err
}
