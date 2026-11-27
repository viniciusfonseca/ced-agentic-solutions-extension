package main

import (
	"encoding/json"
	"testing"
)

func TestNativeGraphEdits(t *testing.T) {
	g, err := parseGraph(`{"nodes":[
		{"id":"a","x":100,"y":100,"width":152,"height":62},
		{"id":"b","x":350,"y":120,"width":152,"height":62},
		{"id":"c","x":500,"y":120,"width":152,"height":62}],
		"links":[{"from":{"node":"a","side":"right","offset":0.25},
		"to":{"node":"b","side":"left","offset":0.75},"style":"dotted","direction":"both"}]}`)
	if err != nil {
		t.Fatal(err)
	}
	apply := func(body string, protocol int) error {
		t.Helper()
		var edit previewEdit
		if err := json.Unmarshal([]byte(body), &edit); err != nil {
			t.Fatal(err)
		}
		_, err := g.applyPreviewEdit(&edit, protocol)
		return err
	}
	move := `{"type":"moveNode","node":0,"x":-240,"y":1500}`
	if err := apply(move, 1); err == nil || g.Nodes[0].X != 100 {
		t.Fatal("version 1 accepted a move beyond its canvas")
	}
	for _, edit := range []string{
		move,
		`{"type":"editNode","node":0,"label":"Renamed","width":180,"height":84}`,
		`{"type":"addNode","x":1800,"y":-560}`,
	} {
		if err := apply(edit, 2); err != nil {
			t.Fatalf("edit %s: %v", edit, err)
		}
	}
	got := g.Nodes[0]
	if got.X != -240 || got.Y != 1500 || got.Label != "Renamed" || got.Width != 180 || got.Height != 84 {
		t.Fatalf("unexpected edited node: %+v", got)
	}
	if len(g.Nodes) != 4 || g.Nodes[3].X != 1724 || g.Nodes[3].Y != -591 {
		t.Fatalf("unexpected placement: %+v", g.Nodes)
	}
	doc, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parseGraph(string(doc)); err != nil {
		t.Fatal(err)
	}
	if err := apply(`{"type":"removeNodes","nodes":[0,0]}`, 2); err == nil || len(g.Nodes) != 4 || len(g.Links) != 1 {
		t.Fatal("an invalid removal mutated the graph")
	}
	if err := apply(`{"type":"removeNodes","nodes":[0,2]}`, 2); err != nil {
		t.Fatal(err)
	}
	if len(g.Nodes) != 2 || g.Nodes[0].ID != "b" || len(g.Links) != 0 {
		t.Fatalf("removal left unexpected nodes or links: %+v", g)
	}
}

func TestNativeResizeAndDeleteSelection(t *testing.T) {
	a := node{ID: "a", Label: "A", X: 80, Y: 90, Width: 120, Height: 60}
	b := node{ID: "b", X: 300, Y: 200, Width: 120, Height: 60}
	c := node{ID: "c", X: 500, Y: 400, Width: 120, Height: 60}
	connect := func(from, to string) link {
		return link{anchor{from, "right", .5}, anchor{to, "left", .5}, "solid", "forward"}
	}
	g := graph{Nodes: []node{a, b, c}, Links: []link{connect("a", "b"), connect("b", "c"), connect("c", "b")}}
	apply := func(body string) (bool, error) {
		t.Helper()
		var edit previewEdit
		if err := json.Unmarshal([]byte(body), &edit); err != nil {
			t.Fatal(err)
		}
		return g.applyPreviewEdit(&edit, 3)
	}

	if changed, err := apply(`{"type":"resizeNode","node":0,"x":50,"y":70,"width":150,"height":80}`); !changed || err != nil {
		t.Fatalf("resize: %v", err)
	}
	if got := g.Nodes[0]; got.Label != "A" || got.X+got.Width != 200 || got.Y+got.Height != 150 {
		t.Fatalf("unexpected resized node: %+v", got)
	}
	if changed, err := apply(`{"type":"removeElements","nodes":[0],"links":[3]}`); changed || err == nil ||
		len(g.Nodes) != 3 || len(g.Links) != 3 {
		t.Fatal("invalid mixed deletion changed the graph")
	}
	if changed, err := apply(`{"type":"removeElements","nodes":[0],"links":[1]}`); !changed || err != nil {
		t.Fatalf("remove: %v", err)
	}
	if len(g.Nodes) != 2 || len(g.Links) != 1 || g.Links[0] != connect("c", "b") {
		t.Fatalf("unexpected graph after removal: %+v", g)
	}
	if changed, err := apply(`{"type":"removeElements","links":[0]}`); !changed || err != nil ||
		len(g.Nodes) != 2 || len(g.Links) != 0 {
		t.Fatalf("link-only removal: %+v (%v)", g, err)
	}
}
