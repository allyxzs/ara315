<div align="center">

<pre>
 █████╗ ██████╗  █████╗     ██████╗  ██╗███████╗
██╔══██╗██╔══██╗██╔══██╗    ╚════██╗███║██╔════╝
███████║██████╔╝███████║     █████╔╝╚██║███████╗
██╔══██║██╔══██╗██╔══██║    ╚═══██╗ ██║╚════██║
██║  ██║██║  ██║██║  ██║    ██████╔╝ ██║███████║
╚═╝  ╚═╝╚═╝  ╚═╝╚═╝  ╚═╝    ╚═════╝  ╚═╝╚══════╝
</pre>

# ARA 315 — a agente que fala matemática

### *“Me dá um problema. Qualquer problema. Eu resolvo — e te mostro como.”*

![Go](https://img.shields.io/badge/Go-1.23-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![Sem dependências](https://img.shields.io/badge/dependências-zero-2ECC71?style=for-the-badge)
![Testes](https://img.shields.io/badge/testes-passando-2ECC71?style=for-the-badge)
![pt-BR](https://img.shields.io/badge/idioma-pt--BR-009739?style=for-the-badge)
![Licença](https://img.shields.io/badge/licença-MIT-555555?style=for-the-badge)

</div>

---

## 🌌 Por que 315?

Todo número tem uma história. O **315** é divisível por 3, 5, 7, 9, 15, 21, 35, 45, 63 e 105 — um número que se deixa dividir por muita gente sem perder a elegância. É também `3 × 3 × 5 × 7`: três primos pequenos, multiplicados, virando algo maior que a soma das partes.

É exatamente assim que a **ARA 315** funciona: peças pequenas e exatas — um parser, um resolvedor, uma matriz — combinadas numa agente que conversa com você em português e resolve matemática de verdade.

Ela é a irmã matemática da [ARA 34](https://github.com/allyxzs/ara34). Enquanto a 34 organiza a sua rotina, a 315 organiza os seus números.

---

## ✨ O que ela sabe fazer

| Poder | Exemplos | Por dentro |
|---|---|---|
| 🧮 **Expressões** | `2*(3+4)^2` → `98` · `sin(pi/2)` → `1` | Parser recursivo próprio, com precedência, potência associativa à direita e 15 funções |
| 🧩 **Equações** | `resolver 2x+3=7` → `x = 2` | Newton-Raphson, com troca automática de chute inicial |
| 📈 **Derivadas** | `derivada x^2 em 3` → `6` | Diferença central, precisão O(h²) |
| 📊 **Integrais** | `integral x^2 de 0 ate 3` → `9` | Regra de Simpson com 1000 intervalos |
| 🔢 **Matrizes** | determinante, inversa, transposta, soma, produto | Eliminação de Gauss e Gauss-Jordan com pivoteamento |
| 🧮 **Sistemas lineares** | `sistema [[2,1],[1,3]] = [5,10]` | Eliminação de Gauss |
| 📉 **Estatística** | média, mediana, moda, variância, desvio padrão | Populacional, com ordenação |
| 🔍 **Teoria dos números** | primos, primalidade, Fibonacci, fatorial, mdc, mmc | Crivo de Eratóstenes e algoritmo de Euclides |

Tudo em **Go puro, zero dependências externas**. O binário é um único arquivo, rápido e portátil.

---

## 💬 Uma conversa com a ARA 315

```
$ ara315

ara315 › 2*(3+4)^2
🧮 2*(3+4)^2 = 98

ara315 › resolver x^2-4=0
✅ x^2-4=0  →  x = 2

ara315 › integral x^2 de 0 ate 3
📊 ∫(x^2) de 0 até 3  →  9

ara315 › matriz det [[1,2],[3,4]]
🔢 det =
[  1.0000    2.0000]
[  3.0000    4.0000]
→ -2

ara315 › primos 20
🔍 primos até 20: [2 3 5 7 11 13 17 19]

ara315 › desvio 2 4 4 4 5 5 7 9
📉 desvio padrão de [2 4 4 4 5 5 7 9] = 2

ara315 › sair
👋 Até mais! A ARA 315 fica por aqui — quando precisar de matemática, é só chamar.
```

Sem prefixo, ela entende a expressão direto. Comandos em português, respostas em português.

---

## 🚀 Como rodar

```bash
# Conversar com ela (modo interativo)
go run ./cmd/ara315

# Calcular uma coisa só e sair
go run ./cmd/ara315 "resolver 2x+3=7"

# Compilar o binário
go build -o ara315 ./cmd/ara315
./ara315 "fib 10"

# Rodar os testes
go test ./...
```

> Requisito: **Go 1.23** ou mais recente.

---

## 🌐 API HTTP

Prefere chamar por HTTP? Suba o servidor e use JSON:

```bash
ara315 --serve            # http://localhost:8080
ara315 --serve --port 9000
```

| Rota | Exemplo | Resposta |
|---|---|---|
| `GET /calcular?expr=` | `/calcular?expr=sin(pi/2)+sqrt(16)` | `{"expressao": "...", "resultado": 5}` |
| `GET /resolver?eq=` | `/resolver?eq=2x+3=7` | `{"equacao": "2x+3=7", "x": 2}` |
| `GET /derivada?expr=&x=` | `/derivada?expr=x^2&x=3` | `{"derivada": 6, ...}` |
| `GET /integral?expr=&a=&b=` | `/integral?expr=x^2&a=0&b=3` | `{"integral": 9, ...}` |
| `GET /estatistica?valores=` | `/estatistica?valores=2,4,4,5,7,9` | `{"media": 5.16, "mediana": 4.5, "moda": [4], "desvio_padrao": 2.26}` |
| `GET /primos?n=` | `/primos?n=50` | `{"ate": 50, "primos": [...]}` |
| `GET /fib?n=` | `/fib?n=10` | `{"fibonacci": 55}` |

Erros voltam com HTTP 400 e um campo `"erro"` explicando o que deu errado — em português, claro.

---

## 🧠 Por dentro da máquina

```
ara315/
├── cmd/ara315/main.go        # CLI, REPL e servidor HTTP
├── internal/
│   ├── calc/
│   │   ├── expr.go           # parser e avaliador de expressões
│   │   ├── numeric.go        # derivada, integral, Newton, bisseção
│   │   ├── matrix.go         # matrizes e sistemas lineares
│   │   ├── stats.go          # estatística e teoria dos números
│   │   └── calc_test.go      # testes do motor matemático
│   └── agent/
│       ├── agent.go          # a conversa: comandos em pt-BR
│       └── agent_test.go     # testes da agente
├── go.mod
└── README.md
```

**Decisões de projeto, explicadas como gente:**

- **Parser escrito à mão, não gerado.** Expressões matemáticas têm uma gramática pequena e bonita — um parser recursivo cabe em poucas linhas e é fácil de entender e estender.
- **Zero dependências.** Nada de baixar meio mundo para somar dois números. `go build` e pronto.
- **Matemática separada da conversa.** O pacote `calc` não sabe que existe um chat; o pacote `agent` só traduz português para chamadas do `calc`. Dá para usar o motor em qualquer outro projeto Go.
- **Erros que ensinam.** Divisão por zero, matriz singular, sistema sem solução única, chute inicial ruim — cada erro explica o que aconteceu e, quando dá, como resolver.
- **Limites honestos.** Fatorial para no `20!` e Fibonacci no `92`, porque além disso o `int64` estoura — e a agente avisa, em vez de devolver um número errado.

---

## 🧪 Testes

8 funções de teste cobrindo dezenas de casos no motor e na agente — expressões com precedência, derivada e integral contra valores exatos, equações com as duas raízes, matriz inversa multiplicada pela original voltando à identidade, estatística do conjunto clássico `[2, 4, 4, 4, 5, 5, 7, 9]`, primos, Fibonacci e fatorial:

```bash
go test ./...
# ok  github.com/allyxzs/ara315/internal/agent
# ok  github.com/allyxzs/ara315/internal/calc
```

---

## 🗺️ Para onde ela vai

Ideias no radar, por ordem de vontade de implementar:

- [ ] Gráficos de funções em ASCII no terminal
- [ ] Equações do 2º grau com as duas raízes de uma vez (Bhaskara)
- [ ] Frações exatas, sem ponto flutuante
- [ ] Regressão linear e correlação
- [ ] Modo `--json` no CLI para usar em scripts
- [ ] Resolver sistemas 3x3 pelo chat com mais jeitos de escrever a matriz

Tem uma ideia? Abre uma issue — a 315 adora um problema novo.

---

<div align="center">

**Feita com 💜 e Go por [Allyson Santos](https://github.com/allyxzs)**

*“A matemática é a música da razão.” — James Joseph Sylvester*

</div>
