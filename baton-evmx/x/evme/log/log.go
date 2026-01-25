package log

import (
	"fmt"
	"os"
)

func LogLn(f string, args ...interface{}) {
	s := fmt.Sprintf(f+"\n", args...)
	_ = appendLine("x.txt", s)
}

// AppendLineToFile appends a line to a file, creating the file if it does not exist.
func appendLine(filename, line string) error {
	// Open the file in append mode. If it doesn't exist, create it with permissions 0644.
	f, err := os.OpenFile(filename, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer f.Close()

	// Write the line to the file with a newline character at the end.
	if _, err := f.WriteString(line + "\n"); err != nil {
		return fmt.Errorf("failed to write to file: %w", err)
	}

	return nil
}
