package statemachine_test

import (
	"fmt"

	sm "github.com/bowerbird-si/laravel-go-state-machine"
)

func Example() {
	net := sm.Definition{Transitions: []sm.Transition{sm.Move("approve", "draft", "live")}}
	workflow, err := sm.New(net, "article", nil, nil)
	if err != nil {
		panic(err)
	}
	var article sm.State
	if _, err := workflow.Apply(&article, "approve", nil); err != nil {
		panic(err)
	}
	fmt.Println(article)
	// Output: live
}
