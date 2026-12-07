package agent

import (
	"strings"
	"testing"
)

func TestHandle(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"2*(3+4)^2", "98"},
		{"resolver 2x+3=7", "x = 2"},
		{"derivada x^2 em 3", "6"},
		{"integral x^2 de 0 ate 3", "9"},
		{"matriz det [[1,2],[3,4]]", "-2"},
		{"matriz inv [[1,2],[3,4]]", "-2"},
		{"sistema [[2,1],[1,3]] = [5,10]", "x1 = 1"},
		{"media 2 4 4 5 7 9", "5"},
		{"mediana 1 2 3 4", "2.5"},
		{"moda 1 2 2 3", "[2]"},
		{"desvio 2 4 4 4 5 5 7 9", "2"},
		{"primos 10", "[2 3 5 7]"},
		{"primo 97", "é primo"},
		{"fib 10", "55"},
		{"fatorial 5", "120"},
		{"mdc 48 18", "6"},
		{"mmc 4 6", "12"},
	}
	for _, c := range cases {
		got := Handle(c.in)
		if !strings.Contains(got, c.want) {
			t.Errorf("Handle(%q) = %q, esperava conter %q", c.in, got, c.want)
		}
	}
	if got := Handle("banana"); !strings.Contains(got, "Não entendi") {
		t.Errorf("Handle(banana) = %q", got)
	}
}
