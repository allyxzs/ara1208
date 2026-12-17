package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func main() {
	args := []string{}
	skip := false
	for _, a := range os.Args[1:] {
		if skip {
			skip = false
			continue
		}
		if a == "--lang" {
			skip = true
			continue
		}
		args = append(args, a)
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	printJSON := func(v any) {
		b, _ := json.MarshalIndent(v, "", "  ")
		fmt.Println(string(b))
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1208 1.0.0")
	case "demo":
		var in Input
		mustJSON([]byte(demoJSON), &in)
		res, _ := automate(in)
		res["input"] = in
		printJSON(res)
	case "automate":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1208 automate <messages.json>")
			os.Exit(2)
		}
		b, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		var in Input
		if err := json.Unmarshal(b, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		res, err := automate(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		printJSON(res)
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(graficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(2)
			}
		} else {
			fmt.Print(graficoSVG())
		}
	case "serve":
		fmt.Printf("ARA 1208 Customer Service Assistant at http://127.0.0.1:%d\n", port)
		if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
	default:
		fmt.Fprintln(os.Stderr, "unknown command:", cmd)
		os.Exit(2)
	}
}
