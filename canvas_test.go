package main

import (
	"encoding/json"
	"image"
	"math"
	"testing"
)

func TestNodeCaptionInCenteredFooter(t *testing.T) {
	n := node{ID: "a", X: 80, Y: 120, Width: 100, Height: 60}
	g := graph{Nodes: []node{n}}
	s := uiState{}
	blank, err := s.draw(g, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, label := range []string{"Ready", "Relatório da operação diária"} {
		g.Nodes[0].Label = label
		frame, err := s.draw(g, false)
		if err != nil {
			t.Fatal(err)
		}
		ink := image.Rectangle{}
		for y := n.Y; y < n.Y+n.Height; y++ {
			for x := n.X; x < n.X+n.Width; x++ {
				if frame.RGBAAt(x, y) != blank.RGBAAt(x, y) {
					ink = ink.Union(image.Rect(x, y, x+1, y+1))
				}
			}
		}
		if ink.Empty() || ink.Min.Y < n.Y+n.Height-24 ||
			math.Abs(float64(ink.Min.X+ink.Max.X)/2-float64(n.X+n.Width/2)) > 2 {
			t.Errorf("label %q has unexpected bounds %v", label, ink)
		}
	}
}

func TestFreeBorderPositions(t *testing.T) {
	n := node{ID: "a", X: 40, Y: 100, Width: 110, Height: 70}
	g := graph{Nodes: []node{n}}
	for _, tc := range []struct {
		at   point
		side string
	}{
		{point{57, 100}, "top"},
		{point{150, 133}, "right"},
		{point{123, 170}, "bottom"},
		{point{40, 151}, "left"},
		{point{40, 100}, "top"},
	} {
		a, ok := g.nearestBorder(int(tc.at.x), int(tc.at.y))
		p := n.border(a)
		if !ok || a.Side != tc.side || math.Hypot(p.x-tc.at.x, p.y-tc.at.y) > 1e-10 {
			t.Fatalf("click %v selected %+v at %v", tc.at, a, p)
		}
	}
	if _, ok := g.nearestBorder(95, 135); ok {
		t.Fatal("node interior was accepted")
	}
}

func TestCreateStyledDirectedLink(t *testing.T) {
	g := graph{Nodes: []node{
		{ID: "source", X: 80, Y: 120, Width: 140, Height: 70},
		{ID: "target", X: 400, Y: 200, Width: 150, Height: 80},
	}}
	s := uiState{direction: 1}
	s.click(&g, 151, 30)
	s.click(&g, 151, 30)
	s.click(&g, 300, 30)
	s.click(&g, 300, 30)
	if s.click(&g, 220, 143) || !s.click(&g, 439, 200) {
		t.Fatal("link should be committed on its second click")
	}
	body, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := parseGraph(string(body))
	if err != nil || len(parsed.Links) != 1 {
		t.Fatalf("round trip: %v, %s", err, body)
	}
	want := link{anchor{"source", "right", 23.0 / 70}, anchor{"target", "top", 39.0 / 150}, "dashed", "both"}
	if got := parsed.Links[0]; got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	pixels, err := s.draw(parsed, true)
	if err != nil {
		t.Fatal(err)
	}
	parsed.Links[0].Direction = "none"
	withoutArrows, err := s.draw(parsed, true)
	if err != nil {
		t.Fatal(err)
	}
	// Sample the wings away from the wire and the anchor markers.
	for _, wing := range []struct{ x, y int }{{228, 146}, {442, 192}} {
		if pixels.RGBAAt(wing.x, wing.y) == withoutArrows.RGBAAt(wing.x, wing.y) {
			t.Errorf("missing arrowhead at %v", wing)
		}
	}
}

func TestStrokePatterns(t *testing.T) {
	g := graph{Nodes: []node{
		{ID: "a", X: 80, Y: 120, Width: 100, Height: 60},
		{ID: "b", X: 440, Y: 120, Width: 100, Height: 60},
	}}
	s := uiState{}
	base, err := s.draw(g, true)
	if err != nil {
		t.Fatal(err)
	}
	g.Links = []link{{From: anchor{"a", "right", .5}, To: anchor{"b", "left", .5}, Direction: "none"}}
	coverage := make(map[string]int)
	for _, style := range styles {
		g.Links[0].Style = style
		frame, err := s.draw(g, true)
		if err != nil {
			t.Fatal(err)
		}
		for x := 200; x < 420; x++ {
			if frame.RGBAAt(x, 150) != base.RGBAAt(x, 150) {
				coverage[style]++
			}
		}
	}
	if coverage["solid"] != 220 || coverage["dashed"] >= coverage["solid"] ||
		coverage["dotted"] >= coverage["dashed"] || coverage["dotted"] == 0 {
		t.Errorf("unexpected stroke coverage %v", coverage)
	}
}
