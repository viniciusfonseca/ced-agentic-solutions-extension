package main

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"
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
	Type      string         `json:"type"`
	Node      *int           `json:"node"`
	Nodes     []*int         `json:"nodes"`
	Links     []*int         `json:"links"`
	X         *int           `json:"x"`
	Y         *int           `json:"y"`
	Label     *string        `json:"label"`
	Width     *int           `json:"width"`
	Height    *int           `json:"height"`
	Link      *previewLink   `json:"link"`
	LinkIndex *int           `json:"linkIndex"`
	End       string         `json:"end"`
	Anchor    *previewAnchor `json:"anchor"`
}

func (g *graph) applyPreviewEdit(edit *previewEdit, protocol int) (bool, error) {
	invalid := errors.New("Invalid native diagram edit.")
	if edit == nil {
		return false, invalid
	}
	validIndex := func(i *int) bool { return i != nil && *i >= 0 && *i < len(g.Nodes) }
	validPosition := edit.X != nil && edit.Y != nil && validCoordinate(*edit.X) && validCoordinate(*edit.Y)
	switch edit.Type {
	case "addNode":
		if !validPosition {
			return false, invalid
		}
		if len(g.Nodes) >= maxNodes {
			return false, errors.New("Node limit reached.")
		}
		if protocol == 1 {
			if *edit.X < 0 || *edit.X >= width || *edit.Y < toolbarHeight || *edit.Y >= height {
				return false, invalid
			}
			g.addNode(*edit.X, *edit.Y)
		} else {
			g.appendNode(max(-maxCoordinate, *edit.X-newNodeWidth/2), max(-maxCoordinate, *edit.Y-newNodeHeight/2))
		}
	case "moveNode":
		if !validIndex(edit.Node) || !validPosition {
			return false, invalid
		}
		n := g.Nodes[*edit.Node]
		if n.X == *edit.X && n.Y == *edit.Y {
			return false, nil
		}
		n.X, n.Y = *edit.X, *edit.Y
		if protocol == 1 && !fitsLegacyCanvas(n) {
			return false, invalid
		}
		g.Nodes[*edit.Node] = n
	case "editNode":
		if protocol < 2 || !validIndex(edit.Node) || edit.Label == nil || edit.Width == nil || edit.Height == nil ||
			utf8.RuneCountInString(*edit.Label) > 128 || !validNodeSize(*edit.Width, *edit.Height) {
			return false, invalid
		}
		n := &g.Nodes[*edit.Node]
		if n.Label == *edit.Label && n.Width == *edit.Width && n.Height == *edit.Height {
			return false, nil
		}
		n.Label, n.Width, n.Height = *edit.Label, *edit.Width, *edit.Height
	case "resizeNode":
		if protocol < 3 || !validIndex(edit.Node) || !validPosition ||
			edit.Width == nil || edit.Height == nil || !validNodeSize(*edit.Width, *edit.Height) {
			return false, invalid
		}
		n := &g.Nodes[*edit.Node]
		if n.X == *edit.X && n.Y == *edit.Y && n.Width == *edit.Width && n.Height == *edit.Height {
			return false, nil
		}
		n.X, n.Y, n.Width, n.Height = *edit.X, *edit.Y, *edit.Width, *edit.Height
	case "removeNodes", "removeElements":
		if (edit.Type == "removeNodes" && (protocol < 2 || len(edit.Nodes) == 0 || len(edit.Links) != 0)) ||
			(edit.Type == "removeElements" && protocol < 3) ||
			!g.removePreviewElements(edit.Nodes, edit.Links) {
			return false, invalid
		}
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
	case "moveLinkEnd":
		a := edit.Anchor
		if protocol < 3 || edit.LinkIndex == nil || *edit.LinkIndex < 0 || *edit.LinkIndex >= len(g.Links) ||
			a == nil || !validIndex(a.Node) || (edit.End != "from" && edit.End != "to") {
			return false, invalid
		}
		index := *edit.LinkIndex
		edge := g.Links[index]
		end := anchor{g.Nodes[*a.Node].ID, a.Side, a.Offset}
		if edit.End == "from" {
			edge.From = end
		} else {
			edge.To = end
		}
		if err := edge.validate(); err != nil {
			return false, err
		}
		if edge == g.Links[index] {
			return false, nil
		}
		g.Links[index] = edge
	default:
		return false, invalid
	}
	return true, nil
}

func (g *graph) removePreviewElements(nodes, links []*int) bool {
	if len(nodes)+len(links) == 0 || len(nodes) > len(g.Nodes) || len(links) > len(g.Links) {
		return false
	}
	removedNodes := make(map[string]bool, len(nodes))
	for _, index := range nodes {
		if index == nil || *index < 0 || *index >= len(g.Nodes) || removedNodes[g.Nodes[*index].ID] {
			return false
		}
		removedNodes[g.Nodes[*index].ID] = true
	}
	removedLinks := make(map[int]bool, len(links))
	for _, index := range links {
		if index == nil || *index < 0 || *index >= len(g.Links) || removedLinks[*index] {
			return false
		}
		removedLinks[*index] = true
	}

	g.Nodes = slices.DeleteFunc(g.Nodes, func(n node) bool { return removedNodes[n.ID] })
	kept := g.Links[:0]
	for i, l := range g.Links {
		if !removedLinks[i] && !removedNodes[l.From.Node] && !removedNodes[l.To.Node] {
			kept = append(kept, l)
		}
	}
	clear(g.Links[len(kept):])
	g.Links = kept
	return true
}
