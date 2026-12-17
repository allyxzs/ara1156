package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1156 — Children's Guide (demo, 2026-12-17)",
		"pt": "ARA 1156 — Guia de Crianças (demo, 2026-12-17)",
		"es": "ARA 1156 — Guía de Niños (demo, 2026-12-17)",
	}
	fmt.Println(titles[lang])
	for _, a := range s.Answers {
		fmt.Printf("%d. [%s · %d %s · %s %d/5] %s\n", a.Prioridade,
			text(lang, "theme_"+a.Tema), a.IdadeMeses, text(lang, "months"),
			text(lang, "urgencyword"), a.Urgencia, text(lang, a.GuidanceKey))
	}
	fmt.Printf("%s: %d · %s: %d\n", text(lang, "questions"), s.Count, text(lang, "urgent"), s.UrgentCount)
	fmt.Println(text(lang, "limits"))
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" || args[i+1] == "en" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1156 1.0.0")
	case "demo":
		s, err := Guide(DemoQuestions())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "guide", "guia":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1156 guide exemplo/perguntas.json [--lang en|pt|es]")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req guideRequest
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Guide(req.Perguntas)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG(DemoQuestions())), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | guide <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
