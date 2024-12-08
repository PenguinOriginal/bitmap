package logics

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func ReadFromStdin() ([]string, error) {
	defer HandlePanic()
	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) != 0 {
		return nil, fmt.Errorf("No input provided")
	}
	var inputs []string
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		return nil, fmt.Errorf("Error reading from stdin: %v", err)
	}
	if len(input) == 0 {
		return nil, fmt.Errorf("No input provided")
	}
	inputs = strings.Fields(string(input))
	if len(inputs) == 0 {
		return nil, fmt.Errorf("No valid input detected")
	}
	return inputs, nil
}
