package calc

import (
	"fmt"
	"math"
)

// ---------------------------------------------------------------------------
// Matrizes
// ---------------------------------------------------------------------------

// Matrix é uma matriz de float64 em formato linha-major.
type Matrix struct {
	Rows, Cols int
	Data       [][]float64
}

// NewMatrix valida e constrói uma matriz a partir de linhas.
func NewMatrix(rows [][]float64) (Matrix, error) {
	if len(rows) == 0 || len(rows[0]) == 0 {
		return Matrix{}, fmt.Errorf("matriz vazia")
	}
	cols := len(rows[0])
	for i, r := range rows {
		if len(r) != cols {
			return Matrix{}, fmt.Errorf("linha %d tem %d colunas, esperava %d", i, len(r), cols)
		}
	}
	return Matrix{Rows: len(rows), Cols: cols, Data: rows}, nil
}

// Add soma duas matrizes de mesmas dimensões.
func (m Matrix) Add(o Matrix) (Matrix, error) {
	if m.Rows != o.Rows || m.Cols != o.Cols {
		return Matrix{}, fmt.Errorf("dimensões incompatíveis para soma: %dx%d e %dx%d", m.Rows, m.Cols, o.Rows, o.Cols)
	}
	out := make([][]float64, m.Rows)
	for i := range out {
		out[i] = make([]float64, m.Cols)
		for j := range out[i] {
			out[i][j] = m.Data[i][j] + o.Data[i][j]
		}
	}
	return Matrix{Rows: m.Rows, Cols: m.Cols, Data: out}, nil
}

// Mul multiplica duas matrizes (m.Cols deve ser igual a o.Rows).
func (m Matrix) Mul(o Matrix) (Matrix, error) {
	if m.Cols != o.Rows {
		return Matrix{}, fmt.Errorf("não é possível multiplicar %dx%d por %dx%d", m.Rows, m.Cols, o.Rows, o.Cols)
	}
	out := make([][]float64, m.Rows)
	for i := range out {
		out[i] = make([]float64, o.Cols)
		for j := range out[i] {
			sum := 0.0
			for k := 0; k < m.Cols; k++ {
				sum += m.Data[i][k] * o.Data[k][j]
			}
			out[i][j] = sum
		}
	}
	return Matrix{Rows: m.Rows, Cols: o.Cols, Data: out}, nil
}

// Transpose devolve a matriz transposta.
func (m Matrix) Transpose() Matrix {
	out := make([][]float64, m.Cols)
	for i := range out {
		out[i] = make([]float64, m.Rows)
		for j := range out[i] {
			out[i][j] = m.Data[j][i]
		}
	}
	return Matrix{Rows: m.Cols, Cols: m.Rows, Data: out}
}

// Det calcula o determinante por eliminação de Gauss.
func (m Matrix) Det() (float64, error) {
	if m.Rows != m.Cols {
		return 0, fmt.Errorf("determinante exige matriz quadrada, recebi %dx%d", m.Rows, m.Cols)
	}
	n := m.Rows
	a := make([][]float64, n)
	for i := range a {
		a[i] = append([]float64{}, m.Data[i]...)
	}
	det := 1.0
	for col := 0; col < n; col++ {
		piv := col
		for r := col + 1; r < n; r++ {
			if math.Abs(a[r][col]) > math.Abs(a[piv][col]) {
				piv = r
			}
		}
		if math.Abs(a[piv][col]) < 1e-12 {
			return 0, nil // singular
		}
		if piv != col {
			a[col], a[piv] = a[piv], a[col]
			det = -det
		}
		det *= a[col][col]
		for r := col + 1; r < n; r++ {
			f := a[r][col] / a[col][col]
			for c := col; c < n; c++ {
				a[r][c] -= f * a[col][c]
			}
		}
	}
	return det, nil
}

// Inverse calcula a matriz inversa por Gauss-Jordan.
func (m Matrix) Inverse() (Matrix, error) {
	if m.Rows != m.Cols {
		return Matrix{}, fmt.Errorf("inversa exige matriz quadrada, recebi %dx%d", m.Rows, m.Cols)
	}
	n := m.Rows
	a := make([][]float64, n)
	for i := range a {
		a[i] = append([]float64{}, m.Data[i]...)
		for j := 0; j < n; j++ {
			if i == j {
				a[i] = append(a[i], 1)
			} else {
				a[i] = append(a[i], 0)
			}
		}
	}
	for col := 0; col < n; col++ {
		piv := col
		for r := col + 1; r < n; r++ {
			if math.Abs(a[r][col]) > math.Abs(a[piv][col]) {
				piv = r
			}
		}
		if math.Abs(a[piv][col]) < 1e-12 {
			return Matrix{}, fmt.Errorf("matriz singular — não possui inversa")
		}
		a[col], a[piv] = a[piv], a[col]
		d := a[col][col]
		for c := 0; c < 2*n; c++ {
			a[col][c] /= d
		}
		for r := 0; r < n; r++ {
			if r == col {
				continue
			}
			f := a[r][col]
			for c := 0; c < 2*n; c++ {
				a[r][c] -= f * a[col][c]
			}
		}
	}
	out := make([][]float64, n)
	for i := range out {
		out[i] = a[i][n:]
	}
	return Matrix{Rows: n, Cols: n, Data: out}, nil
}

// Solve resolve o sistema linear A·x = b por eliminação de Gauss.
func SolveLinear(a Matrix, b []float64) ([]float64, error) {
	if a.Rows != a.Cols {
		return nil, fmt.Errorf("o sistema precisa de matriz quadrada, recebi %dx%d", a.Rows, a.Cols)
	}
	if len(b) != a.Rows {
		return nil, fmt.Errorf("o vetor b tem %d elementos, esperava %d", len(b), a.Rows)
	}
	n := a.Rows
	m := make([][]float64, n)
	for i := range m {
		m[i] = append(append([]float64{}, a.Data[i]...), b[i])
	}
	for col := 0; col < n; col++ {
		piv := col
		for r := col + 1; r < n; r++ {
			if math.Abs(m[r][col]) > math.Abs(m[piv][col]) {
				piv = r
			}
		}
		if math.Abs(m[piv][col]) < 1e-12 {
			return nil, fmt.Errorf("sistema sem solução única (matriz singular)")
		}
		m[col], m[piv] = m[piv], m[col]
		for r := col + 1; r < n; r++ {
			f := m[r][col] / m[col][col]
			for c := col; c <= n; c++ {
				m[r][c] -= f * m[col][c]
			}
		}
	}
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		s := m[i][n]
		for j := i + 1; j < n; j++ {
			s -= m[i][j] * x[j]
		}
		x[i] = s / m[i][i]
	}
	return x, nil
}

// String imprime a matriz com 4 casas decimais.
func (m Matrix) String() string {
	s := ""
	for i, row := range m.Data {
		s += "["
		for j, v := range row {
			if j > 0 {
				s += "  "
			}
			s += fmt.Sprintf("%8.4f", v)
		}
		s += "]"
		if i < m.Rows-1 {
			s += "\n"
		}
	}
	return s
}
