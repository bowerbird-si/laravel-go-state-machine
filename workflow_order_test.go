package statemachine

import "testing"

func TestUnknownPlaceOrder(t *testing.T) {
	d := Definition{Places: []string{"a"}}
	w, err := New(d, "wf", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	for range 50 {
		var m Marking
		for _, p := range []string{"z", "a", "b"} {
			if err := m.Mark(p, 1); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := w.GetMarking(&m, nil); err == nil || err.Error() != `Place "z" is not valid for workflow "wf".` {
			t.Fatalf("got %v", err)
		}
		var s State
		if err := s.Save(Marking{Places: map[string]int64{"y": 1, "x": 1}}, nil); err != nil || s != "x" {
			t.Fatalf("got %q, %v", s, err)
		}
	}
}
