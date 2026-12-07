package calc

import (
	"math"
	"testing"
)

func TestEval(t *testing.T) {
	cases := map[string]float64{
		"2+3*4":      14,
		"(2+3)*4":    20,
		"2^3^2":      512, // 2^(3^2)
		"10%3":       1,
		"sin(pi/2)":  1,
		"cos(0)":     1,
		"sqrt(16)+1": 5,
		"log(100)":   2,
		"ln(e)":      1,
		"abs(-7)":    7,
		"2*(3+4)^2":  98,
		"pi":         math.Pi,
		"e^2":        math.E * math.E,
		"-5+3":       -2,
		"1/4":        0.25,
	}
	for expr, want := range cases {
		got, err := Eval(expr)
		if err != nil {
			t.Errorf("Eval(%q) erro: %v", expr, err)
			continue
		}
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("Eval(%q) = %v, quero %v", expr, got, want)
		}
	}
	if _, err := Eval("1/0"); err == nil {
		t.Error("Eval(1/0) deveria falhar")
	}
	if _, err := Eval("foo(1)"); err == nil {
		t.Error("Eval(foo(1)) deveria falhar")
	}
}

func TestEvalAt(t *testing.T) {
	got, err := EvalAt("x^2-4", 3)
	if err != nil || got != 5 {
		t.Errorf("EvalAt(x^2-4, 3) = %v, %v", got, err)
	}
}

func TestDerivativeIntegral(t *testing.T) {
	f := func(x float64) (float64, error) { return EvalAt("x^2", x) }
	d, err := Derivative(f, 3)
	if err != nil || math.Abs(d-6) > 1e-4 {
		t.Errorf("derivada de x^2 em 3 = %v, %v", d, err)
	}
	area, err := Integral(f, 0, 3)
	if err != nil || math.Abs(area-9) > 1e-6 {
		t.Errorf("integral de x^2 de 0 a 3 = %v, %v", area, err)
	}
}

func TestSolveEquation(t *testing.T) {
	x, err := SolveEquation("2x+3=7", 0)
	if err != nil || math.Abs(x-2) > 1e-9 {
		t.Errorf("2x+3=7 -> x=%v, %v", x, err)
	}
	x, err = SolveEquation("x^2-4=0", 1)
	if err != nil || math.Abs(x-2) > 1e-9 {
		t.Errorf("x^2-4=0 -> x=%v, %v", x, err)
	}
	x, err = SolveEquation("x^2-4=0", -1)
	if err != nil || math.Abs(x+2) > 1e-9 {
		t.Errorf("x^2-4=0 (raiz negativa) -> x=%v, %v", x, err)
	}
}

func TestMatrix(t *testing.T) {
	a, _ := NewMatrix([][]float64{{1, 2}, {3, 4}})
	b, _ := NewMatrix([][]float64{{5, 6}, {7, 8}})
	m, err := a.Mul(b)
	if err != nil || m.Data[0][0] != 19 || m.Data[1][1] != 50 {
		t.Errorf("multiplicação errada: %v, %v", m.Data, err)
	}
	d, err := a.Det()
	if err != nil || math.Abs(d+2) > 1e-9 {
		t.Errorf("det [[1,2],[3,4]] = %v, %v", d, err)
	}
	inv, err := a.Inverse()
	if err != nil {
		t.Fatalf("inversa: %v", err)
	}
	id, _ := a.Mul(inv)
	if math.Abs(id.Data[0][0]-1) > 1e-9 || math.Abs(id.Data[1][1]-1) > 1e-9 {
		t.Errorf("A * A^-1 não é identidade: %v", id.Data)
	}
	x, err := SolveLinear(a, []float64{5, 11})
	if err != nil || math.Abs(x[0]-1) > 1e-9 || math.Abs(x[1]-2) > 1e-9 {
		t.Errorf("sistema: x=%v, %v", x, err)
	}
}

func TestStats(t *testing.T) {
	xs := []float64{2, 4, 4, 4, 5, 5, 7, 9}
	m, _ := Mean(xs)
	if m != 5 {
		t.Errorf("média = %v, quero 5", m)
	}
	med, _ := Median(xs)
	if med != 4.5 {
		t.Errorf("mediana = %v, quero 4.5", med)
	}
	modes, _ := Mode(xs)
	if len(modes) != 1 || modes[0] != 4 {
		t.Errorf("moda = %v, quero [4]", modes)
	}
	sd, _ := StdDev(xs)
	if math.Abs(sd-2) > 1e-9 {
		t.Errorf("desvio padrão = %v, quero 2", sd)
	}
}

func TestNumbers(t *testing.T) {
	if GCD(48, 18) != 6 {
		t.Error("mdc(48,18) != 6")
	}
	if LCM(4, 6) != 12 {
		t.Error("mmc(4,6) != 12")
	}
	f, _ := Factorial(5)
	if f != 120 {
		t.Errorf("5! = %d", f)
	}
	if !IsPrime(97) || IsPrime(100) {
		t.Error("primalidade errada")
	}
	primes := PrimesUpTo(10)
	if len(primes) != 4 || primes[3] != 7 {
		t.Errorf("primos até 10 = %v", primes)
	}
	fib, _ := Fib(10)
	if fib != 55 {
		t.Errorf("fib(10) = %d", fib)
	}
}
