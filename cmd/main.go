package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	_ "aoc2026/day1"
	_ "aoc2026/day2"
	"aoc2026/plugin"
)

const dataDirectory = "./inputs"

func main() {
	dayFlag := flag.Int("day", -1, "day (1-12)")
	partFlag := flag.Int("part", -1, "part (0=test, 1=part1, 2=part2)")
	flag.Parse()

	var day, part int
	if *dayFlag != -1 || *partFlag != -1 {
		if *dayFlag == -1 || *partFlag == -1 {
			panic(fmt.Errorf("both -day and -part flags must be provided"))
		}
		day = *dayFlag
		part = *partFlag
	} else {
		s := bufio.NewScanner(os.Stdin)

		fmt.Printf("Enter day (1-12) and part (0=test,1=part1,2=part2) - <day> <part> : ")
		ok := s.Scan()
		if !ok {
			panic(fmt.Errorf("could not read stdin"))
		}

		args := strings.Split(strings.TrimSpace(s.Text()), " ")
		var err error
		if len(args) == 2 {
			if day, err = strconv.Atoi(args[0]); err != nil {
				panic(fmt.Errorf("bad day format: %s", red(err.Error())))
			}
			if part, err = strconv.Atoi(args[1]); err != nil {
				panic(fmt.Errorf("bad part format: %s", red(err.Error())))
			}
		} else {
			panic(fmt.Errorf("need 2 args, got (%s): %v", red(strconv.Itoa(len(args))), args))
		}
	}

	run, ok := plugin.GetFactory(day)
	if !ok {
		panic(fmt.Errorf("plugin not found, id: %s", red(strconv.Itoa(day))))
	}

	genFilename := func(day, part int) string {
		return fmt.Sprintf("%s/%d-%d.txt", dataDirectory, day, part)
	}
	filename := genFilename(day, part)
	// some (or all?) days have the same input for part 1 & 2
	if !fileExists(filename) && part == 2 {
		fmt.Println("Input file for part 2 doesn't exist, falling back to part 1 input file.")
		filename = genFilename(day, 1)
	}
	buf, err := os.ReadFile(filename)
	if err != nil {
		panic(fmt.Errorf("error reading input file: %s", red(err.Error())))
	}

	tStart := time.Now()
	output, err := run(part, string(buf))
	tEnd := time.Now()
	if err != nil {
		panic(fmt.Errorf("error running plugin: %s", red(err.Error())))
	}

	fmt.Printf("Duration: %s\n", yellow(tEnd.Sub(tStart).String()))
	fmt.Println("Output: ", green(output))
}

func red(s string) string {
	return fmt.Sprintf("\x1b[31m %v \x1b[0m", s)
}

func green(s string) string {
	return fmt.Sprintf("\x1b[32m %v \x1b[0m", s)
}

func yellow(s string) string {
	return fmt.Sprintf("\x1b[33m %v \x1b[0m", s)
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}
