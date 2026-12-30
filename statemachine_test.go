package statemachine

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestBuilder(t *testing.T) {
	b := new(Builder).AddPlace("draft", "draft").AddTransition(Move("publish", "draft", "live"))
	d, err := b.Build()
	if err != nil || len(d.Places) != 2 || d.Initial[0] != "draft" {
		t.Fatal(d, err)
	}
	if _, err = b.Clear().SetInitialPlaces("gone").Build(); err == nil {
		t.Fatal("missing initial accepted")
	}
	if _, err = (Definition{Transitions: []Transition{{From: []Arc{{"a", 0}}}}}).Build(); err == nil {
		t.Fatal("zero weight accepted")
	}
	if _, err = (Definition{Transitions: []Transition{{From: make([]Arc, 257), To: make([]Arc, 257)}}}).Build(); err == nil {
		t.Fatal("arc limit")
	}
}
func TestMarking(t *testing.T) {
	var m Marking
	if m.Unmark("a", 1) == nil || m.Mark("a", 0) == nil || m.Mark("a", math.MaxInt64) != nil || m.Mark("a", 1) == nil || m.Unmark("a", math.MaxInt64) != nil || m.Has("a") {
		t.Fatal(m)
	}
}
func TestRegistry(t *testing.T) {
	var s State
	w, err := NewStateMachine(Definition{Transitions: []Transition{Move("go", "a", "b")}}, "one", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	var r Registry
	r.AddWorkflow(w, InstanceOf[*State])
	if !r.Has(&s, "one") || len(r.All(s)) != 0 {
		t.Fatal("strategy")
	}
	if v, err := r.Get(&s, "one"); err != nil || v != w {
		t.Fatal(err)
	}
	r.AddWorkflow(w, InstanceOf[*State])
	if _, err = r.Get(&s, ""); err == nil {
		t.Fatal("ambiguous")
	}
}
func TestGuards(t *testing.T) {
	d := Definition{Transitions: []Transition{Move("go", "a", "b"), Move("go", "b", "a")}}
	for _, list := range [][]string{{"!workflow.guard"}, {"!workflow.enter", "workflow.leave"}} {
		if _, err := New(d, "w", nil, list); err == nil {
			t.Fatal(list)
		}
	}
	var s State
	w, err := New(d, "w", func(n string, e *Event) error {
		if n == "workflow.guard" {
			e.SetBlocked(true, "stop")
		}
		return nil
	}, []string{})
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := w.Can(&s, "go"); ok || err != nil {
		t.Fatal(err)
	}
	if tr, err := w.GetEnabledTransition(&s, "go"); tr != nil || err != nil {
		t.Fatal(err)
	}
	if b, err := w.BuildTransitionBlockerList(&s, "go"); err != nil || !b.Has(Unknown) {
		t.Fatal(b, err)
	}
	var te *TransitionError
	if _, err = w.Apply(&s, "missing", nil); !errors.As(err, &te) {
		t.Fatal(err)
	}
	if _, err = EventName("guard", "", "go"); err == nil {
		t.Fatal("missing name")
	}
}
func TestAudit(t *testing.T) {
	var log []string
	w, err := New(Definition{Transitions: []Transition{Move("go", "a", "b")}}, "one", Audit(func(v string) { log = append(log, v) }), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = w.Apply(new(State), "go", nil); err != nil || len(log) != 3 || !strings.HasPrefix(log[1], "Transition") {
		t.Fatal(err, log)
	}
}

func TestOrderedFanOut(t *testing.T) {
	for _, n := range []int{256, 512, 1024} {
		var d Definition
		for i := range n {
			d.Transitions = append(d.Transitions, Move(fmt.Sprintf("go%d", i), "a", "b"))
		}
		w, err := New(d, "choice", nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if ts, err := w.GetEnabledTransitions(new(State)); err != nil || len(ts) != n {
			t.Fatal(err, len(ts))
		}
	}
	if _, err := (Definition{Places: []string{strings.Repeat("a", 65537)}}).Build(); err == nil {
		t.Fatal("text limit")
	}
}
