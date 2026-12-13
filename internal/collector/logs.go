package collector

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/CR1MS0N-Operator/nightforge/internal/collector/model"
)

// logsDir is the directory containing automation log files.
var logsDir = func() string {
	if dir := os.Getenv("NIGHTFORGE_LOG_DIR"); dir != "" {
		return dir
	}
	return filepath.Join(os.Getenv("HOME"), "local-dashboard", "logs")
}()

// GetLogFiles returns all .log files found in the logs directory.
func GetLogFiles() ([]model.LogFile, error) {
	entries, err := os.ReadDir(logsDir)
	if err != nil {
		return nil, err
	}

	var files []model.LogFile
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".log") {
			continue
		}
		info, err := e.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		files = append(files, model.LogFile{
			Name: e.Name(),
			Path: filepath.Join(logsDir, e.Name()),
		})
	}
	return files, nil
}

// GetLogLines reads the last maxLines lines from filePath.
// Returns a string slice with the lines (newest last).
func GetLogLines(filePath string, maxLines int) ([]string, error) {
	if maxLines <= 0 {
		return []string{}, nil
	}

	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}

	var lines []string
	if err := scanLogFileTail(f, info.Size(), func(line string) bool {
		lines = append(lines, line)
		return len(lines) < maxLines
	}); err != nil {
		return nil, err
	}

	for i, j := 0, len(lines)-1; i < j; i, j = i+1, j-1 {
		lines[i], lines[j] = lines[j], lines[i]
	}
	return lines, nil
}

const backwardScanChunkSize = 64 * 1024

// maxLogScanBytes bounds the memory and CPU one log request can consume. A
// newline-free or otherwise hostile multi-gigabyte log must not let a local
// browser turn a dashboard GET into unbounded harnessd work.
const maxLogScanBytes int64 = 4 * 1024 * 1024

func scanLogFileTail(f *os.File, size int64, yield func(string) bool) error {
	if size > maxLogScanBytes {
		start := size - maxLogScanBytes
		return scanLinesBackward(io.NewSectionReader(f, start, maxLogScanBytes), maxLogScanBytes, yield)
	}
	return scanLinesBackward(f, size, yield)
}

// scanLinesBackward yields logical lines from r in reverse order. The yield
// callback stops the scan by returning false. Lines follow bufio.ScanLines
// semantics: end-of-line bytes are omitted and a trailing carriage return is
// stripped.
func scanLinesBackward(r io.ReaderAt, size int64, yield func(string) bool) error {
	if size == 0 {
		return nil
	}

	last := []byte{0}
	if _, err := r.ReadAt(last, size-1); err != nil {
		return err
	}
	skipFirstEmpty := last[0] == '\n'

	var parts [][]byte
	startsWithNewline := false
	stopped := false

	for pos := size; pos > 0 && !stopped; {
		n := int64(backwardScanChunkSize)
		if pos < n {
			n = pos
		}
		start := pos - n
		buf := make([]byte, n)
		if _, err := r.ReadAt(buf, start); err != nil {
			return err
		}

		lineEnd := len(buf)
		for i := len(buf) - 1; i >= 0; i-- {
			if buf[i] != '\n' {
				continue
			}

			line := joinBackwardLine(buf[i+1:lineEnd], parts)
			if skipFirstEmpty && line == "" {
				skipFirstEmpty = false
			} else if !yield(line) {
				stopped = true
			}
			if start+int64(i) == 0 {
				startsWithNewline = true
			}
			lineEnd = i
			parts = parts[:0]
			if stopped {
				break
			}
		}
		if stopped {
			break
		}

		if lineEnd > 0 {
			parts = append(parts, buf[:lineEnd])
		}
		pos = start
	}

	if stopped {
		return nil
	}
	if len(parts) > 0 || startsWithNewline {
		yield(joinBackwardLine(nil, parts))
	}
	return nil
}

func joinBackwardLine(first []byte, parts [][]byte) string {
	total := len(first)
	for _, part := range parts {
		total += len(part)
	}

	var out bytes.Buffer
	out.Grow(total)
	out.Write(first)
	for i := len(parts) - 1; i >= 0; i-- {
		out.Write(parts[i])
	}
	return strings.TrimSuffix(out.String(), "\r")
}
