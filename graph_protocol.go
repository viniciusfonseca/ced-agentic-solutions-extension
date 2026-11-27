package main

import (
	"errors"
	"strings"
)

type previewNode struct {
	Label  string `json:"label"`
	X      int    `json:"x"`
	Y      int    `json:"y"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type previewAnchor struct {
	Node   *int    `json:"node"`
	Side   string  `json:"side"`
	Offset float64 `json:"offset"`
}

type previewLink struct {
	From      previewAnchor `json:"from"`
	To        previewAnchor `json:"to"`
	Style     string        `json:"style"`
	Direction string        `json:"direction"`
}

type previewGraph struct {
	Nodes []previewNode `json:"nodes"`
	Links []previewLink `json:"links"`
}

func (g graph) nativePreview() previewGraph {
	preview := previewGraph{Nodes: make([]previewNode, len(g.Nodes)), Links: make([]previewLink, len(g.Links))}
	indices := make(map[string]int, len(g.Nodes))
	for i, n := range g.Nodes {
		indices[n.ID] = i
		preview.Nodes[i] = previewNode{strings.ReplaceAll(n.Label, "\x00", "\uFFFD"), n.X, n.Y, n.Width, n.Height}
	}
	for i, l := range g.Links {
		from, to := indices[l.From.Node], indices[l.To.Node]
		preview.Links[i] = previewLink{previewAnchor{&from, l.From.Side, l.From.Offset},
			previewAnchor{&to, l.To.Side, l.To.Offset}, l.Style, l.Direction}
	}
	return preview
}

type previewEdit struct {
	Type string       `json:"type"`
	Node *int         `json:"node"`
	X    *int         `json:"x"`
	Y    *int         `json:"y"`
	Link *previewLink `json:"link"`
}

func (g *graph) applyPreviewEdit(edit *previewEdit) (bool, error) {
	invalid := errors.New("Invalid native diagram edit.")
	if edit == nil {
		return false, invalid
	}
	validIndex := func(i *int) bool { return i != nil && *i >= 0 && *i < len(g.Nodes) }
	switch edit.Type {
	case "addNode":
		if edit.X == nil || edit.Y == nil || *edit.X < 0 || *edit.X >= width || *edit.Y < toolbarHeight || *edit.Y >= height {
			return false, invalid
		}
		if len(g.Nodes) >= maxNodes {
			return false, errors.New("Node limit reached.")
		}
		g.addNode(*edit.X, *edit.Y)
	case "moveNode":
		if !validIndex(edit.Node) || edit.X == nil || edit.Y == nil {
			return false, invalid
		}
		n := &g.Nodes[*edit.Node]
		if *edit.X < 8 || *edit.X > width-n.Width-8 || *edit.Y < toolbarHeight || *edit.Y > height-n.Height-8 {
			return false, invalid
		}
		if n.X == *edit.X && n.Y == *edit.Y {
			return false, nil
		}
		n.X, n.Y = *edit.X, *edit.Y
	case "addLink":
		l := edit.Link
		if l == nil || !validIndex(l.From.Node) || !validIndex(l.To.Node) {
			return false, invalid
		}
		if len(g.Links) >= maxLinks {
			return false, errors.New("Link limit reached.")
		}
		edge := link{anchor{g.Nodes[*l.From.Node].ID, l.From.Side, l.From.Offset},
			anchor{g.Nodes[*l.To.Node].ID, l.To.Side, l.To.Offset}, l.Style, l.Direction}
		if err := edge.validate(); err != nil {
			return false, err
		}
		g.Links = append(g.Links, edge)
	default:
		return false, invalid
	}
	return true, nil
}
