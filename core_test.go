package main

import "testing"

func TestBalanceKnownEquations(t *testing.T) {
	cases := map[string]string{
		"H2 + O2 -> H2O": "2 H2 + O2 -> 2 H2O",
		"C3H8 + O2 -> CO2 + H2O": "C3H8 + 5 O2 -> 3 CO2 + 4 H2O",
		"Fe + O2 -> Fe2O3": "4 Fe + 3 O2 -> 2 Fe2O3",
		"Ca(OH)2 + HCl -> CaCl2 + H2O": "Ca(OH)2 + 2 HCl -> CaCl2 + 2 H2O",
		"KMnO4 + HCl -> KCl + MnCl2 + H2O + Cl2": "2 KMnO4 + 16 HCl -> 2 KCl + 2 MnCl2 + 8 H2O + 5 Cl2",
	}
	for in, want := range cases {
		r, err := analyze(Input{Equation: in})
		if err != nil { t.Errorf("%s: %v", in, err); continue }
		if r.Balanced != want { t.Errorf("%s => %s, want %s", in, r.Balanced, want) }
	}
}
func TestParseFormulaParentheses(t *testing.T) {
	m, err := parseFormula("Fe2(SO4)3")
	if err != nil || m["Fe"] != 2 || m["S"] != 3 || m["O"] != 12 { t.Fatalf("%v %v", m, err) }
}
func TestInvalidEquations(t *testing.T) {
	for _, bad := range []string{"H2 + O2", "H2 -> H2O", "h2 + o2 -> h2o", ""} {
		if _, err := analyze(Input{Equation: bad}); err == nil { t.Errorf("expected error for %q", bad) }
	}
}
func TestDemo(t *testing.T) {
	if demoResult().Balanced != "C3H8 + 5 O2 -> 3 CO2 + 4 H2O" { t.Fatal(demoResult().Balanced) }
}
