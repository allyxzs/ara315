package calc

import (
	"fmt"
	"math"
	"strings"
)

// ---------------------------------------------------------------------------
// Cálculo numérico: derivada, integral, raízes de equações
// ---------------------------------------------------------------------------

// Derivative calcula f'(x) pela diferença central (precisão O(h²)).
func Derivative(f func(float64) (float64, error), x float64) (float64, error) {
	h := 1e-5
	f1, err := f(x + h)
	if err != nil {
		return 0, err
	}
	f2, err := f(x - h)
	if err != nil {
		return 0, err
	}
	return (f1 - f2) / (2 * h), nil
}

// Integral calcula ∫f de a até b pela regra de Simpson (n par, n=1000).
func Integral(f func(float64) (float64, error), a, b float64) (float64, error) {
	const n = 1000
	h := (b - a) / n
	sum := 0.0
	for i := 0; i <= n; i++ {
		x := a + float64(i)*h
		y, err := f(x)
		if err != nil {
			return 0, err
		}
		coef := 1.0
		switch {
		case i == 0 || i == n:
			coef = 1
		case i%2 == 1:
			coef = 4
		default:
			coef = 2
		}
		sum += coef * y
	}
	return sum * h / 3, nil
}

// Newton encontra uma raiz de f(x) = 0 pelo método de Newton-Raphson
// a partir do chute inicial x0. Devolve erro se não convergir.
func Newton(f func(float64) (float64, error), x0 float64) (float64, error) {
	x := x0
	for i := 0; i < 100; i++ {
		fx, err := f(x)
		if err != nil {
			return 0, err
		}
		if math.Abs(fx) < 1e-12 {
			return x, nil
		}
		d, err := Derivative(f, x)
		if err != nil {
			return 0, err
		}
		if math.Abs(d) < 1e-12 {
			return 0, fmt.Errorf("derivada quase zero em x=%.6g — tente outro chute inicial", x)
		}
		x -= fx / d
	}
	return 0, fmt.Errorf("não convergiu em 100 iterações a partir de x=%.6g", x0)
}

// Bisection encontra uma raiz de f(x) = 0 no intervalo [a, b],
// exigindo f(a) e f(b) com sinais opostos.
func Bisection(f func(float64) (float64, error), a, b float64) (float64, error) {
	fa, err := f(a)
	if err != nil {
		return 0, err
	}
	fb, err := f(b)
	if err != nil {
		return 0, err
	}
	if fa*fb > 0 {
		return 0, fmt.Errorf("f(%.6g) e f(%.6g) têm o mesmo sinal — a bisseção precisa de troca de sinal", a, b)
	}
	for i := 0; i < 200; i++ {
		m := (a + b) / 2
		fm, err := f(m)
		if err != nil {
			return 0, err
		}
		if math.Abs(fm) < 1e-12 || (b-a)/2 < 1e-12 {
			return m, nil
		}
		if fa*fm < 0 {
			b, fb = m, fm
		} else {
			a, fa = m, fm
		}
	}
	return (a + b) / 2, nil
}

// SolveEquation resolve "esquerda = direita" para x, onde os dois lados
// são expressões em x. Aceita também equações sem '=' (assume-se = 0).
// Exemplo: "2x+3=7" (o parser entende "2x" como "2*x").
func SolveEquation(eq string, guess float64) (float64, error) {
	eq = strings.ReplaceAll(eq, " ", "")
	eq = insertImplicitMult(eq)
	left, right := eq, "0"
	if i := strings.Index(eq, "="); i >= 0 {
		left, right = eq[:i], eq[i+1:]
	}
	f := func(x float64) (float64, error) {
		l, err := EvalAt(left, x)
		if err != nil {
			return 0, err
		}
		r, err := EvalAt(right, x)
		if err != nil {
			return 0, err
		}
		return l - r, nil
	}
	return Newton(f, guess)
}

// insertImplicitMult transforma "2x", "3(x+1)" e ")(" em "2*x", "3*(x+1)", ")*(".
func insertImplicitMult(s string) string {
	var b strings.Builder
	prev := rune(0)
	for _, r := range s {
		if prev != 0 {
			if (prev >= '0' && prev <= '9' || prev == 'x' || prev == ')') &&
				(r == 'x' || r == '(') {
				b.WriteByte('*')
			}
		}
		b.WriteRune(r)
		prev = r
	}
	return b.String()
}
