// Package guard evaluates Symfony ExpressionLanguage transition guards.
package guard

import (
	el "github.com/bowerbird-si/laravel-go-expression-language"
	sm "github.com/bowerbird-si/laravel-go-state-machine"
)

// Expression checks a trusted expression on a named transition, for example "subject.score > 5".
func Expression(transition, source string, variables func(*sm.Event) map[string]any) (sm.Dispatcher, error) {
	if variables == nil {
		variables = func(e *sm.Event) map[string]any { return map[string]any{"subject": e.Subject} }
	}
	engine, err := el.New()
	if err != nil {
		return nil, err
	}
	return func(name string, e *sm.Event) error {
		if name != "workflow.guard" || e.Transition == nil || e.Transition.Name != transition {
			return nil
		}
		result, err := engine.Evaluate("!!("+source+")", variables(e))
		if err != nil {
			return err
		}
		if result != true {
			e.Blockers = append(e.Blockers, sm.Blocker{Code: sm.BlockedByExpression, Message: "The expression blocks the transition.", Parameters: sm.Context{"expression": source}})
		}
		return nil
	}, nil
}
