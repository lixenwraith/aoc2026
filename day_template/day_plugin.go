package day_template

import (
	"fmt"

	"aoc2026/plugin"
)

const id = 0

func init() {
	if err := plugin.Register(id, Run); err != nil {
		panic(fmt.Errorf("failed to register plugin: %w", err))
	}
}

// ---

func Run(part int, input string) (output string, err error) {

	return "", nil
}
