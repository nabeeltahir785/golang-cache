package persistence

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
)

type AOF struct {
	mu       sync.Mutex
	file     *os.File
	writer   *bufio.Writer
	filePath string
	enabled  bool
}

func NewAOF(filePath string, enabled bool) (*AOF, error) {
	aof := &AOF{
		filePath: filePath,
		enabled:  enabled,
	}

	if !enabled {
		return aof, nil
	}

	file, err := os.OpenFile(filePath, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0644)
	if err != nil {
		return nil, fmt.Errorf("opening AOF file %s: %w", filePath, err)
	}

	aof.file = file
	aof.writer = bufio.NewWriterSize(file, 64*1024)

	log.Printf("[aof] persistence enabled, file: %s", filePath)
	return aof, nil
}

func (a *AOF) LogCommand(args []string) {
	if !a.enabled || a.writer == nil {
		return
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	fmt.Fprintf(a.writer, "*%d\r\n", len(args))
	for _, arg := range args {
		fmt.Fprintf(a.writer, "$%d\r\n%s\r\n", len(arg), arg)
	}

	a.writer.Flush()
}

func (a *AOF) Sync() error {
	if !a.enabled || a.file == nil {
		return nil
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if err := a.writer.Flush(); err != nil {
		return fmt.Errorf("flushing AOF buffer: %w", err)
	}
	return a.file.Sync()
}

func (a *AOF) Close() error {
	if !a.enabled || a.file == nil {
		return nil
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if err := a.writer.Flush(); err != nil {
		return err
	}
	return a.file.Close()
}

func (a *AOF) ReadAll() ([][]string, error) {
	if !a.enabled {
		return nil, nil
	}

	file, err := os.Open(a.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("opening AOF for replay: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	var commands [][]string

	for scanner.Scan() {
		line := scanner.Text()

		if !strings.HasPrefix(line, "*") {
			continue
		}

		argCount, err := strconv.Atoi(line[1:])
		if err != nil || argCount <= 0 {
			continue
		}

		args := make([]string, 0, argCount)
		for i := 0; i < argCount; i++ {
			if !scanner.Scan() {
				break
			}
			lengthLine := scanner.Text()
			if !strings.HasPrefix(lengthLine, "$") {
				break
			}

			expectedLength, err := strconv.Atoi(lengthLine[1:])
			if err != nil || expectedLength < 0 {
				break
			}

			if !scanner.Scan() {
				break
			}
			arg := scanner.Text()
			_ = expectedLength
			args = append(args, arg)
		}

		if len(args) == argCount {
			commands = append(commands, args)
		}
	}

	if err := scanner.Err(); err != nil {
		return commands, fmt.Errorf("scanning AOF file: %w", err)
	}

	log.Printf("[aof] replayed %d commands from %s", len(commands), a.filePath)
	return commands, nil
}

func (a *AOF) IsEnabled() bool {
	return a.enabled
}

func (a *AOF) FilePath() string {
	return a.filePath
}
