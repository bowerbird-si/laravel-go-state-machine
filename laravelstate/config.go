// Package laravelstate connects the workflow registry to Laravel for Go.
package laravelstate

import (
	"context"
	"fmt"
	sm "github.com/bowerbird-si/laravel-go-state-machine"
	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/event"
	"io"
)

// Config lists named definitions in the application's config/workflows.go.
type Config map[string]Entry

// Entry configures one registry entry.
type Entry struct {
	Definition sm.Definition
	Machine    bool
	Events     []string
	Supports   sm.Support
}

// Event is delivered through Laravel. Use ListenAtDispatch for guards.
type Event struct {
	Name  string
	Event *sm.Event
}

// Register installs the workflow configuration and workflow:dump command.
func (c Config) Register(app *laravel.Registrar) error {
	for name, v := range c {
		d, err := v.Definition.Build()
		if err != nil {
			return err
		}
		if err = d.Validate(name, v.Machine, v.Machine); err != nil {
			return err
		}
		if _, err = sm.New(d, name, nil, v.Events); err != nil {
			return err
		}
	}
	app.Services(&c)
	app.Commands(Dump{Config: c})
	return nil
}

// From creates a registry bound to the current request context.
func From(ctx context.Context) (*sm.Registry, error) {
	c := laravel.ServicesOf[*Config](ctx)
	r := new(sm.Registry)
	for name, v := range *c {
		w, err := sm.New(v.Definition, name, func(n string, e *sm.Event) error { return event.Dispatch(ctx, Event{n, e}) }, v.Events)
		if err != nil {
			return nil, err
		}
		f := v.Supports
		if f == nil {
			f = func(*sm.Workflow, any) bool { return true }
		}
		r.AddWorkflow(w, f)
	}
	return r, nil
}

// Dump renders one configured definition to stdout.
type Dump struct{ Config Config }

// Name identifies the Artisan command.
func (Dump) Name() string { return "workflow:dump" }

// Description is shown by the command list.
func (Dump) Description() string { return "Print a workflow diagram" }

// Arguments accepts a name and optional format.
func (Dump) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "workflow", Required: true}, {Name: "format"}}
}

// Run writes diagram source without invoking a renderer.
func (d Dump) Run(_ context.Context, c *console.Console) error {
	if len(c.Args) == 0 {
		return fmt.Errorf("provide a workflow name")
	}
	v, ok := d.Config[c.Args[0]]
	if !ok {
		return fmt.Errorf("unknown workflow %q", c.Args[0])
	}
	f := "graphviz"
	if v.Machine {
		f = "stategraph"
	}
	if len(c.Args) > 1 {
		f = c.Args[1]
	}
	out, err := v.Definition.Dump(f, sm.Marking{}, sm.DumpOptions{Machine: v.Machine})
	if err != nil {
		return err
	}
	_, err = io.WriteString(c.Stdout(), out)
	return err
}

// Attribute binds a model field without taking ownership of database writes.
type Attribute[T any] struct {
	Model *T
	Read  func(*T) (sm.Marking, error)
	Write func(*T, sm.Marking, sm.Context) error
}

// Load reads the attribute.
func (a Attribute[T]) Load() (sm.Marking, error) { return a.Read(a.Model) }

// Save updates the model in memory.
func (a Attribute[T]) Save(m sm.Marking, c sm.Context) error { return a.Write(a.Model, m, c) }
