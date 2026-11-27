package main

/*
#cgo CFLAGS: -std=c99 -DCUI_NO_STB_IMAGE -I${SRCDIR}/third_party/cui/include -I${SRCDIR}/third_party/cui/src
#cgo linux LDFLAGS: -lm -pthread
#include "cui_preview.h"
*/
import "C"

import (
	"errors"
	"image"
	"slices"
	"unsafe"
)

const (
	maxNodes = C.CED_MAX_NODES
	maxLinks = C.CED_MAX_LINKS
)

func displayAnchor(nodes map[string]node, a anchor) C.ced_anchor {
	p := nodes[a.Node].border(a)
	return C.ced_anchor{x: C.float(p.x), y: C.float(p.y), side: C.int(slices.Index(sides, a.Side))}
}

func copyText(dst []C.char, label string) int {
	return copy(unsafe.Slice((*byte)(unsafe.Pointer(&dst[0])), len(dst)-1), label)
}

func (s *uiState) draw(g graph, editable bool) (*image.RGBA, error) {
	scene := new(C.ced_scene)
	scene.toolbar_height = toolbarHeight
	scene.node_count = C.int(len(g.Nodes))
	scene.link_count = C.int(len(g.Links))
	scene.editable = C.bool(editable)
	nodes := make(map[string]node, len(g.Nodes))
	for i, n := range g.Nodes {
		nodes[n.ID] = n
		card := &scene.nodes[i]
		card.x, card.y = C.int(n.X), C.int(n.Y)
		card.width, card.height = C.int(n.Width), C.int(n.Height)
		card.title_len = C.int(copyText(card.title[:], n.Label))
	}
	for i, edge := range g.Links {
		scene.links[i] = C.ced_link{
			from: displayAnchor(nodes, edge.From), to: displayAnchor(nodes, edge.To),
			style: C.int(slices.Index(styles, edge.Style)), direction: C.int(slices.Index(directions, edge.Direction)),
		}
	}
	if s.start != nil {
		scene.linking = true
		scene.start = displayAnchor(nodes, *s.start)
	}
	status := "Read-only diagram. Allow document edits to change this solution."
	if editable {
		status = s.status
		if status == "" {
			status = "Click any point on a node border to start a link."
		}
		tools := [...]struct {
			bounds image.Rectangle
			label  string
			active bool
		}{
			{nodeButton, "+ Node", s.addNode},
			{styleButton, "Style: " + styles[s.style], false},
			{directionButton, "Arrow: " + directions[s.direction], false},
			{cancelButton, "Cancel", s.start != nil || s.addNode},
		}
		for i, tool := range tools {
			button := &scene.tools[i]
			button.x, button.y = C.int(tool.bounds.Min.X), C.int(tool.bounds.Min.Y)
			button.width, button.height = C.int(tool.bounds.Dx()), C.int(tool.bounds.Dy())
			button.active = C.bool(tool.active)
			copyText(button.label[:], tool.label)
		}
	}
	copyText(scene.status[:], status)

	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	if !C.ced_render(scene, (*C.uint8_t)(unsafe.Pointer(&dst.Pix[0])), width, height) {
		return nil, errors.New("Could not initialize the CUI diagram renderer.")
	}
	return dst, nil
}
