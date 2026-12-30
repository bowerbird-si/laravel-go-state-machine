package statemachine

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"reflect"
	"testing"
)

type scenario struct {
	Places, Initial   []string
	Spec              []Transition
	PM                map[string]Metadata
	WM                Metadata
	Single            bool
	Events            []string
	Validation, Dumps []string
	Direction         string
	Steps             []struct {
		Name, Deny, Error string
		Ctx               Context
		Enabled, Codes    []string
		Marking           map[string]int64
		Log               []any
	}
}

func TestPHP(t *testing.T) {
	if file := os.Getenv("NETS"); file != "" {
		f, err := os.Open(file)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		dec := json.NewDecoder(f)
		for i := 1; ; i++ {
			var c scenario
			err := dec.Decode(&c)
			if errors.Is(err, io.EOF) {
				if i < 2001 {
					t.Fatal("short corpus")
				}
				break
			}
			if err != nil {
				t.Fatal(err)
			}
			compare(t, c, i)
		}
		return
	}
	b, err := os.ReadFile("testdata/conformance/nets.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Seed int
			Out  scenario
		}
	}
	if err = json.Unmarshal(b, &fixture); err != nil {
		t.Fatal(err)
	}
	if len(fixture.Cases) == 0 {
		t.Fatal("empty fixture")
	}
	for _, c := range fixture.Cases {
		compare(t, c.Out, c.Seed)
	}
}
func compare(t *testing.T, c scenario, seed int) {
	t.Helper()
	var log []any
	var deny string
	dispatch := func(name string, e *Event) error {
		var tr any
		if e.Transition != nil {
			tr = e.Transition.Name
		}
		if name == "workflow.guard" && tr == deny {
			e.SetBlocked(true, "denied")
		}
		if name == "workflow.transition" {
			e.Context["via"] = "listener"
		}
		ctx := maps.Clone(e.Context)
		if ctx == nil {
			ctx = Context{}
		}
		log = append(log, []any{name, tr, maps.Clone(e.Marking.Places), ctx})
		return nil
	}
	d := Definition{Places: c.Places, Initial: c.Initial, Transitions: c.Spec, Meta: c.WM, PlaceMeta: c.PM}
	w, err := New(d, "net", dispatch, c.Events)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range c.Validation {
		msg := ""
		if err = d.Validate("net", i > 0, i == 2); err != nil {
			msg = err.Error()
		}
		if want != msg {
			t.Fatalf("%d validation %d %q != %q", seed, i, msg, want)
		}
	}
	var s Store = &Marking{}
	if c.Single {
		s = new(State)
	}
	var m Marking
	for i, step := range c.Steps {
		log = []any{}
		deny = step.Deny
		_, err = w.Apply(s, step.Name, step.Ctx)
		msg := ""
		codes := []string{}
		if err != nil {
			msg = err.Error()
			var te *TransitionError
			if errors.As(err, &te) {
				for _, b := range te.Blockers {
					codes = append(codes, b.Code)
				}
			}
		}
		ts, err := w.GetEnabledTransitions(s)
		if err != nil {
			t.Fatal(err)
		}
		names := []string{}
		for _, v := range ts {
			names = append(names, v.Name)
		}
		m, err = w.GetMarking(s, nil)
		if err != nil {
			t.Fatal(err)
		}
		data, err := json.Marshal(log)
		if err != nil {
			t.Fatal(err)
		}
		var got []any
		if err = json.Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if msg != step.Error || !reflect.DeepEqual(codes, step.Codes) || !reflect.DeepEqual(names, step.Enabled) || !maps.Equal(m.Places, step.Marking) || !reflect.DeepEqual(got, step.Log) {
			t.Fatalf("seed %d step %d: %s %v %v %v %s want %+v", seed, i, msg, codes, names, m.Places, data, step)
		}
	}
	for i, f := range []string{"graphviz", "stategraph", "mermaid", "mermaid", "plantuml", "plantuml"} {
		got, err := d.Dump(f, m, DumpOptions{Direction: c.Direction, WithMetadata: true, Label: "Flow", Title: "Demo", Machine: i%2 == 1})
		if err != nil {
			t.Fatal(err)
		}
		if got != c.Dumps[i] {
			t.Fatal(fmt.Sprintf("seed %d %s\n%s\nwant\n%s", seed, f, got, c.Dumps[i]))
		}
	}
}
