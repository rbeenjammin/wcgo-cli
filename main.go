package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const defaultTop = 10

type options struct {
	path string
	top  int
}

var errHelp = errors.New("help requested")

func parseTop(raw string) (int, error) {
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("invalid --top value %q", raw)
	}
	return n, nil
}

func parseArgs(args []string) (options, error) {
	opts := options{top: defaultTop}
	positional := make([]string, 0, 1)
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--help" || arg == "-h":
			return options{}, errHelp
		case arg == "--top" || arg == "-top":
			if i+1 >= len(args) {
				return options{}, errors.New("--top requires a value")
			}
			i++
			n, err := parseTop(args[i])
			if err != nil {
				return options{}, err
			}
			opts.top = n
		case strings.HasPrefix(arg, "--top="):
			n, err := parseTop(strings.TrimPrefix(arg, "--top="))
			if err != nil {
				return options{}, err
			}
			opts.top = n
		case strings.HasPrefix(arg, "-top="):
			n, err := parseTop(strings.TrimPrefix(arg, "-top="))
			if err != nil {
				return options{}, err
			}
			opts.top = n
		case strings.HasPrefix(arg, "-") && arg != "-":
			return options{}, fmt.Errorf("unknown flag %q", arg)
		default:
			positional = append(positional, arg)
		}
	}
	if len(positional) == 0 {
		return options{}, errors.New("missing input file")
	}
	if len(positional) > 1 {
		return options{}, errors.New("expected exactly one input file")
	}
	opts.path = positional[0]
	return opts, nil
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "usage: wcgo <file> [--top N]")
	fmt.Fprintln(w, "  --top N   number of words to print (default 10)")
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if err != nil {
		if errors.Is(err, errHelp) {
			printUsage(stdout)
			return 0
		}
		fmt.Fprintf(stderr, "wcgo: %v\n", err)
		printUsage(stderr)
		return 2
	}
	data, err := os.ReadFile(opts.path)
	if err != nil {
		fmt.Fprintf(stderr, "wcgo: %v\n", err)
		return 1
	}
	ranked := TopWords(CountWords(string(data)), opts.top)
	if len(ranked) == 0 {
		fmt.Fprintln(stdout, "no words found")
		return 0
	}
	for _, item := range ranked {
		fmt.Fprintf(stdout, "%7d  %s\n", item.Count, item.Word)
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
