// Package calc implementa o coração matemático da ARA 315:
// um avaliador de expressões, cálculo numérico, matrizes,
// estatística e teoria dos números — tudo em Go puro, sem dependências.
package calc

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// ---------------------------------------------------------------------------
// Avaliador de expressões
// ---------------------------------------------------------------------------
//
// Gramática suportada:
//
//	expr   := termo (('+' | '-') termo)*
//	termo  := fator (('*' | '/' | '%') fator)*
//	fator  := base ('^' fator)?            // potência é associativa à direita
//	base   := número | variável | função '(' expr ')' | '(' expr ')' | '-' base
//	função := sin | cos | tan | asin | acos | atan | sinh | cosh | tanh |
//	          log | ln | sqrt | abs | exp
//	constantes: pi, e
//
// Exemplos: "2*(3+4)^2", "sin(pi/2)", "sqrt(16)+log(100)", "x^2-4" (com x).

type parser struct {
	src  string
	pos  int
	x    float64
	hasX bool
}

func Eval(expr string) (float64, error) {
	p := &parser{src: expr}
	v, err := p.parseExpr()
	if err != nil {
		return 0, err
	}
	p.skipSpaces()
	if p.pos < len(p.src) {
		return 0, fmt.Errorf("caractere inesperado %q na posição %d", p.src[p.pos], p.pos)
	}
	return v, nil
}

// EvalAt avalia a expressão com a variável x valendo v.
func EvalAt(expr string, v float64) (float64, error) {
	p := &parser{src: expr, x: v, hasX: true}
	r, err := p.parseExpr()
	if err != nil {
		return 0, err
	}
	p.skipSpaces()
	if p.pos < len(p.src) {
		return 0, fmt.Errorf("caractere inesperado %q na posição %d", p.src[p.pos], p.pos)
	}
	return r, nil
}

func (p *parser) skipSpaces() {
	for p.pos < len(p.src) && unicode.IsSpace(rune(p.src[p.pos])) {
		p.pos++
	}
}

func (p *parser) peek() byte {
	p.skipSpaces()
	if p.pos >= len(p.src) {
		return 0
	}
	return p.src[p.pos]
}

func (p *parser) parseExpr() (float64, error) {
	v, err := p.parseTerm()
	if err != nil {
		return 0, err
	}
	for {
		switch p.peek() {
		case '+':
			p.pos++
			r, err := p.parseTerm()
			if err != nil {
				return 0, err
			}
			v += r
		case '-':
			p.pos++
			r, err := p.parseTerm()
			if err != nil {
				return 0, err
			}
			v -= r
		default:
			return v, nil
		}
	}
}

func (p *parser) parseTerm() (float64, error) {
	v, err := p.parseFactor()
	if err != nil {
		return 0, err
	}
	for {
		switch p.peek() {
		case '*':
			p.pos++
			r, err := p.parseFactor()
			if err != nil {
				return 0, err
			}
			v *= r
		case '/':
			p.pos++
			r, err := p.parseFactor()
			if err != nil {
				return 0, err
			}
			if r == 0 {
				return 0, fmt.Errorf("divisão por zero")
			}
			v /= r
		case '%':
			p.pos++
			r, err := p.parseFactor()
			if err != nil {
				return 0, err
			}
			v = math.Mod(v, r)
		default:
			return v, nil
		}
	}
}

func (p *parser) parseFactor() (float64, error) {
	base, err := p.parseBase()
	if err != nil {
		return 0, err
	}
	if p.peek() == '^' {
		p.pos++
		exp, err := p.parseFactor() // associativa à direita: 2^3^2 = 2^(3^2)
		if err != nil {
			return 0, err
		}
		return math.Pow(base, exp), nil
	}
	return base, nil
}

func (p *parser) parseBase() (float64, error) {
	switch c := p.peek(); {
	case c == '(':
		p.pos++
		v, err := p.parseExpr()
		if err != nil {
			return 0, err
		}
		if p.peek() != ')' {
			return 0, fmt.Errorf("esperava ')'")
		}
		p.pos++
		return v, nil
	case c == '-':
		p.pos++
		v, err := p.parseBase()
		if err != nil {
			return 0, err
		}
		return -v, nil
	case c == '+':
		p.pos++
		return p.parseBase()
	case unicode.IsDigit(rune(c)) || c == '.':
		return p.parseNumber()
	case unicode.IsLetter(rune(c)):
		return p.parseIdent()
	default:
		return 0, fmt.Errorf("símbolo inesperado %q", string(c))
	}
}

func (p *parser) parseNumber() (float64, error) {
	start := p.pos
	for p.pos < len(p.src) {
		c := p.src[p.pos]
		if unicode.IsDigit(rune(c)) || c == '.' {
			p.pos++
			continue
		}
		break
	}
	return strconv.ParseFloat(p.src[start:p.pos], 64)
}

var funcs = map[string]func(float64) float64{
	"sin": math.Sin, "cos": math.Cos, "tan": math.Tan,
	"asin": math.Asin, "acos": math.Acos, "atan": math.Atan,
	"sinh": math.Sinh, "cosh": math.Cosh, "tanh": math.Tanh,
	"log": math.Log10, "ln": math.Log, "sqrt": math.Sqrt,
	"abs": math.Abs, "exp": math.Exp,
}

func (p *parser) parseIdent() (float64, error) {
	start := p.pos
	for p.pos < len(p.src) && unicode.IsLetter(rune(p.src[p.pos])) {
		p.pos++
	}
	name := strings.ToLower(p.src[start:p.pos])
	switch name {
	case "pi":
		return math.Pi, nil
	case "e":
		return math.E, nil
	case "x":
		if !p.hasX {
			return 0, fmt.Errorf("a variável x não tem valor nesta expressão")
		}
		return p.x, nil
	}
	fn, ok := funcs[name]
	if !ok {
		return 0, fmt.Errorf("função ou constante desconhecida: %s", name)
	}
	if p.peek() != '(' {
		return 0, fmt.Errorf("esperava '(' após %s", name)
	}
	p.pos++
	v, err := p.parseExpr()
	if err != nil {
		return 0, err
	}
	if p.peek() != ')' {
		return 0, fmt.Errorf("esperava ')' após argumento de %s", name)
	}
	p.pos++
	return fn(v), nil
}
