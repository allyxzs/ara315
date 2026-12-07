package calc

import (
	"fmt"
	"math"
	"sort"
)

// ---------------------------------------------------------------------------
// Estatística descritiva
// ---------------------------------------------------------------------------

// Mean calcula a média aritmética.
func Mean(xs []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, fmt.Errorf("lista vazia")
	}
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs)), nil
}

// Median calcula a mediana.
func Median(xs []float64) (float64, error) {
	if len(xs) == 0 {
		return 0, fmt.Errorf("lista vazia")
	}
	s := append([]float64{}, xs...)
	sort.Float64s(s)
	n := len(s)
	if n%2 == 1 {
		return s[n/2], nil
	}
	return (s[n/2-1] + s[n/2]) / 2, nil
}

// Mode devolve o(s) valor(es) mais frequente(s).
func Mode(xs []float64) ([]float64, error) {
	if len(xs) == 0 {
		return nil, fmt.Errorf("lista vazia")
	}
	count := map[float64]int{}
	max := 0
	for _, x := range xs {
		count[x]++
		if count[x] > max {
			max = count[x]
		}
	}
	var modes []float64
	for v, c := range count {
		if c == max {
			modes = append(modes, v)
		}
	}
	sort.Float64s(modes)
	return modes, nil
}

// Variance calcula a variância populacional.
func Variance(xs []float64) (float64, error) {
	m, err := Mean(xs)
	if err != nil {
		return 0, err
	}
	sum := 0.0
	for _, x := range xs {
		sum += (x - m) * (x - m)
	}
	return sum / float64(len(xs)), nil
}

// StdDev calcula o desvio padrão populacional.
func StdDev(xs []float64) (float64, error) {
	v, err := Variance(xs)
	if err != nil {
		return 0, err
	}
	return math.Sqrt(v), nil
}

// ---------------------------------------------------------------------------
// Teoria dos números
// ---------------------------------------------------------------------------

// GCD calcula o máximo divisor comum (algoritmo de Euclides).
func GCD(a, b int64) int64 {
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// LCM calcula o mínimo múltiplo comum.
func LCM(a, b int64) int64 {
	if a == 0 || b == 0 {
		return 0
	}
	return a / GCD(a, b) * b
}

// Factorial calcula n! (n até 20 cabe em int64).
func Factorial(n int64) (int64, error) {
	if n < 0 {
		return 0, fmt.Errorf("fatorial não definido para %d", n)
	}
	if n > 20 {
		return 0, fmt.Errorf("fatorial de %d estoura int64 (máximo: 20!)", n)
	}
	r := int64(1)
	for i := int64(2); i <= n; i++ {
		r *= i
	}
	return r, nil
}

// IsPrime testa primalidade por divisão até √n.
func IsPrime(n int64) bool {
	if n < 2 {
		return false
	}
	if n == 2 || n == 3 {
		return true
	}
	if n%2 == 0 || n%3 == 0 {
		return false
	}
	for i := int64(5); i*i <= n; i += 6 {
		if n%i == 0 || n%(i+2) == 0 {
			return false
		}
	}
	return true
}

// PrimesUpTo devolve todos os primos até n (crivo de Eratóstenes).
func PrimesUpTo(n int) []int {
	if n < 2 {
		return nil
	}
	sieve := make([]bool, n+1)
	for i := 2; i <= n; i++ {
		sieve[i] = true
	}
	for i := 2; i*i <= n; i++ {
		if sieve[i] {
			for j := i * i; j <= n; j += i {
				sieve[j] = false
			}
		}
	}
	var out []int
	for i := 2; i <= n; i++ {
		if sieve[i] {
			out = append(out, i)
		}
	}
	return out
}

// Fib devolve o n-ésimo termo de Fibonacci (F(0)=0, F(1)=1).
func Fib(n int64) (int64, error) {
	if n < 0 {
		return 0, fmt.Errorf("Fibonacci não definido para %d", n)
	}
	if n > 92 {
		return 0, fmt.Errorf("Fibonacci de %d estoura int64 (máximo: 92)", n)
	}
	a, b := int64(0), int64(1)
	for i := int64(0); i < n; i++ {
		a, b = b, a+b
	}
	return a, nil
}
