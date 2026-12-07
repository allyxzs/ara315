// Command ara315: a agente matemática da ARA em Go.
//
// Modos de uso:
//
//	ara315                       abre o chat interativo (REPL)
//	ara315 "2*(3+4)^2"           calcula uma expressão e sai
//	ara315 --serve              sobe a API HTTP em :8080
//	ara315 --serve --port 9000  sobe a API em outra porta
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/allyxzs/ara315/internal/agent"
	"github.com/allyxzs/ara315/internal/calc"
)

const banner = `
 █████╗ ██████╗  █████╗     ██████╗  ██╗███████╗
██╔══██╗██╔══██╗██╔══██╗    ╚════██╗███║██╔════╝
███████║██████╔╝███████║     █████╔╝╚██║███████╗
██╔══██║██╔══██╗██╔══██║    ╚═══██╗ ██║╚════██║
██║  ██║██║  ██║██║  ██║    ██████╔╝ ██║███████║
╚═╝  ╚═╝╚═╝  ╚═╝╚═╝  ╚═╝    ╚═════╝  ╚═╝╚══════╝
  Agente matemática em Go — expressões, equações,
  derivadas, integrais, matrizes e estatística.
`

func main() {
	serve := flag.Bool("serve", false, "sobe a API HTTP")
	port := flag.Int("port", 8080, "porta da API HTTP")
	flag.Parse()

	if *serve {
		runServer(*port)
		return
	}

	// Um único argumento: calcula e sai (útil para scripts).
	if flag.NArg() == 1 {
		fmt.Println(agent.Handle(flag.Arg(0)))
		return
	}

	fmt.Print(banner)
	fmt.Println("\nDigite \"ajuda\" para ver tudo que eu sei fazer, ou \"sair\" para encerrar.")
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\nara315 › ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if strings.EqualFold(line, "sair") || strings.EqualFold(line, "exit") {
			fmt.Println(agent.Handle("sair"))
			break
		}
		if out := agent.Handle(line); out != "" {
			fmt.Println(out)
		}
	}
}

// ---------------------------------------------------------------------------
// API HTTP
// ---------------------------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func runServer(port int) {
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"agente": "ARA 315",
			"versao": "1.0.0",
			"rotas": []string{
				"GET /calcular?expr=2*(3+4)^2",
				"GET /resolver?eq=2x+3=7",
				"GET /derivada?expr=x^2&x=3",
				"GET /integral?expr=x^2&a=0&b=3",
				"GET /estatistica?valores=2,4,4,5,7,9",
				"GET /primos?n=50",
				"GET /fib?n=10",
			},
		})
	})

	mux.HandleFunc("/calcular", func(w http.ResponseWriter, r *http.Request) {
		expr := r.URL.Query().Get("expr")
		if expr == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"erro": "informe ?expr="})
			return
		}
		v, err := calc.Eval(expr)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"expressao": expr, "resultado": v})
	})

	mux.HandleFunc("/resolver", func(w http.ResponseWriter, r *http.Request) {
		eq := r.URL.Query().Get("eq")
		if eq == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"erro": "informe ?eq="})
			return
		}
		x, err := calc.SolveEquation(eq, 1)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"equacao": eq, "x": x})
	})

	mux.HandleFunc("/derivada", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		expr, x := q.Get("expr"), q.Get("x")
		if expr == "" || x == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"erro": "informe ?expr= e ?x="})
			return
		}
		var xv float64
		if _, err := fmt.Sscanf(x, "%g", &xv); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"erro": "x inválido"})
			return
		}
		d, err := calc.Derivative(func(v float64) (float64, error) { return calc.EvalAt(expr, v) }, xv)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"expressao": expr, "x": xv, "derivada": d})
	})

	mux.HandleFunc("/integral", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		expr := q.Get("expr")
		var a, b float64
		if _, err := fmt.Sscanf(q.Get("a"), "%g", &a); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"erro": "a inválido"})
			return
		}
		if _, err := fmt.Sscanf(q.Get("b"), "%g", &b); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"erro": "b inválido"})
			return
		}
		area, err := calc.Integral(func(v float64) (float64, error) { return calc.EvalAt(expr, v) }, a, b)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"expressao": expr, "a": a, "b": b, "integral": area})
	})

	mux.HandleFunc("/estatistica", func(w http.ResponseWriter, r *http.Request) {
		raw := strings.Split(r.URL.Query().Get("valores"), ",")
		xs := make([]float64, 0, len(raw))
		for _, s := range raw {
			var v float64
			if _, err := fmt.Sscanf(strings.TrimSpace(s), "%g", &v); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"erro": "valores inválidos"})
				return
			}
			xs = append(xs, v)
		}
		mean, _ := calc.Mean(xs)
		median, _ := calc.Median(xs)
		modes, _ := calc.Mode(xs)
		sd, _ := calc.StdDev(xs)
		writeJSON(w, http.StatusOK, map[string]any{
			"valores": xs, "media": mean, "mediana": median, "moda": modes, "desvio_padrao": sd,
		})
	})

	mux.HandleFunc("/primos", func(w http.ResponseWriter, r *http.Request) {
		var n int
		if _, err := fmt.Sscanf(r.URL.Query().Get("n"), "%d", &n); err != nil || n < 2 || n > 100000 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"erro": "informe ?n= entre 2 e 100000"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ate": n, "primos": calc.PrimesUpTo(n)})
	})

	mux.HandleFunc("/fib", func(w http.ResponseWriter, r *http.Request) {
		var n int64
		if _, err := fmt.Sscanf(r.URL.Query().Get("n"), "%d", &n); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"erro": "informe ?n="})
			return
		}
		f, err := calc.Fib(n)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"n": n, "fibonacci": f})
	})

	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("🤖 ARA 315 ouvindo em http://localhost%s\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		fmt.Fprintln(os.Stderr, "erro no servidor:", err)
		os.Exit(1)
	}
}
