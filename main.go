package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const version = "1.0.0"

func printJSON(v any) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println(string(b))
}

func main() {
	args := os.Args[1:]
	// accept --lang en|pt|es (interface/READMEs are trilingual; CLI is English)
	filtered := args[:0]
	for i := 0; i < len(args); i++ {
		if args[i] == "--lang" && i+1 < len(args) { i++; continue }
		filtered = append(filtered, args[i])
	}
	args = filtered
	if len(args) == 0 { args = []string{"demo"} }
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara1604 " + version)
	case "demo":
		printJSON(demoResult())
	case "balance":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "usage: ara1604 balance exemplo/equacao.json"); os.Exit(2) }
		data, err := os.ReadFile(args[1])
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		var in Input
		if err := json.Unmarshal(data, &in); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		out, err := analyze(in)
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		printJSON(out)
	case "grafico":
		svg := chartSVG()
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
		} else { fmt.Print(svg) }
	case "serve":
		if err := serve(); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | balance <file.json> | grafico [out.svg] | serve | --version")
		os.Exit(2)
	}
}
