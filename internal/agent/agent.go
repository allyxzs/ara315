// Package agent é a interface de conversa da ARA 315: ela entende
// comandos em português e responde com o resultado do cálculo,
// explicando o que foi feito — como uma agente, não uma calculadora fria.
package agent

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/allyxzs/ara315/internal/calc"
)

// Handle recebe uma linha digitada pela usuária e devolve a resposta.
func Handle(line string) string {
	line = strings.TrimSpace(line)
	if line == "" {
		return ""
	}
	low := strings.ToLower(line)

	switch {
	case low == "ajuda" || low == "help" || low == "?":
		return helpText()
	case low == "sair" || low == "exit" || low == "quit":
		return "👋 Até mais! A ARA 315 fica por aqui — quando precisar de matemática, é só chamar."
	case low == "sobre":
		return "🤖 ARA 315 — agente matemática em Go.\n" +
			"Eu calculo expressões, resolvo equações, derivo, integro, opero matrizes,\n" +
			"faço estatística e brinco com teoria dos números. Digite \"ajuda\" para ver tudo."
	}

	// Comandos com prefixo explícito.
	for _, p := range []struct {
		prefix string
		fn     func(string) string
	}{
		{"resolver ", cmdSolve},
		{"resolva ", cmdSolve},
		{"derivada ", cmdDerivative},
		{"integral ", cmdIntegral},
		{"matriz ", cmdMatrix},
		{"sistema ", cmdLinearSystem},
		{"media ", cmdMean},
		{"média ", cmdMean},
		{"mediana ", cmdMedian},
		{"moda ", cmdMode},
		{"desvio ", cmdStdDev},
		{"variancia ", cmdVariance},
		{"variância ", cmdVariance},
		{"primos ", cmdPrimes},
		{"primo ", cmdIsPrime},
		{"fib ", cmdFib},
		{"fibonacci ", cmdFib},
		{"fatorial ", cmdFactorial},
		{"mdc ", cmdGCD},
		{"mmc ", cmdLCM},
	} {
		if strings.HasPrefix(low, p.prefix) {
			return p.fn(strings.TrimSpace(line[len(p.prefix):]))
		}
	}

	// Sem prefixo: tenta avaliar como expressão.
	if v, err := calc.Eval(line); err == nil {
		return fmt.Sprintf("🧮 %s = %s", line, formatNum(v))
	}
	return "🤔 Não entendi. Tente uma expressão como \"2*(3+4)^2\" ou digite \"ajuda\"."
}

func helpText() string {
	return `📖 O que a ARA 315 sabe fazer:

  🧮 Expressões:   2*(3+4)^2 · sin(pi/2) · sqrt(144) · log(1000)
                   funções: sin cos tan asin acos atan sinh cosh tanh
                            log ln sqrt abs exp · constantes pi e
  🧩 Equações:     resolver 2x+3=7 · resolver x^2-4=0
  📈 Derivada:     derivada x^2 em 3
  📊 Integral:     integral x^2 de 0 ate 3
  🔢 Matrizes:     matriz det [[1,2],[3,4]]
                   matriz inv [[1,2],[3,4]]
                   matriz transp [[1,2],[3,4]]
                   matriz soma [[1,2],[3,4]] + [[5,6],[7,8]]
                   matriz mult [[1,2],[3,4]] * [[5,6],[7,8]]
  🧮 Sistema:      sistema [[2,1],[1,3]] = [5,10]
  📉 Estatística:  media 2 4 4 5 7 9 · mediana 1 2 3 4 · moda 1 2 2 3
                   desvio 2 4 4 4 5 5 7 9 · variancia 2 4 4 4 5 5 7 9
  🔍 Números:      primos 50 · primo 97 · fib 10 · fatorial 5
                   mdc 48 18 · mmc 4 6

  💡 Dica: rode com --serve e use a API em http://localhost:8080
  🚪 sair — encerra a conversa`
}

func formatNum(v float64) string {
	return strconv.FormatFloat(v, 'g', 12, 64)
}

func parseFloats(s string) ([]float64, error) {
	parts := strings.Fields(s)
	out := make([]float64, 0, len(parts))
	for _, p := range parts {
		v, err := strconv.ParseFloat(strings.ReplaceAll(p, ",", "."), 64)
		if err != nil {
			return nil, fmt.Errorf("%q não é um número", p)
		}
		out = append(out, v)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("nenhum número informado")
	}
	return out, nil
}

func cmdSolve(arg string) string {
	x, err := calc.SolveEquation(arg, 1)
	if err != nil {
		// tenta outro chute antes de desistir
		x, err = calc.SolveEquation(arg, -1)
		if err != nil {
			return "❌ Não consegui resolver: " + err.Error()
		}
	}
	return fmt.Sprintf("✅ %s  →  x = %s", arg, formatNum(x))
}

var derivRe = regexp.MustCompile(`^(.+?)\s+em\s+(-?[\d.,]+)$`)

func cmdDerivative(arg string) string {
	m := derivRe.FindStringSubmatch(arg)
	if m == nil {
		return "❌ Use: derivada <expressão em x> em <ponto> — ex.: derivada x^2 em 3"
	}
	expr := m[1]
	x, _ := strconv.ParseFloat(strings.ReplaceAll(m[2], ",", "."), 64)
	d, err := calc.Derivative(func(v float64) (float64, error) { return calc.EvalAt(expr, v) }, x)
	if err != nil {
		return "❌ " + err.Error()
	}
	return fmt.Sprintf("📈 d/dx(%s) em x = %s  →  %s", expr, formatNum(x), formatNum(d))
}

var integralRe = regexp.MustCompile(`^(.+?)\s+de\s+(-?[\d.,]+)\s+at[eé]\s+(-?[\d.,]+)$`)

func cmdIntegral(arg string) string {
	m := integralRe.FindStringSubmatch(arg)
	if m == nil {
		return "❌ Use: integral <expressão em x> de <a> ate <b> — ex.: integral x^2 de 0 ate 3"
	}
	expr := m[1]
	a, _ := strconv.ParseFloat(strings.ReplaceAll(m[2], ",", "."), 64)
	b, _ := strconv.ParseFloat(strings.ReplaceAll(m[3], ",", "."), 64)
	area, err := calc.Integral(func(v float64) (float64, error) { return calc.EvalAt(expr, v) }, a, b)
	if err != nil {
		return "❌ " + err.Error()
	}
	return fmt.Sprintf("📊 ∫(%s) de %s até %s  →  %s", expr, formatNum(a), formatNum(b), formatNum(area))
}

// parseMatrix lê "[[1,2],[3,4]]" e devolve a matriz.
func parseMatrix(s string) (calc.Matrix, error) {
	s = strings.ReplaceAll(s, " ", "")
	if !strings.HasPrefix(s, "[[") || !strings.HasSuffix(s, "]]") {
		return calc.Matrix{}, fmt.Errorf("matriz deve estar no formato [[1,2],[3,4]]")
	}
	inner := s[2 : len(s)-2]
	rowStrs := strings.Split(inner, "],[")
	rows := make([][]float64, 0, len(rowStrs))
	for _, rs := range rowStrs {
		cells := strings.Split(rs, ",")
		row := make([]float64, 0, len(cells))
		for _, c := range cells {
			v, err := strconv.ParseFloat(c, 64)
			if err != nil {
				return calc.Matrix{}, fmt.Errorf("%q não é um número", c)
			}
			row = append(row, v)
		}
		rows = append(rows, row)
	}
	return calc.NewMatrix(rows)
}

func cmdMatrix(arg string) string {
	low := strings.ToLower(arg)
	switch {
	case strings.HasPrefix(low, "det "):
		m, err := parseMatrix(strings.TrimSpace(arg[4:]))
		if err != nil {
			return "❌ " + err.Error()
		}
		d, err := m.Det()
		if err != nil {
			return "❌ " + err.Error()
		}
		return fmt.Sprintf("🔢 det =\n%s\n→ %s", m, formatNum(d))
	case strings.HasPrefix(low, "inv "):
		m, err := parseMatrix(strings.TrimSpace(arg[4:]))
		if err != nil {
			return "❌ " + err.Error()
		}
		inv, err := m.Inverse()
		if err != nil {
			return "❌ " + err.Error()
		}
		return fmt.Sprintf("🔢 inversa =\n%s", inv)
	case strings.HasPrefix(low, "transp "):
		m, err := parseMatrix(strings.TrimSpace(arg[7:]))
		if err != nil {
			return "❌ " + err.Error()
		}
		return fmt.Sprintf("🔢 transposta =\n%s", m.Transpose())
	case strings.Contains(arg, "+"):
		parts := strings.SplitN(arg, "+", 2)
		a, err := parseMatrix(strings.TrimSpace(parts[0]))
		if err != nil {
			return "❌ " + err.Error()
		}
		b, err := parseMatrix(strings.TrimSpace(parts[1]))
		if err != nil {
			return "❌ " + err.Error()
		}
		sum, err := a.Add(b)
		if err != nil {
			return "❌ " + err.Error()
		}
		return fmt.Sprintf("➕ soma =\n%s", sum)
	case strings.Contains(arg, "*"):
		parts := strings.SplitN(arg, "*", 2)
		a, err := parseMatrix(strings.TrimSpace(parts[0]))
		if err != nil {
			return "❌ " + err.Error()
		}
		b, err := parseMatrix(strings.TrimSpace(parts[1]))
		if err != nil {
			return "❌ " + err.Error()
		}
		prod, err := a.Mul(b)
		if err != nil {
			return "❌ " + err.Error()
		}
		return fmt.Sprintf("✖️ produto =\n%s", prod)
	}
	return "❌ Use: matriz det|inv|transp [[...]] ou matriz [[...]] +|* [[...]]"
}

func cmdLinearSystem(arg string) string {
	parts := strings.SplitN(arg, "=", 2)
	if len(parts) != 2 {
		return "❌ Use: sistema [[2,1],[1,3]] = [5,10]"
	}
	a, err := parseMatrix(strings.TrimSpace(parts[0]))
	if err != nil {
		return "❌ " + err.Error()
	}
	bStr := strings.TrimSpace(parts[1])
	bStr = strings.TrimPrefix(strings.TrimSuffix(bStr, "]"), "[")
	b, err := parseFloats(strings.ReplaceAll(bStr, ",", " "))
	if err != nil {
		return "❌ " + err.Error()
	}
	x, err := calc.SolveLinear(a, b)
	if err != nil {
		return "❌ " + err.Error()
	}
	out := "✅ Solução do sistema:\n"
	for i, v := range x {
		out += fmt.Sprintf("   x%d = %s\n", i+1, formatNum(v))
	}
	return strings.TrimRight(out, "\n")
}

func cmdMean(arg string) string {
	xs, err := parseFloats(arg)
	if err != nil {
		return "❌ " + err.Error()
	}
	m, _ := calc.Mean(xs)
	return fmt.Sprintf("📉 média de %v = %s", xs, formatNum(m))
}

func cmdMedian(arg string) string {
	xs, err := parseFloats(arg)
	if err != nil {
		return "❌ " + err.Error()
	}
	m, _ := calc.Median(xs)
	return fmt.Sprintf("📉 mediana de %v = %s", xs, formatNum(m))
}

func cmdMode(arg string) string {
	xs, err := parseFloats(arg)
	if err != nil {
		return "❌ " + err.Error()
	}
	modes, _ := calc.Mode(xs)
	return fmt.Sprintf("📉 moda de %v = %v", xs, modes)
}

func cmdStdDev(arg string) string {
	xs, err := parseFloats(arg)
	if err != nil {
		return "❌ " + err.Error()
	}
	s, _ := calc.StdDev(xs)
	return fmt.Sprintf("📉 desvio padrão de %v = %s", xs, formatNum(s))
}

func cmdVariance(arg string) string {
	xs, err := parseFloats(arg)
	if err != nil {
		return "❌ " + err.Error()
	}
	v, _ := calc.Variance(xs)
	return fmt.Sprintf("📉 variância de %v = %s", xs, formatNum(v))
}

func cmdPrimes(arg string) string {
	n, err := strconv.Atoi(strings.TrimSpace(arg))
	if err != nil || n < 2 {
		return "❌ Use: primos <n> — ex.: primos 50"
	}
	if n > 100000 {
		return "❌ Limite de 100.000 para não travar a conversa."
	}
	return fmt.Sprintf("🔍 primos até %d: %v", n, calc.PrimesUpTo(n))
}

func cmdIsPrime(arg string) string {
	n, err := strconv.ParseInt(strings.TrimSpace(arg), 10, 64)
	if err != nil {
		return "❌ Use: primo <n> — ex.: primo 97"
	}
	if calc.IsPrime(n) {
		return fmt.Sprintf("✅ %d é primo!", n)
	}
	return fmt.Sprintf("❌ %d não é primo.", n)
}

func cmdFib(arg string) string {
	n, err := strconv.ParseInt(strings.TrimSpace(arg), 10, 64)
	if err != nil {
		return "❌ Use: fib <n> — ex.: fib 10"
	}
	f, err := calc.Fib(n)
	if err != nil {
		return "❌ " + err.Error()
	}
	return fmt.Sprintf("🌀 Fibonacci(%d) = %d", n, f)
}

func cmdFactorial(arg string) string {
	n, err := strconv.ParseInt(strings.TrimSpace(arg), 10, 64)
	if err != nil {
		return "❌ Use: fatorial <n> — ex.: fatorial 5"
	}
	f, err := calc.Factorial(n)
	if err != nil {
		return "❌ " + err.Error()
	}
	return fmt.Sprintf("❗ %d! = %d", n, f)
}

func cmdGCD(arg string) string {
	parts := strings.Fields(arg)
	if len(parts) != 2 {
		return "❌ Use: mdc <a> <b> — ex.: mdc 48 18"
	}
	a, err1 := strconv.ParseInt(parts[0], 10, 64)
	b, err2 := strconv.ParseInt(parts[1], 10, 64)
	if err1 != nil || err2 != nil {
		return "❌ Use: mdc <a> <b> — ex.: mdc 48 18"
	}
	return fmt.Sprintf("🔢 mdc(%d, %d) = %d", a, b, calc.GCD(a, b))
}

func cmdLCM(arg string) string {
	parts := strings.Fields(arg)
	if len(parts) != 2 {
		return "❌ Use: mmc <a> <b> — ex.: mmc 4 6"
	}
	a, err1 := strconv.ParseInt(parts[0], 10, 64)
	b, err2 := strconv.ParseInt(parts[1], 10, 64)
	if err1 != nil || err2 != nil {
		return "❌ Use: mmc <a> <b> — ex.: mmc 4 6"
	}
	return fmt.Sprintf("🔢 mmc(%d, %d) = %d", a, b, calc.LCM(a, b))
}
