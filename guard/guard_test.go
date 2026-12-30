package guard

import (
	sm "github.com/bowerbird-si/laravel-go-state-machine"
	"testing"
)

func TestExpression(t *testing.T) {
	f, err := Expression("send", "score >= 4", func(*sm.Event) map[string]any { return map[string]any{"score": 3} })
	if err != nil {
		t.Fatal(err)
	}
	e := &sm.Event{Transition: &sm.Transition{Name: "send"}}
	if err = f("workflow.guard", e); err != nil || !e.Blockers.Has(sm.BlockedByExpression) {
		t.Fatal(err, e.Blockers)
	}
}
