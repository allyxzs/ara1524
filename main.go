package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

const agentID = "ara1524"
const port = 15240

var disclaimers = map[string]string{
	"en": "Honest limits: a session organizer, not legal advice and not mediation itself. Family agreements — especially involving children, support or property — may need a qualified mediator, a lawyer and, in many cases, court approval to be valid. If there is violence or coercion, seek specialized help and local authorities first.",
	"pt": "Limites honestos: organizador de sessões, não é aconselhamento jurídico nem a própria mediação. Acordos familiares — especialmente envolvendo filhos, pensão ou bens — podem precisar de mediador qualificado, advogado e, em muitos casos, homologação judicial para valer. Se houver violência ou coerção, procure ajuda especializada e as autoridades locais primeiro.",
	"es": "Límites honestos: organizador de sesiones, no es asesoramiento jurídico ni la mediación en sí. Los acuerdos familiares — especialmente con hijos, manutención o bienes — pueden necesitar un mediador cualificado, un abogado y, en muchos casos, aprobación judicial para ser válidos. Si hay violencia o coerción, busca ayuda especializada y a las autoridades locales primero.",
}

func main() {
	args := []string{}
	lang := "en"
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "--lang" && i+1 < len(os.Args) {
			lang = os.Args[i+1]
			i++
		} else {
			args = append(args, os.Args[i])
		}
	}
	if _, ok := disclaimers[lang]; !ok {
		lang = "en"
	}
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println(agentID + " 1.0.0")
	case "demo":
		res, err := Analyze(DemoInput())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(res.JSON())
		fmt.Fprintln(os.Stderr, disclaimers[lang])
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: "+agentID+" plan <file.json>")
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var in Input
		if err := json.Unmarshal(data, &in); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		res, err := Analyze(in)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println(res.JSON())
	case "grafico":
		res, _ := Analyze(DemoInput())
		svg := GraficoSVG(res)
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(svg)
		}
	case "serve":
		fmt.Printf("ARA 1524 Family Mediation Planner at http://127.0.0.1:%d\n", port)
		if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", port), handler()); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "usage: "+agentID+" [demo|plan <file.json>|grafico [out.svg]|serve|--version] [--lang en|pt|es]")
		os.Exit(2)
	}
}
