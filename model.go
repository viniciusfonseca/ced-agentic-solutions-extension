package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	width         = 960
	height        = 620
	toolbarHeight = 84
	maxCoordinate = 1<<23 - 1
	newNodeWidth  = 144
	newNodeHeight = 120
)

type node struct {
	ID                 string `json:"id"`
	Label              string `json:"label"`
	X                  int    `json:"x"`
	Y                  int    `json:"y"`
	Width              int    `json:"width"`
	Height             int    `json:"height"`
	Icon               string `json:"icon,omitempty"`
	LocalDirectoryPath string `json:"localDirectoryPath,omitempty"`
}

type anchor struct {
	Node   string  `json:"node"`
	Side   string  `json:"side"`
	Offset float64 `json:"offset"`
}

type link struct {
	From      anchor `json:"from"`
	To        anchor `json:"to"`
	Style     string `json:"style"`
	Direction string `json:"direction"`
}

type graph struct {
	Nodes []node `json:"nodes"`
	Links []link `json:"links"`
}

type point struct{ x, y float64 }

var styles = []string{"solid", "dotted", "dashed"}
var directions = []string{"none", "forward", "backward", "both"}

// Keep this order in sync with the CUI icon tables.
var nodeIcons = []string{"box", "folder", "code", "database", "server", "layers", "terminal", "globe", "monitor"}

func validNodeDetails(icon, directory string) bool {
	return (icon == "" || slices.Contains(nodeIcons, icon)) && len(directory) < 4096 &&
		!strings.ContainsAny(directory, "\x00\r\n")
}

var sides = []string{"top", "right", "bottom", "left"}

func parseGraph(text string) (graph, error) {
	g := graph{Nodes: []node{}, Links: []link{}}
	if strings.TrimSpace(text) == "" {
		return g, nil
	}
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&g); err != nil || !json.Valid([]byte(text)) || !strings.HasPrefix(strings.TrimSpace(text), "{") {
		return g, errors.New("Invalid .asln document. Open Source to check the JSON.")
	}
	if len(g.Nodes) > maxNodes || len(g.Links) > maxLinks {
		return g, fmt.Errorf("A solution supports up to %d nodes and %d links.", maxNodes, maxLinks)
	}
	ids := make(map[string]bool, len(g.Nodes))
	for _, n := range g.Nodes {
		if n.ID == "" || len(n.ID) > 64 || ids[n.ID] || utf8.RuneCountInString(n.Label) > 128 ||
			!validCoordinate(n.X) || !validCoordinate(n.Y) || !validNodeSize(n.Width, n.Height) ||
			!validNodeDetails(n.Icon, n.LocalDirectoryPath) {
			return g, fmt.Errorf("Invalid node %q.", n.ID)
		}
		ids[n.ID] = true
	}
	for _, edge := range g.Links {
		for _, end := range []anchor{edge.From, edge.To} {
			if !ids[end.Node] {
				return g, errors.New("A link refers to an invalid node or border position.")
			}
		}
		if err := edge.validate(); err != nil {
			return g, err
		}
	}
	return g, nil
}

func validCoordinate(value int) bool {
	return value >= -maxCoordinate && value <= maxCoordinate
}

func validNodeSize(w, h int) bool {
	return w >= 40 && h >= 28 && w <= width && h <= height
}

func fitsLegacyCanvas(n node) bool {
	return n.X >= 8 && n.Y >= toolbarHeight && n.X <= width-n.Width-8 && n.Y <= height-n.Height-8
}

func (edge link) validate() error {
	for _, end := range []anchor{edge.From, edge.To} {
		if !slices.Contains(sides, end.Side) || !(end.Offset >= 0 && end.Offset <= 1) {
			return errors.New("A link refers to an invalid node or border position.")
		}
	}
	if edge.From == edge.To || !slices.Contains(styles, edge.Style) || !slices.Contains(directions, edge.Direction) {
		return errors.New("A link has invalid endpoints, style or direction.")
	}
	return nil
}

func (n node) border(a anchor) point {
	x, y := float64(n.X), float64(n.Y)
	switch a.Side {
	case "top":
		return point{x + float64(n.Width)*a.Offset, y}
	case "right":
		return point{x + float64(n.Width), y + float64(n.Height)*a.Offset}
	case "bottom":
		return point{x + float64(n.Width)*a.Offset, y + float64(n.Height)}
	default:
		return point{x, y + float64(n.Height)*a.Offset}
	}
}

func (g graph) nearestBorder(x, y int) (anchor, bool) {
	var result anchor
	best := 12.0
	for i := len(g.Nodes) - 1; i >= 0; i-- {
		n := g.Nodes[i]
		horizontal := math.Max(0, math.Min(1, float64(x-n.X)/float64(n.Width)))
		vertical := math.Max(0, math.Min(1, float64(y-n.Y)/float64(n.Height)))
		for j, side := range sides {
			offset := horizontal
			if j%2 != 0 {
				offset = vertical
			}
			candidate := anchor{n.ID, side, offset}
			p := n.border(candidate)
			if distance := math.Hypot(p.x-float64(x), p.y-float64(y)); distance < best {
				best, result = distance, candidate
			}
		}
	}
	return result, result.Node != ""
}

func (g *graph) addNode(x, y int) {
	g.appendNode(max(8, min(width-newNodeWidth-8, x-newNodeWidth/2)),
		max(toolbarHeight, min(height-newNodeHeight-8, y-newNodeHeight/2)))
}

func (g *graph) appendNode(x, y int) {
	label := len(g.Nodes) + 1
	for {
		id := fmt.Sprintf("node-%d", label)
		available := true
		for _, n := range g.Nodes {
			if n.ID == id {
				available = false
				break
			}
		}
		if available {
			g.Nodes = append(g.Nodes, node{ID: id, Label: fmt.Sprintf("Node %d", label), X: x, Y: y, Width: newNodeWidth, Height: newNodeHeight})
			return
		}
		label++
	}
}
