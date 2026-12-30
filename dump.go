package statemachine

import (
	"crypto/sha1"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// DumpOptions configures Graphviz, Mermaid and PlantUML output.
type DumpOptions struct {
	Label, Title, Name, Direction string
	WithMetadata, Machine         bool
	Graph, Node, Edge, Skin       Metadata
	Groups                        map[string]Metadata
	Listeners                     map[int][]string
}

// Dump returns graphviz, stategraph, mermaid or plantuml source.
func (d Definition) Dump(format string, m Marking, o DumpOptions) (string, error) {
	d, err := d.Build()
	if err != nil {
		return "", err
	}
	switch format {
	case "graphviz", "stategraph":
		return d.dot(m, o, format == "stategraph"), nil
	case "mermaid":
		if o.Direction == "" {
			o.Direction = "LR"
		}
		if !slices.Contains([]string{"TB", "TD", "BT", "RL", "LR"}, o.Direction) {
			return "", fmt.Errorf("Direction \"%s\" is not valid, valid directions are: \"TB, TD, BT, RL, LR\".", o.Direction)
		}
		return d.mermaid(m, o), nil
	case "plantuml":
		return d.plant(m, o), nil
	default:
		return "", fmt.Errorf("unknown diagram format %q", format)
	}
}
func (m Metadata) has(k string) bool {
	return slices.ContainsFunc(m, func(p [2]string) bool { return p[0] == k })
}
func (m Metadata) merge(extra Metadata) Metadata {
	out := slices.Clone(m)
	idx := map[string]int{}
	for i, p := range m {
		idx[p[0]] = i
	}
	for _, p := range extra {
		if i, ok := idx[p[0]]; ok {
			out[i] = p
		} else {
			idx[p[0]] = len(out)
			out = append(out, p)
		}
	}
	return out
}
func attrs(m Metadata, escape bool) string {
	var b strings.Builder
	for _, p := range m {
		v := p[1]
		if escape {
			v = slash(v)
		}
		fmt.Fprintf(&b, " %s=\"%s\"", p[0], v)
	}
	return b.String()
}
func slash(s string) string {
	return strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "'", "\\'", "\x00", "\\0").Replace(s)
}
func xml(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "'", "&apos;", "\"", "&quot;", "\\", "\\\\").Replace(s)
}
func label(s string, m Metadata, workflow, with bool) string {
	if workflow && !with {
		if s == "" {
			return ""
		}
		return "\"" + slash(s) + "\""
	}
	var lines []string
	if !workflow || s != "" {
		lines = append(lines, "<B>"+xml(s)+"</B>")
	}
	if with {
		for _, p := range m {
			if p[0] == "description" || p[0] == "bg_color" || (!workflow && p[0] == "label") {
				continue
			}
			lines = append(lines, xml(p[0])+": "+xml(p[1]))
		}
		if m.has("description") {
			lines = append(lines, "<I>"+xml(m.Get("description", ""))+"</I>")
		}
	}
	if len(lines) == 0 {
		return ""
	}
	return "<" + strings.Join(lines, "<BR/>") + ">"
}
func dotID(s string) string { return fmt.Sprintf("%x", sha1.Sum([]byte(s))) }
func (d Definition) dot(m Marking, o DumpOptions, machine bool) string {
	var b, edges strings.Builder
	graph := Metadata{{"ratio", "compress"}, {"rankdir", "LR"}}.merge(o.Graph)
	base := Metadata{{"fontsize", "9"}, {"fontname", "Arial"}, {"color", "#333333"}}
	node := base.merge(Metadata{{"fillcolor", "lightblue"}, {"fixedsize", "false"}, {"width", "1"}}).merge(o.Node)
	edge := base.merge(Metadata{{"arrowhead", "normal"}, {"arrowsize", "0.5"}}).merge(o.Edge)
	l := label(o.Label, d.Meta, true, o.WithMetadata)
	if l != "" {
		l = " label=" + l
	}
	fmt.Fprintf(&b, "digraph workflow {\n %s%s\n  node [%s];\n  edge [%s];\n\n", attrs(graph, false), l, attrs(node, false)[1:], attrs(edge, false)[1:])
	ids := map[string]string{}
	for _, p := range d.Places {
		ids[p] = "place_" + dotID(p)
		meta := d.PlaceMeta[p]
		var a Metadata
		if slices.Contains(d.Initial, p) {
			a = append(a, [2]string{"style", "filled"})
		}
		if m.Places[p] > 0 {
			a = append(a, [2]string{"color", "#FF0000"}, [2]string{"shape", "doublecircle"})
		}
		if meta.has("bg_color") {
			a = a.merge(Metadata{{"style", "filled"}, {"fillcolor", meta.Get("bg_color", "")}})
		}
		fmt.Fprintf(&b, "  %s [label=%s, shape=circle%s];\n", ids[p], label(meta.Get("label", p), meta, false, o.WithMetadata), attrs(a, true))
	}
	var order []string
	groups := map[string][]string{}
	for i, t := range d.Transitions {
		name := t.Meta.Get("label", t.Name)
		if machine {
			var a Metadata
			for _, k := range [][2]string{{"color", "fontcolor"}, {"arrow_color", "color"}} {
				if t.Meta.has(k[0]) {
					a = append(a, [2]string{k[1], t.Meta.Get(k[0], "")})
				}
			}
			for _, f := range t.From {
				for _, to := range t.To {
					if groups[f.Place] == nil {
						order = append(order, f.Place)
					}
					groups[f.Place] = append(groups[f.Place], fmt.Sprintf("  %s -> %s [label=\"%s\" style=\"solid\"%s];\n", ids[f.Place], ids[to.Place], slash(name), attrs(a, true)))
				}
			}
			continue
		}
		id := "transition_" + dotID(strconv.Itoa(i))
		a := Metadata{{"shape", "box"}, {"regular", "1"}}
		if t.Meta.has("bg_color") {
			a = append(a, [2]string{"style", "filled"}, [2]string{"fillcolor", t.Meta.Get("bg_color", "")})
		}
		var meta Metadata
		if o.WithMetadata {
			meta = slices.Clone(t.Meta)
		}
		for j, v := range o.Listeners[i] {
			meta = append(meta, [2]string{fmt.Sprintf("Listener #%d", j), v})
		}
		fmt.Fprintf(&b, "  %s [label=%s,%s];\n", id, label(name, meta, false, true), attrs(a, true))
		for side, arcs := range [][]Arc{t.From, t.To} {
			for _, a := range arcs {
				src, dst := ids[a.Place], id
				if side == 1 {
					src, dst = dst, src
				}
				w := ""
				if a.Weight > 1 {
					w = fmt.Sprintf(",label=\"%d\"", a.Weight)
				}
				fmt.Fprintf(&edges, "  %s -> %s [style=\"solid\"%s];\n", src, dst, w)
			}
		}
	}
	for _, p := range order {
		for _, v := range groups[p] {
			b.WriteString(v)
		}
	}
	b.WriteString(edges.String())
	b.WriteString("}\n")
	return b.String()
}
func mer(s string) string {
	return "\"" + strings.NewReplacer("#", "#35;", "\"", "#quot;").Replace(s) + "\""
}
func (d Definition) mermaid(m Marking, o DumpOptions) string {
	out := []string{"graph " + o.Direction}
	ids := map[string]string{}
	style := func(id string, meta Metadata, marked bool) {
		var x []string
		if meta.has("bg_color") {
			x = append(x, "fill:"+meta.Get("bg_color", ""))
		}
		if marked {
			x = append(x, "stroke-width:4px")
		}
		if len(x) > 0 {
			out = append(out, "style "+id+" "+strings.Join(x, ","))
		}
	}
	for i, p := range d.Places {
		id := "place" + strconv.Itoa(i)
		ids[p] = id
		meta := d.PlaceMeta[p]
		s := meta.Get("label", p)
		if n := m.Places[p]; n > 1 {
			s += fmt.Sprintf(" (%d)", n)
		}
		shape := "((" + mer(s) + "))"
		if slices.Contains(d.Initial, p) {
			shape = "([" + mer(s) + "])"
		}
		out = append(out, id+shape)
		style(id, meta, m.Places[p] > 0)
	}
	seen := map[string]bool{}
	n := 0
	for i, t := range d.Transitions {
		if len(t.From) == 0 || len(t.To) == 0 {
			continue
		}
		id := "transition" + strconv.Itoa(i)
		s := mer(t.Meta.Get("label", t.Name))
		if !o.Machine {
			out = append(out, id+"["+s+"]")
			style(id, t.Meta, false)
		}
		link := func(src, dst string, w int64) {
			mid := ""
			if o.Machine {
				mid = "|" + strings.ReplaceAll(s, "\n", " ") + "|"
			} else if w > 1 {
				mid = fmt.Sprintf("|%d|", w)
			}
			line := src + "-->" + mid + dst
			if seen[line] {
				return
			}
			seen[line] = true
			out = append(out, line)
			if t.Meta.has("color") {
				out = append(out, fmt.Sprintf("linkStyle %d stroke:%s", n, t.Meta.Get("color", "")))
			}
			n++
		}
		for _, f := range t.From {
			for _, to := range t.To {
				if o.Machine {
					link(ids[f.Place], ids[to.Place], 1)
				} else {
					link(ids[f.Place], id, f.Weight)
					link(id, ids[to.Place], to.Weight)
				}
			}
		}
	}
	return strings.Join(out, "\n")
}
func uml(s string) string { return "\"" + strings.ReplaceAll(s, "\"", "") + "\"" }
func (d Definition) plant(m Marking, o DumpOptions) string {
	out := []string{"@startuml", "allow_mixing"}
	for _, s := range []string{o.Title, o.Name} {
		if s != "" {
			out = append(out, "title "+s)
		}
	}
	state := Metadata{{"BackgroundColor<<initial>>", "#87b741"}, {"BackgroundColor<<marked>>", "#3887C6"}, {"BorderColor", "#3887C6"}, {"BorderColor<<marked>>", "Black"}, {"FontColor<<marked>>", "White"}}.merge(o.Groups["state"])
	var colors Metadata
	for _, p := range d.Places {
		meta := d.PlaceMeta[p]
		if meta.has("bg_color") {
			c := meta.Get("bg_color", "")
			colors = append(colors, [2]string{"BackgroundColor<<" + strings.TrimLeft(c, "#") + ">>", c})
		}
	}
	state = state.merge(colors)
	skin := Metadata{{"titleBorderRoundCorner", "15"}, {"titleBorderThickness", "2"}, {"state", ""}, {"agent", ""}}.merge(o.Skin)
	for _, p := range skin {
		k := p[0]
		g := o.Groups[k]
		switch k {
		case "state":
			g = state
		case "agent":
			if o.Machine {
				continue
			}
			g = Metadata{{"BackgroundColor", "#ffffff"}, {"BorderColor", "#3887C6"}}.merge(g)
		}
		if g == nil {
			out = append(out, "skinparam "+k+" "+p[1])
			continue
		}
		out = append(out, "skinparam "+k+" {")
		for _, v := range g {
			out = append(out, "    "+v[0]+" "+v[1])
		}
		out = append(out, "}")
	}
	for _, p := range d.Places {
		meta := d.PlaceMeta[p]
		id := strings.ReplaceAll(uml(p), "\n", " ")
		s := "state " + id
		if slices.Contains(d.Initial, p) {
			s += " <<initial>>"
		}
		if m.Places[p] > 0 {
			s += " <<marked>>"
		}
		if meta.has("bg_color") {
			s += " <<" + strings.TrimLeft(meta.Get("bg_color", ""), "#") + ">>"
		}
		out = append(out, s)
		for _, v := range strings.Split(meta.Get("description", ""), "\n") {
			if v != "" && v != "0" {
				out = append(out, id+" : "+v)
			}
		}
	}
	if !o.Machine {
		for _, t := range d.Transitions {
			out = append(out, "agent "+uml(t.Name))
		}
	}
	seen := map[string]bool{}
	for _, t := range d.Transitions {
		id := uml(t.Name)
		s := strings.ReplaceAll(t.Meta.Get("label", id), "\n", "\\n")
		if t.Meta.has("color") {
			font := "<font color=" + t.Meta.Get("color", "") + ">"
			s = font + strings.ReplaceAll(s, "\\n", "</font>\\n"+font) + "</font>"
		}
		s = uml(s)
		arrow := " --> "
		if t.Meta.has("arrow_color") {
			c := t.Meta.Get("arrow_color", "")
			if !strings.HasPrefix(c, "#") {
				c = "#" + c
			}
			arrow = " -[" + c + "]-> "
		}
		suffix := ""
		if s != id {
			suffix = ": " + s
		}
		for _, f := range t.From {
			for _, to := range t.To {
				if o.Machine {
					out = append(out, uml(f.Place)+arrow+uml(to.Place)+": "+s)
					continue
				}
				for _, line := range []string{uml(f.Place) + arrow + id + suffix, id + arrow + uml(to.Place) + suffix} {
					if !seen[line] {
						out = append(out, line)
						seen[line] = true
					}
				}
			}
		}
	}
	return strings.Join(out, "\n") + "\n@enduml"
}
