package statemachine

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

// Version identifies the module release.
const Version = "0.1.0"

// Arc connects a place to a transition, for example Arc{"draft",1}.
type Arc struct {
	Place  string
	Weight int64
}

// Transition consumes From and produces To. Equal names are allowed.
type Transition struct {
	Name     string
	From, To []Arc
	Meta     Metadata
}

// Move creates a unit transition, for example Move("send","draft","sent").
func Move(name, from, to string) Transition {
	return Transition{Name: name, From: []Arc{{from, 1}}, To: []Arc{{to, 1}}}
}

// Metadata preserves the order of Symfony metadata when dumping.
type Metadata [][2]string

// Get reads a key such as "label", returning fallback when absent.
func (m Metadata) Get(key, fallback string) string {
	for _, p := range m {
		if p[0] == key {
			return p[1]
		}
	}
	return fallback
}

// Definition is an ordered net. Call Build before use.
type Definition struct {
	Places, Initial []string
	Transitions     []Transition
	Meta            Metadata
	PlaceMeta       map[string]Metadata
	known           map[string]bool
}

// Builder collects places and transitions before Build.
type Builder struct{ Definition }

// AddPlace appends one or more places.
func (b *Builder) AddPlace(p ...string) *Builder { b.Places = append(b.Places, p...); return b }

// AddTransition appends transitions in firing order.
func (b *Builder) AddTransition(t ...Transition) *Builder {
	b.Transitions = append(b.Transitions, t...)
	return b
}

// SetInitialPlaces replaces the initial marking.
func (b *Builder) SetInitialPlaces(p ...string) *Builder { b.Initial = p; return b }

// Clear resets the builder including metadata.
func (b *Builder) Clear() *Builder { *b = Builder{}; return b }

// Build infers missing places and defaults to the first place.
func (d Definition) Build() (Definition, error) {
	p := d.Places
	d.known = map[string]bool{}
	add := func(s string) {
		if !d.known[s] {
			d.Places = append(d.Places, s)
			d.known[s] = true
		}
	}
	if len(p)+len(d.Transitions)+len(d.Initial) > 16384 {
		return d, errors.New("definition exceeds 16384 entries")
	}
	if err := d.checkSize(); err != nil {
		return d, err
	}
	d.Places = nil
	for _, s := range p {
		add(s)
	}
	work := 0
	for _, t := range d.Transitions {
		if len(t.From)+len(t.To) > 16384 {
			return d, errors.New("too many arcs")
		}
		work += len(t.From) + len(t.To) + len(t.From)*len(t.To)
		if work > 65536 {
			return d, errors.New("definition exceeds 65536 arc operations")
		}
		for _, side := range [][]Arc{t.From, t.To} {
			for _, a := range side {
				if a.Weight < 1 {
					return d, diagnostic("The weight must be greater than 0, %d given.", a.Weight)
				}
				if a.Place == "" {
					return d, diagnostic("The place name cannot be empty.")
				}
				add(a.Place)
			}
		}
	}
	if len(d.Initial) == 0 && len(d.Places) > 0 {
		d.Initial = []string{d.Places[0]}
	}
	for _, s := range d.Initial {
		if !d.known[s] {
			return d, diagnostic("Place \"%s\" cannot be the initial place as it does not exist.", s)
		}
	}
	return d, nil
}

// Context carries application data and workflow_disable_*_event flags.
type Context map[string]any

// Marking stores the tokens and the final transition context.
type Marking struct {
	Places  map[string]int64
	Context Context
	order   []string
}

// Mark adds positive tokens, for example m.Mark("draft",1).
func (m *Marking) Mark(p string, n int64) error {
	if n < 1 {
		return diagnostic("The number of tokens must be greater than 0, \"%d\" given.", n)
	}
	if m.Places == nil {
		m.Places = map[string]int64{}
	}
	if m.Places[p] > math.MaxInt64-n {
		return errors.New("token count overflow")
	}
	if m.Places[p] == 0 {
		m.order = append(m.order, p)
	}
	m.Places[p] += n
	return nil
}

// Unmark removes tokens and drops an empty place.
func (m *Marking) Unmark(p string, n int64) error {
	if n < 1 {
		return diagnostic("The number of tokens must be greater than 0, \"%d\" given.", n)
	}
	v := m.Places[p]
	if v == 0 {
		return diagnostic("The place \"%s\" is not marked.", p)
	}
	if v < n {
		return diagnostic("The place \"%s\" could not contain a negative token number: \"%d\" (initial) - \"%d\" (nbToken) = \"%d\".", p, v, n, v-n)
	}
	if v == n {
		delete(m.Places, p)
		m.order = slices.DeleteFunc(m.order, func(s string) bool { return s == p })
	} else {
		m.Places[p] -= n
	}
	return nil
}

// marked lists the places in marking order, then any set directly in Places.
func (m Marking) marked() []string {
	out := slices.DeleteFunc(slices.Clone(m.order), func(p string) bool { _, ok := m.Places[p]; return !ok })
	if len(out) == len(m.Places) {
		return out
	}
	seen := map[string]bool{}
	for _, p := range out {
		seen[p] = true
	}
	for _, p := range slices.Sorted(maps.Keys(m.Places)) {
		if !seen[p] {
			out = append(out, p)
		}
	}
	return out
}
func (m Marking) copy() Marking {
	return Marking{maps.Clone(m.Places), maps.Clone(m.Context), slices.Clone(m.order)}
}

// Store loads and saves a subject's marking.
type Store interface {
	Load() (Marking, error)
	Save(Marking, Context) error
}

// Load returns an independent snapshot of a memory marking.
func (m *Marking) Load() (Marking, error) { return m.copy(), nil }

// Save replaces the memory marking.
func (m *Marking) Save(v Marking, c Context) error {
	*m = v.copy()
	m.Context = maps.Clone(c)
	return nil
}

// State stores a single place, for example var state State.
type State string

// Load gives a nonempty state one token.
func (s *State) Load() (Marking, error) {
	var m Marking
	if *s != "" {
		return m, m.Mark(string(*s), 1)
	}
	return m, nil
}

// Save selects the first marked place.
func (s *State) Save(m Marking, _ Context) error {
	*s = ""
	if p := m.marked(); len(p) > 0 {
		*s = State(p[0])
	}
	return nil
}

// Symfony transition blocker codes.
const (
	BlockedByMarking    = "19beefc8-6b1e-4716-9d07-a39bd6d16e34"
	BlockedByExpression = "326a1e9c-0c12-11e8-ba89-0ed5f89f718b"
	Unknown             = "e8b5bbb9-5913-4b98-bfa6-65dbd228a82a"
)

// Blocker explains a refused transition.
type Blocker struct {
	Code, Message string
	Parameters    Context
}

// Blockers is an ordered list of reasons.
type Blockers []Blocker

// Has reports whether a code occurs in the list.
func (b Blockers) Has(code string) bool {
	return slices.ContainsFunc(b, func(v Blocker) bool { return v.Code == code })
}

// TransitionError retains the context and blockers for errors.As.
type TransitionError struct {
	Name, Workflow string
	Context        Context
	Blockers       Blockers
}

// Error provides Symfony's exception text.
func (e *TransitionError) Error() string {
	if len(e.Blockers) == 0 {
		return fmt.Sprintf("Transition \"%s\" is not defined for workflow \"%s\".", e.Name, e.Workflow)
	}
	return fmt.Sprintf("Cannot apply transition \"%s\" on workflow \"%s\".", e.Name, e.Workflow)
}

// Event is dispatched at the global, workflow and detail levels.
type Event struct {
	Subject    Store
	Marking    Marking
	Transition *Transition
	Context    Context
	Blockers   Blockers
	Workflow   *Workflow
}

// SetBlocked adds an unknown blocker or clears all blockers.
func (e *Event) SetBlocked(block bool, msg string) {
	if !block {
		e.Blockers = nil
		return
	}
	if msg == "" {
		msg = "The transition has been blocked by a guard."
	}
	e.Blockers = append(e.Blockers, Blocker{Unknown, msg, nil})
}

// Dispatcher receives an event name such as workflow.guard.
type Dispatcher func(string, *Event) error

// Workflow executes a definition with an optional event filter.
type Workflow struct {
	Definition Definition
	Name       string
	Dispatch   Dispatcher
	events     []string
}

// New builds a workflow. A nil filter enables all events.
func New(d Definition, name string, dispatch Dispatcher, events []string) (*Workflow, error) {
	d, err := d.Build()
	if err != nil {
		return nil, err
	}
	if name == "" {
		name = "unnamed"
	}
	for _, v := range events {
		if strings.HasPrefix(v, "!") != strings.HasPrefix(events[0], "!") {
			return nil, diagnostic("Cannot mix allow-list and block-list entries in $eventsToDispatch for workflow \"%s\": every entry must start with \"!\" (block-list mode) or none of them must (allow-list mode).", name)
		}
	}
	if slices.Contains(events, "!workflow.guard") {
		return nil, diagnostic("The \"workflow.guard\" event cannot be disabled in $eventsToDispatch for workflow \"%s\": it is always dispatched.", name)
	}
	return &Workflow{d, name, dispatch, slices.Clone(events)}, nil
}
func (w *Workflow) emit(kind string, s Store, m Marking, t *Transition, c Context) (*Event, error) {
	e := &Event{s, m, t, maps.Clone(c), nil, w}
	if e.Context == nil {
		e.Context = Context{}
	}
	if w.Dispatch == nil {
		return e, nil
	}
	key := "workflow." + kind
	if kind != "guard" {
		if c["workflow_disable_"+kind+"_event"] == true {
			return e, nil
		}
		if w.events != nil {
			block := len(w.events) > 0 && strings.HasPrefix(w.events[0], "!")
			if block && slices.Contains(w.events, "!"+key) || !block && !slices.Contains(w.events, key) {
				return e, nil
			}
		}
	}
	prefix := "workflow." + w.Name + "." + kind
	for _, n := range []string{key, prefix} {
		if err := w.Dispatch(n, e); err != nil {
			return e, err
		}
	}
	var names []string
	switch {
	case t == nil:
		names = w.Definition.Initial
	case kind == "leave" || kind == "enter" || kind == "entered":
		arcs := t.To
		if kind == "leave" {
			arcs = t.From
		}
		for _, a := range arcs {
			names = append(names, a.Place)
		}
	case kind == "announce":
		ts, err := w.GetEnabledTransitions(s)
		if err != nil {
			return e, err
		}
		for _, v := range ts {
			names = append(names, v.Name)
		}
	default:
		names = []string{t.Name}
	}
	for _, n := range names {
		if err := w.Dispatch(prefix+"."+n, e); err != nil {
			return e, err
		}
	}
	return e, nil
}

// GetMarking initializes an empty store and validates its places.
func (w *Workflow) GetMarking(s Store, c Context) (Marking, error) {
	m, err := s.Load()
	if err != nil {
		return m, err
	}
	if len(m.Places) == 0 {
		if len(w.Definition.Initial) == 0 {
			return m, diagnostic("The Marking is empty and there is no initial place for workflow \"%s\".", w.Name)
		}
		for _, p := range w.Definition.Initial {
			if err = m.Mark(p, 1); err != nil {
				return m, err
			}
		}
		if err = s.Save(m, nil); err != nil {
			return m, err
		}
		if len(c) == 0 {
			c = Context{"initial": true}
		}
		if _, err = w.emit("entered", s, m, nil, c); err != nil {
			return m, err
		}
	}
	for _, p := range m.marked() {
		n := m.Places[p]
		if !w.Definition.known[p] {
			msg := fmt.Sprintf("Place \"%s\" is not valid for workflow \"%s\".", p, w.Name)
			if len(w.Definition.Places) == 0 {
				msg += " It seems you forgot to add places to the current workflow."
			}
			return m, errors.New(msg)
		}
		if n < 1 {
			return m, diagnostic("The number of tokens must be greater than 0, \"%d\" given.", n)
		}
	}
	return m, nil
}
func (w *Workflow) check(s Store, m Marking, t *Transition) (Blockers, error) {
	// Only enabled transitions invoke guard listeners.
	for _, a := range t.From {
		if m.Places[a.Place] < a.Weight {
			return Blockers{{BlockedByMarking, "The marking does not enable the transition.", Context{"marking": m}}}, nil
		}
	}
	e, err := w.emit("guard", s, m, t, nil)
	return e.Blockers, err
}
func (w *Workflow) enabled(s Store, name *string) ([]*Transition, error) {
	m, err := w.GetMarking(s, nil)
	if err != nil {
		return nil, err
	}
	var out []*Transition
	for i := range w.Definition.Transitions {
		t := &w.Definition.Transitions[i]
		if name != nil && *name != t.Name {
			continue
		}
		b, err := w.check(s, m, t)
		if err != nil {
			return nil, err
		}
		if len(b) == 0 {
			out = append(out, t)
			if name != nil {
				break
			}
		}
	}
	return out, nil
}

// GetEnabledTransitions reports all currently enabled transitions.
func (w *Workflow) GetEnabledTransitions(s Store) ([]*Transition, error) { return w.enabled(s, nil) }

// GetEnabledTransition returns the first enabled match, or nil.
func (w *Workflow) GetEnabledTransition(s Store, name string) (*Transition, error) {
	ts, err := w.enabled(s, &name)
	if len(ts) == 0 {
		return nil, err
	}
	return ts[0], nil
}

// Can checks a name without applying it.
func (w *Workflow) Can(s Store, name string) (bool, error) {
	t, err := w.GetEnabledTransition(s, name)
	return t != nil, err
}

// BuildTransitionBlockerList prefers guard failures over missing tokens.
func (w *Workflow) BuildTransitionBlockerList(s Store, name string) (Blockers, error) {
	m, err := w.GetMarking(s, nil)
	if err != nil {
		return nil, err
	}
	var b Blockers
	for i := range w.Definition.Transitions {
		t := &w.Definition.Transitions[i]
		if name != t.Name {
			continue
		}
		b, err = w.check(s, m, t)
		if err != nil || !b.Has(BlockedByMarking) {
			return b, err
		}
	}
	if b == nil {
		return nil, &TransitionError{Name: name, Workflow: w.Name}
	}
	return b, nil
}

// Apply fires every matching transition approved against the original marking.
func (w *Workflow) Apply(s Store, name string, c Context) (Marking, error) {
	m, err := w.GetMarking(s, c)
	if err != nil {
		return m, err
	}
	var approved []*Transition
	var best Blockers
	for i := range w.Definition.Transitions {
		t := &w.Definition.Transitions[i]
		if t.Name != name {
			continue
		}
		b, err := w.check(s, m, t)
		if err != nil {
			return m, err
		}
		if len(b) == 0 {
			approved = append(approved, t)
		} else if best == nil || !b.Has(BlockedByMarking) {
			best = b
		}
	}
	if len(approved) == 0 {
		return m, &TransitionError{name, w.Name, c, best}
	}
	if int64(len(approved))*int64(len(w.Definition.Transitions)+len(w.Definition.Places)) > 1000000 {
		return m, errors.New("transition exceeds workflow work limit")
	}
	for _, t := range approved {
		if _, err = w.emit("leave", s, m, t, c); err != nil {
			return m, err
		}
		for _, a := range t.From {
			if err = m.Unmark(a.Place, a.Weight); err != nil {
				return m, err
			}
		}
		e, err := w.emit("transition", s, m, t, c)
		if err != nil {
			return m, err
		}
		c = e.Context
		if _, err = w.emit("enter", s, m, t, c); err != nil {
			return m, err
		}
		for _, a := range t.To {
			if err = m.Mark(a.Place, a.Weight); err != nil {
				return m, err
			}
		}
		if err = s.Save(m, c); err != nil {
			return m, err
		}
		for _, k := range []string{"entered", "completed", "announce"} {
			if _, err = w.emit(k, s, m, t, c); err != nil {
				return m, err
			}
		}
	}
	m.Context = c
	return m, nil
}

// NewStateMachine validates a single-state definition before use with State.
func NewStateMachine(d Definition, name string, dispatch Dispatcher, events []string) (*Workflow, error) {
	w, err := New(d, name, dispatch, events)
	if err != nil {
		return nil, err
	}
	if err = w.Definition.Validate(w.Name, true, true); err != nil {
		return nil, err
	}
	return w, nil
}

// EventName constructs a global, workflow or place/transition event name.
func EventName(kind, workflow, detail string) (string, error) {
	if workflow == "" {
		if detail != "" {
			return "", diagnostic("Missing workflow name.")
		}
		return "workflow." + kind, nil
	}
	n := "workflow." + workflow + "." + kind
	if detail != "" {
		n += "." + detail
	}
	return n, nil
}

// Has reports whether a place is marked.
func (m Marking) Has(p string) bool { return m.Places[p] > 0 }

// GetTokenCount returns zero for an absent place.
func (m Marking) GetTokenCount(p string) int64 { return m.Places[p] }

// checkSize charges repeated labels before any diagram expands a fan-out.
func (d Definition) checkSize() error {
	var total int64
	charge := func(s string, n int) bool {
		if len(s) > 65536 {
			return false
		}
		total += int64(len(s)) * int64(n)
		return total <= 8<<20
	}
	meta := func(m Metadata, n int) bool {
		if len(m) > 4096 {
			return false
		}
		for _, kv := range m {
			if !charge(kv[0], n) || !charge(kv[1], n) {
				return false
			}
		}
		return true
	}
	limit := errors.New("definition exceeds text budget")
	if !meta(d.Meta, 1) || len(d.PlaceMeta) > 16384 {
		return limit
	}
	for k, m := range d.PlaceMeta {
		if !charge(k, 1) || !meta(m, 1) {
			return limit
		}
	}
	for _, v := range [][]string{d.Places, d.Initial} {
		for _, p := range v {
			if !charge(p, 1) {
				return limit
			}
		}
	}
	for _, t := range d.Transitions {
		if len(t.From)+len(t.To) > 16384 {
			return limit
		}
		n := 1 + len(t.From)*len(t.To)
		if !charge(t.Name, n) || !meta(t.Meta, n) {
			return limit
		}
		for _, a := range t.From {
			if !charge(a.Place, 1+len(t.To)) {
				return limit
			}
		}
		for _, a := range t.To {
			if !charge(a.Place, 1+len(t.From)) {
				return limit
			}
		}
	}
	return nil
}

// Diagnostic preserves the wording of a Symfony exception.
type Diagnostic string

// Error returns the complete upstream message.
func (d Diagnostic) Error() string { return string(d) }

func diagnostic(format string, values ...any) error {
	return Diagnostic(fmt.Sprintf(format, values...))
}
