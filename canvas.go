package main

import "image"

var (
	nodeButton      = image.Rect(18, 16, 120, 48)
	styleButton     = image.Rect(132, 16, 270, 48)
	directionButton = image.Rect(282, 16, 450, 48)
	cancelButton    = image.Rect(462, 16, 552, 48)
)

type uiState struct {
	version          uint64
	start            *anchor
	style, direction int
	addNode          bool
	status           string
}

func (s *uiState) click(g *graph, x, y int) bool {
	p := image.Pt(x, y)
	switch {
	case p.In(nodeButton):
		s.start = nil
		s.addNode = !s.addNode
		s.status = ""
		if s.addNode {
			s.status = "Click the canvas to add a node."
		}
	case p.In(styleButton):
		s.style = (s.style + 1) % len(styles)
	case p.In(directionButton):
		s.direction = (s.direction + 1) % len(directions)
	case p.In(cancelButton):
		s.start = nil
		s.addNode = false
		s.status = ""
	case y >= toolbarHeight:
		if s.addNode {
			if len(g.Nodes) == maxNodes {
				s.status = "Node limit reached."
				return false
			}
			g.addNode(x, y)
			s.addNode = false
			s.status = ""
			return true
		}
		a, ok := g.nearestBorder(x, y)
		if !ok {
			s.status = "Click within 12 pixels of a node border."
			return false
		}
		if s.start == nil {
			s.start = &a
			s.status = "Click any border point to finish the link."
			return false
		}
		if *s.start == a {
			s.status = "Choose a different border point."
			return false
		}
		if len(g.Links) == maxLinks {
			s.status = "Link limit reached."
			return false
		}
		g.Links = append(g.Links, link{*s.start, a, styles[s.style], directions[s.direction]})
		s.start = nil
		s.status = ""
		return true
	}
	return false
}
