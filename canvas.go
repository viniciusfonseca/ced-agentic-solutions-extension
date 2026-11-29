package main

import "image"

var (
	nodeButton   = image.Rect(18, 16, 120, 48)
	cancelButton = image.Rect(132, 16, 222, 48)
)

type uiState struct {
	version uint64
	start   *anchor
	addNode bool
	status  string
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
		g.Links = append(g.Links, link{*s.start, a, "solid", "forward"})
		s.start = nil
		s.status = ""
		return true
	}
	return false
}
