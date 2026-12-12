package rulcalc

import "testing"

func TestEvalBasic(t *testing.T) {
	v, err := Eval("gross * 0.062", Input{"gross": 500000})
	if err != nil {
		t.Fatal(err)
	}
	if v != 31000 {
		t.Fatalf("got %v want 31000", v)
	}
}

func TestEvalIfAndMin(t *testing.T) {
	v, err := Eval("if(gross > cap, cap, gross) * rate", Input{"gross": 20000000, "cap": 16800000, "rate": 0.062})
	if err != nil {
		t.Fatal(err)
	}
	want := 16800000 * 0.062
	if v != want {
		t.Fatalf("got %v want %v", v, want)
	}
}

func TestEvalRejectsUnsafe(t *testing.T) {
	for _, expr := range []string{"foo(1)", "x +", "1/0", "unknown_var * 2"} {
		if _, err := Eval(expr, Input{"x": 1}); err == nil {
			t.Fatalf("expr %q must fail", expr)
		}
	}
}

func TestRunTests(t *testing.T) {
	cases := []TestCase{
		{Input: Input{"gross": 100000}, Expected: 6200},
		{Input: Input{"gross": 0}, Expected: 0},
	}
	if err := RunTests("gross * 0.062", cases); err != nil {
		t.Fatal(err)
	}
}
