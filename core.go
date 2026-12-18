package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type Input struct {
	Equation string `json:"equation"`
}

type Species struct {
	Formula string         `json:"formula"`
	Side    string         `json:"side"`
	Coeff   int            `json:"coefficient"`
	Atoms   map[string]int `json:"atoms"`
}

type Result struct {
	ReferenceDate string    `json:"reference_date"`
	Input         string    `json:"input"`
	Balanced      string    `json:"balanced"`
	Species       []Species `json:"species"`
	Check         string    `json:"atom_check"`
}

// parseFormula parses H2O, Ca(OH)2, Fe2(SO4)3 into atom counts.
func parseFormula(s string) (map[string]int, error) {
	pos := 0
	var parse func(stop byte) (map[string]int, error)
	parse = func(stop byte) (map[string]int, error) {
		out := map[string]int{}
		for pos < len(s) {
			c := s[pos]
			if stop != 0 && c == stop { pos++; return out, nil }
			switch {
			case c == '(':
				pos++
				inner, err := parse(')')
				if err != nil { return nil, err }
				n := readNum(s, &pos)
				for el, k := range inner { out[el] += k * n }
			case c >= 'A' && c <= 'Z':
				el := string(c); pos++
				if pos < len(s) && s[pos] >= 'a' && s[pos] <= 'z' { el += string(s[pos]); pos++ }
				out[el] += readNum(s, &pos)
			default:
				return nil, fmt.Errorf("unexpected %q in formula %s", c, s)
			}
		}
		if stop != 0 { return nil, fmt.Errorf("unclosed parenthesis in %s", s) }
		return out, nil
	}
	m, err := parse(0)
	if err == nil && len(m) == 0 { err = fmt.Errorf("empty formula") }
	return m, err
}

func readNum(s string, pos *int) int {
	start := *pos
	for *pos < len(s) && s[*pos] >= '0' && s[*pos] <= '9' { *pos++ }
	if start == *pos { return 1 }
	n, _ := strconv.Atoi(s[start:*pos])
	return n
}

type frac struct{ n, d int }
func gcd(a, b int) int { if a < 0 { a = -a }; if b < 0 { b = -b }; for b != 0 { a, b = b, a%b }; if a == 0 { return 1 }; return a }
func mkFrac(n, d int) frac { if d < 0 { n, d = -n, -d }; g := gcd(n, d); return frac{n / g, d / g} }
func (a frac) add(b frac) frac { return mkFrac(a.n*b.d+b.n*a.d, a.d*b.d) }
func (a frac) mul(b frac) frac { return mkFrac(a.n*b.n, a.d*b.d) }
func (a frac) neg() frac { return frac{-a.n, a.d} }

// balance solves the atom-conservation linear system exactly (rationals).
func balance(species []Species) ([]int, error) {
	elemSet := map[string]bool{}
	for _, sp := range species { for el := range sp.Atoms { elemSet[el] = true } }
	var elems []string
	for el := range elemSet { elems = append(elems, el) }
	sort.Strings(elems)
	rows, cols := len(elems), len(species)
	// matrix rows x cols; reactants +, products -
	m := make([][]frac, rows)
	for i, el := range elems {
		m[i] = make([]frac, cols)
		for j, sp := range species {
			v := sp.Atoms[el]
			if sp.Side == "product" { v = -v }
			m[i][j] = mkFrac(v, 1)
		}
	}
	// Gauss-Jordan to reduced row echelon form
	pivotCol := []int{}
	r := 0
	for c := 0; c < cols && r < rows; c++ {
		piv := -1
		for i := r; i < rows; i++ { if m[i][c].n != 0 { piv = i; break } }
		if piv < 0 { continue }
		m[r], m[piv] = m[piv], m[r]
		inv := mkFrac(m[r][c].d, m[r][c].n)
		for j := 0; j < cols; j++ { m[r][j] = m[r][j].mul(inv) }
		for i := 0; i < rows; i++ {
			if i != r && m[i][c].n != 0 {
				f := m[i][c]
				for j := 0; j < cols; j++ { m[i][j] = m[i][j].add(f.neg().mul(m[r][j])) }
			}
		}
		pivotCol = append(pivotCol, c)
		r++
	}
	isPivot := map[int]bool{}
	for _, c := range pivotCol { isPivot[c] = true }
	var free []int
	for c := 0; c < cols; c++ { if !isPivot[c] { free = append(free, c) } }
	if len(free) != 1 { return nil, fmt.Errorf("equation has %d degrees of freedom; cannot balance uniquely", len(free)) }
	f := free[0]
	x := make([]frac, cols)
	x[f] = mkFrac(1, 1)
	for i, c := range pivotCol { x[c] = m[i][f].neg() }
	// scale to smallest positive integers
	lcm := 1
	for _, v := range x { lcm = lcm / gcd(lcm, v.d) * v.d }
	out := make([]int, cols)
	g := 0
	for i, v := range x { out[i] = v.n * (lcm / v.d); g = gcd(g, out[i]) }
	if g > 1 { for i := range out { out[i] /= g } }
	for _, v := range out { if v <= 0 { return nil, fmt.Errorf("no positive balance exists for this equation") } }
	return out, nil
}

func analyze(in Input) (Result, error) {
	eq := strings.TrimSpace(in.Equation)
	eq = strings.ReplaceAll(eq, "->", "=")
	eq = strings.ReplaceAll(eq, "→", "=")
	parts := strings.Split(eq, "=")
	if len(parts) != 2 { return Result{}, fmt.Errorf("use reactants = products (or ->)") }
	var species []Species
	for side, part := range parts {
		name := "reactant"; if side == 1 { name = "product" }
		for _, tok := range strings.Split(part, "+") {
			tok = strings.TrimSpace(tok)
			if tok == "" { return Result{}, fmt.Errorf("empty species in equation") }
			// strip any leading coefficient the user typed
			i := 0
			for i < len(tok) && tok[i] >= '0' && tok[i] <= '9' { i++ }
			formula := strings.TrimSpace(tok[i:])
			atoms, err := parseFormula(formula)
			if err != nil { return Result{}, err }
			species = append(species, Species{Formula: formula, Side: name, Atoms: atoms})
		}
	}
	coeffs, err := balance(species)
	if err != nil { return Result{}, err }
	var left, right []string
	totals := map[string][2]int{}
	for i := range species {
		species[i].Coeff = coeffs[i]
		label := species[i].Formula
		if coeffs[i] > 1 { label = strconv.Itoa(coeffs[i]) + " " + label }
		if species[i].Side == "reactant" { left = append(left, label) } else { right = append(right, label) }
		for el, k := range species[i].Atoms {
			t := totals[el]
			if species[i].Side == "reactant" { t[0] += k * coeffs[i] } else { t[1] += k * coeffs[i] }
			totals[el] = t
		}
	}
	var els []string
	for el := range totals { els = append(els, el) }
	sort.Strings(els)
	var checks []string
	for _, el := range els {
		t := totals[el]
		if t[0] != t[1] { return Result{}, fmt.Errorf("internal imbalance for %s", el) }
		checks = append(checks, fmt.Sprintf("%s %d=%d", el, t[0], t[1]))
	}
	return Result{"2026-12-18", in.Equation, strings.Join(left, " + ") + " -> " + strings.Join(right, " + "), species, strings.Join(checks, ", ")}, nil
}

func demoResult() Result {
	r, _ := analyze(Input{Equation: "C3H8 + O2 -> CO2 + H2O"})
	return r
}
