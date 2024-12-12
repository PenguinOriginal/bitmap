package logics

import (
	"fmt"
	"os"
)

func HandlePanic() {
	if r := recover(); r != nil {
		fmt.Fprintln(os.Stderr, "Invalid input:", r)
		os.Exit(1)
	}
}

