package main

import (
	"container/heap"
	"math"
	"slices"
)

type Candidato struct {
	V    int
	Dist int
}

type FilaCandidatos []Candidato

func (f FilaCandidatos) Len() int           { return len(f) }
func (f FilaCandidatos) Less(i, j int) bool { return f[i].Dist < f[j].Dist }
func (f FilaCandidatos) Swap(i, j int)      { f[i], f[j] = f[j], f[i] }
func (f *FilaCandidatos) Push(x any)        { *f = append(*f, x.(Candidato)) }
func (f *FilaCandidatos) Pop() any {
	antigo := *f
	n := len(antigo)
	c := antigo[n-1]
	*f = antigo[:n-1]
	return c
}

type Grade struct {
	xs, ys []int
}

func limpaLinhas(v []int, limite int) []int {
	v = slices.DeleteFunc(v, func(x int) bool { return x < 0 || x >= limite })
	slices.Sort(v)
	return slices.Compact(v)
}

func novaGrade(origem Ponto, destinos []Ponto) *Grade {
	xs := slices.Clone(colunasBase)
	ys := slices.Clone(linhasBase)
	xs = append(xs, origem.X)
	ys = append(ys, origem.Y)
	for _, d := range destinos {
		xs = append(xs, d.X)
		ys = append(ys, d.Y)
	}
	slices.Sort(xs)
	slices.Sort(ys)
	return &Grade{slices.Compact(xs), slices.Compact(ys)}
}

func (g *Grade) id(p Ponto) int {
	i, _ := slices.BinarySearch(g.xs, p.X)
	j, _ := slices.BinarySearch(g.ys, p.Y)
	return j*len(g.xs) + i
}

func (g *Grade) ponto(v int) Ponto {
	m := len(g.xs)
	return Ponto{g.xs[v%m], g.ys[v/m]}
}

func calculaAlcances() {
	alcanceD = make([]int32, linhas*colunas)
	alcanceB = make([]int32, linhas*colunas)
	for y := 0; y < linhas; y++ {
		for x := colunas - 1; x >= 0; x-- {
			i := y*colunas + x
			switch {
			case bloqueado[i]:
				alcanceD[i] = int32(x - 1)
			case x == colunas-1:
				alcanceD[i] = int32(x)
			default:
				alcanceD[i] = alcanceD[i+1]
			}
		}
	}
	for y := linhas - 1; y >= 0; y-- {
		for x := 0; x < colunas; x++ {
			i := y*colunas + x
			switch {
			case bloqueado[i]:
				alcanceB[i] = int32(y - 1)
			case y == linhas-1:
				alcanceB[i] = int32(y)
			default:
				alcanceB[i] = alcanceB[i+colunas]
			}
		}
	}
}

func (g *Grade) passa(i, j, ni, nj int) bool {
	if j == nj {
		lo, hi := min(g.xs[i], g.xs[ni]), max(g.xs[i], g.xs[ni])
		return int(alcanceD[g.ys[j]*colunas+lo]) >= hi
	}
	lo, hi := min(g.ys[j], g.ys[nj]), max(g.ys[j], g.ys[nj])
	return int(alcanceB[lo*colunas+g.xs[i]]) >= hi
}

func (g *Grade) Dijkstra(s int, destinos []int) (int, []int) {
	m := len(g.xs)
	n := m * len(g.ys)
	dist := make([]int, n)
	anterior := make([]int, n)
	for v := range dist {
		dist[v] = math.MaxInt32
		anterior[v] = -1
	}
	naArvore := make([]bool, n)
	fila := &FilaCandidatos{}

	dist[s] = 0
	heap.Push(fila, Candidato{s, 0})
	for fila.Len() > 0 {
		c := heap.Pop(fila).(Candidato)
		v := c.V
		if naArvore[v] {
			continue
		}
		naArvore[v] = true
		if slices.Contains(destinos, v) {
			return v, anterior
		}
		i, j := v%m, v/m
		for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			ni, nj := i+d[0], j+d[1]
			if ni < 0 || ni >= m || nj < 0 || nj >= len(g.ys) || !g.passa(i, j, ni, nj) {
				continue
			}
			w := nj*m + ni
			peso := abs(g.xs[ni]-g.xs[i]) + abs(g.ys[nj]-g.ys[j])
			if !naArvore[w] && dist[v]+peso < dist[w] {
				dist[w] = dist[v] + peso
				anterior[w] = v
				heap.Push(fila, Candidato{w, dist[w]})
			}
		}
	}
	return -1, anterior
}

func enxuga(r []Ponto) []Ponto {
	if len(r) < 3 {
		return r
	}
	s := []Ponto{r[0]}
	for i := 1; i < len(r)-1; i++ {
		a, b, c := r[i-1], r[i], r[i+1]
		if (a.X == b.X && b.X == c.X) || (a.Y == b.Y && b.Y == c.Y) {
			continue
		}
		s = append(s, b)
	}
	return append(s, r[len(r)-1])
}

func calculaRota(origem Ponto, destinos []Ponto) []Ponto {
	g := novaGrade(origem, destinos)
	ids := make([]int, len(destinos))
	for i, d := range destinos {
		ids[i] = g.id(d)
	}
	achado, anterior := g.Dijkstra(g.id(origem), ids)
	if achado == -1 {
		return nil
	}
	var rota []Ponto
	for v := achado; v != -1; v = anterior[v] {
		rota = append(rota, g.ponto(v))
	}
	slices.Reverse(rota)
	return enxuga(rota)
}

func proximoPasso(a Ambulancia) string {
	r := rota[a.ID]
	for len(r) > 0 && r[0].X == a.X && r[0].Y == a.Y {
		r = r[1:]
	}
	rota[a.ID] = r
	if len(r) == 0 {
		return "P"
	}
	return direcao(a.X, a.Y, r[0].X, r[0].Y)
}
