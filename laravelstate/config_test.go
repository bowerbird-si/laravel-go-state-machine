package laravelstate

import (
	"bytes"
	"context"
	sm "github.com/bowerbird-si/laravel-go-state-machine"
	"go.laravel.com/console"
	"strings"
	"testing"
)

func TestModelAndCommand(t *testing.T) {
	type Model struct{ Status sm.State }
	post := new(Model)
	store := Attribute[Model]{Model: post, Read: func(v *Model) (sm.Marking, error) { return v.Status.Load() }, Write: func(v *Model, m sm.Marking, c sm.Context) error { return v.Status.Save(m, c) }}
	d := sm.Definition{Transitions: []sm.Transition{sm.Move("publish", "draft", "live")}}
	w, err := sm.New(d, "article", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = w.Apply(store, "publish", nil); err != nil || post.Status != "live" {
		t.Fatal(err, post)
	}
	var b bytes.Buffer
	c := console.New(nil, &b, &b)
	c.Args = []string{"article", "mermaid"}
	cmd := Dump{Config: Config{"article": {Definition: d, Machine: true}}}
	if err = cmd.Run(context.Background(), c); err != nil || !strings.Contains(b.String(), "publish") {
		t.Fatal(err, b.String())
	}
}
