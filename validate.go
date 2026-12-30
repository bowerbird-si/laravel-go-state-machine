package statemachine

import (
	"fmt"
	"reflect"
	"strings"
)

// Validate checks Symfony's workflow or state machine rules.
func (d Definition) Validate(name string, single, machine bool) error {
	seen := map[[2]string]bool{}
	for _, t := range d.Transitions {
		if machine {
			if len(t.To) != 1 {
				return diagnostic("A transition in StateMachine can only have one output. But the transition \"%s\" in StateMachine \"%s\" has %d outputs.", t.Name, name, len(t.To))
			}
			for _, a := range t.From {
				if a.Weight > 1 {
					return diagnostic("A transition in StateMachine can only have arc with weight equals to one. But the transition \"%s\" in StateMachine \"%s\" has an arc from \"%s\" to the transition with a weight equals to %d.", t.Name, name, a.Place, a.Weight)
				}
			}
			if len(t.From) != 1 {
				return diagnostic("A transition in StateMachine can only have one input. But the transition \"%s\" in StateMachine \"%s\" has %d inputs.", t.Name, name, len(t.From))
			}
			if a := t.To[0]; a.Weight != 1 {
				return diagnostic("A transition in StateMachine can only have arc with weight equals to one. But the transition \"%s\" in StateMachine \"%s\" has an arc from the transition to \"%s\" with a weight equals to %d.", t.Name, name, a.Place, a.Weight)
			}
		}
		for _, a := range t.From {
			k := [2]string{a.Place, t.Name}
			if seen[k] {
				if machine {
					return diagnostic("A transition from a place/state must have an unique name. Multiple transitions named \"%s\" from place/state \"%s\" were found on StateMachine \"%s\".", t.Name, a.Place, name)
				}
				return diagnostic("All transitions for a place must have an unique name. Multiple transitions named \"%s\" where found for place \"%s\" in workflow \"%s\".", t.Name, a.Place, name)
			}
			seen[k] = true
		}
	}
	if machine {
		if len(d.Initial) > 1 {
			return diagnostic("The state machine \"%s\" cannot store many places. But the definition has %d initial places. Only one is supported.", name, len(d.Initial))
		}
		return nil
	}
	if !single {
		return nil
	}
	for _, t := range d.Transitions {
		if len(t.To) > 1 {
			return diagnostic("The marking store of workflow \"%s\" cannot store many places. But the transition \"%s\" has too many output (%d). Only one is accepted.", name, t.Name, len(t.To))
		}
		for _, a := range t.From {
			if a.Weight > 1 {
				return diagnostic("The marking store of workflow \"%s\" cannot store many places. But the transition \"%s\" has an arc from place \"%s\" with a weight of %d.", name, t.Name, a.Place, a.Weight)
			}
		}
		for _, a := range t.To {
			if a.Weight > 1 {
				return diagnostic("The marking store of workflow \"%s\" cannot store many places. But the transition \"%s\" has an arc to place \"%s\" with a weight of %d.", name, t.Name, a.Place, a.Weight)
			}
		}
	}
	if len(d.Initial) > 1 {
		return diagnostic("The marking store of workflow \"%s\" cannot store many places. But the definition has %d initial places. Only one is supported.", name, len(d.Initial))
	}
	return nil
}

// Support is a registry predicate.
type Support func(*Workflow, any) bool

// InstanceOf matches subjects with the given Go type.
func InstanceOf[T any](_ *Workflow, v any) bool { _, ok := v.(T); return ok }

// Registry keeps workflows in registration order.
type Registry struct{ items []entry }
type entry struct {
	w        *Workflow
	supports Support
}

// AddWorkflow registers a workflow and its subject predicate.
func (r *Registry) AddWorkflow(w *Workflow, f Support) { r.items = append(r.items, entry{w, f}) }

// All returns workflows supporting v.
func (r *Registry) All(v any) []*Workflow { return r.matches(v, "", false) }
func (r *Registry) matches(v any, name string, first bool) []*Workflow {
	var out []*Workflow
	for _, it := range r.items {
		if (name == "" || it.w.Name == name) && it.supports(it.w, v) {
			out = append(out, it.w)
			if first {
				break
			}
		}
	}
	return out
}

// Has checks for any supporting workflow, even when ambiguous.
func (r *Registry) Has(v any, name string) bool { return len(r.matches(v, name, true)) > 0 }

// Get resolves one workflow. An empty name allows any workflow.
func (r *Registry) Get(v any, name string) (*Workflow, error) {
	ws := r.matches(v, name, false)
	switch len(ws) {
	case 0:
		return nil, diagnostic("Unable to find a workflow for class \"%T\".", v)
	case 1:
		return ws[0], nil
	}
	var names []string
	for _, w := range ws {
		names = append(names, w.Name)
	}
	return nil, diagnostic("Too many workflows (%s) match this subject (%T); set a different name on each and use the second (name) argument of this method.", strings.Join(names, ", "), v)
}

// Audit logs global leave, transition and enter events.
func Audit(log func(string)) Dispatcher {
	return func(name string, e *Event) error {
		if e.Transition == nil {
			return nil
		}
		write := func(verb, object string) {
			log(fmt.Sprintf("%s \"%s\" for subject of class \"%s\" in workflow \"%s\".", verb, object, reflect.TypeOf(e.Subject), e.Workflow.Name))
		}
		switch name {
		case "workflow.leave":
			for _, a := range e.Transition.From {
				write("Leaving", a.Place)
			}
		case "workflow.enter":
			for _, a := range e.Transition.To {
				write("Entering", a.Place)
			}
		case "workflow.transition":
			write("Transition", e.Transition.Name)
		}
		return nil
	}
}
