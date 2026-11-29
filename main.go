package main

import (
	"bufio"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	extensionID = "ced-labs.agentic-solutions"
	version     = "0.9.1"
	commandID   = extensionID + ".render"
	maxMessage  = 8 * 1024 * 1024
)

type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int               `json:"code"`
	Message string            `json:"message"`
	Data    map[string]string `json:"data"`
}

type peer struct {
	input            *bufio.Reader
	output           io.Writer
	next             uint64
	states           map[string]*uiState
	canEdit          bool
	native           int
	nodeDetails      bool
	monitorIcon      bool
	tabWidgets       int
	solutionPage     int
	solutionCreating bool
}

func (p *peer) read() (message, error) {
	var m message
	header, err := p.input.ReadSlice('\n')
	if err != nil {
		return m, err
	}
	lengthText, ok := strings.CutPrefix(string(header), "Content-Length: ")
	length, conv := strconv.Atoi(strings.TrimSuffix(lengthText, "\r\n"))
	if !ok || !strings.HasSuffix(lengthText, "\r\n") || conv != nil || length < 1 || length > maxMessage {
		return m, errors.New("invalid RPC frame header")
	}
	var separator [2]byte
	if _, err = io.ReadFull(p.input, separator[:]); err != nil {
		return m, err
	}
	if string(separator[:]) != "\r\n" {
		return m, errors.New("malformed RPC frame separator")
	}
	bytes := make([]byte, length)
	if _, err = io.ReadFull(p.input, bytes); err != nil {
		return m, err
	}
	if err = json.Unmarshal(bytes, &m); err != nil {
		return m, err
	}
	if m.JSONRPC != "2.0" {
		return m, errors.New("unsupported JSON-RPC version")
	}
	return m, nil
}

func (p *peer) write(value any) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	if len(body) > maxMessage {
		return errors.New("RPC result too large")
	}
	if _, err = fmt.Fprintf(p.output, "Content-Length: %d\r\n\r\n", len(body)); err != nil {
		return err
	}
	_, err = p.output.Write(body)
	return err
}

func (p *peer) reply(request message, result any, failure *rpcError) error {
	fields := map[string]any{"jsonrpc": "2.0", "id": request.ID}
	if failure != nil {
		fields["error"] = failure
	} else {
		fields["result"] = result
	}
	return p.write(fields)
}

func invalid(err error) *rpcError {
	return &rpcError{-32602, err.Error(), map[string]string{"reason": "InvalidParams"}}
}

var stop = errors.New("extension deactivated")

func (p *peer) call(method string, params map[string]any, target any) error {
	p.next++
	id := fmt.Sprintf("ext:%d", p.next)
	if err := p.write(map[string]any{"jsonrpc": "2.0", "method": method, "id": id, "params": params}); err != nil {
		return err
	}
	for {
		reply, err := p.read()
		if err != nil {
			return err
		}
		if reply.Method == "ced/deactivate" {
			_ = p.reply(reply, map[string]any{}, nil)
			return stop
		}
		if reply.Method == "ced/cancel" {
			continue
		}
		if string(reply.ID) != strconv.Quote(id) {
			continue
		}
		if reply.Error != nil {
			return errors.New(reply.Error.Message)
		}
		return json.Unmarshal(reply.Result, target)
	}
}

type invocation struct {
	Command string          `json:"commandId"`
	Context json.RawMessage `json:"context"`
	Editor  struct {
		Document struct {
			ID      string `json:"documentId"`
			Version uint64 `json:"version"`
		} `json:"document"`
	} `json:"editor"`
	Arguments []struct {
		Action    string       `json:"action"`
		TabID     string       `json:"tabId"`
		Value     string       `json:"value"`
		Extension string       `json:"extension"`
		X         int          `json:"x"`
		Y         int          `json:"y"`
		Edit      *previewEdit `json:"edit"`
	} `json:"arguments"`
}

func (p *peer) invoke(params json.RawMessage) (any, error) {
	var request invocation
	if err := json.Unmarshal(params, &request); err != nil {
		return nil, err
	}
	if request.Command == sidebarCommand {
		return p.solutions(request)
	}
	return p.render(request)
}

func (p *peer) render(request invocation) (any, error) {
	doc := request.Editor.Document
	if request.Command != commandID || doc.ID == "" || len(request.Arguments) != 1 || request.Arguments[0].Extension != ".asln" {
		return nil, errors.New("Open an .asln file to use the diagram editor.")
	}
	event := request.Arguments[0]
	validClick := p.native == 0 && event.Action == "click" && event.X >= 0 && event.Y >= 0 && event.X < width && event.Y < height
	validGraphEdit := p.native != 0 && p.canEdit && event.Action == "graphEdit"
	if event.Action != "render" && !validClick && !validGraphEdit {
		return nil, errors.New("Invalid diagram event.")
	}
	var snapshot struct {
		Text     string `json:"text"`
		Document struct {
			Version uint64 `json:"version"`
		} `json:"document"`
	}
	if err := p.call("documents/get", map[string]any{"context": request.Context, "documentId": doc.ID}, &snapshot); err != nil {
		return nil, err
	}
	if snapshot.Document.Version != doc.Version {
		return nil, errors.New("The source changed. Render the current revision.")
	}
	g, err := parseGraph(snapshot.Text)
	if err != nil {
		return nil, err
	}
	if p.native < 2 {
		for _, n := range g.Nodes {
			if !fitsLegacyCanvas(n) {
				return nil, errors.New("Update CED to display nodes outside the original diagram area.")
			}
		}
	}
	if p.native != 0 {
		if validGraphEdit {
			changed, err := g.applyPreviewEdit(event.Edit, p.native, p.monitorIcon)
			if err != nil {
				return nil, err
			}
			if changed {
				if _, err := p.applyGraph(doc.ID, doc.Version, request.Context, snapshot.Text, g); err != nil {
					return nil, err
				}
			}
		}
		return map[string]any{
			"graph": g.nativePreview(p.nodeDetails, p.monitorIcon), "graphLinkEndEdits": p.native >= 3, "graphNodeDetails": p.nodeDetails,
		}, nil
	}
	s := p.states[doc.ID]
	if s == nil {
		if len(p.states) >= 32 {
			clear(p.states)
		}
		s = &uiState{}
		p.states[doc.ID] = s
	}
	if s.version != doc.Version {
		s.version = doc.Version
		s.start = nil
		s.addNode = false
		s.status = ""
	}
	next := *s
	if event.Action == "click" && p.canEdit && next.click(&g, event.X, event.Y) {
		version, err := p.applyGraph(doc.ID, doc.Version, request.Context, snapshot.Text, g)
		if err != nil {
			return nil, err
		}
		next.version = version
	}
	*s = next
	pixels, err := s.draw(g, p.canEdit)
	if err != nil {
		return nil, err
	}
	return map[string]any{"render": map[string]any{
		"width": width, "height": height, "interactive": p.canEdit,
		"rgba": base64.StdEncoding.EncodeToString(pixels.Pix),
	}}, nil
}

func (p *peer) applyGraph(id string, version uint64, context json.RawMessage, source string, g graph) (uint64, error) {
	body, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return 0, err
	}
	var updated struct {
		Version uint64 `json:"version"`
	}
	err = p.call("documents/applyEdits", map[string]any{
		"context": context, "documentId": id, "expectedVersion": version, "label": "Edit agentic solution",
		"edits": []map[string]any{{"start": 0, "end": len(source), "text": string(body) + "\n"}},
	}, &updated)
	return updated.Version, err
}

func (p *peer) run() error {
	for {
		request, err := p.read()
		if err != nil {
			return err
		}
		switch request.Method {
		case "ced/initialize":
			var params struct {
				Host struct {
					Protocol    int  `json:"documentRenderProtocol"`
					Graph       int  `json:"documentGraphProtocol"`
					NodeDetails bool `json:"documentGraphNodeDetails"`
					MonitorIcon bool `json:"documentGraphMonitorIcon"`
					Edits       bool `json:"documentRenderEdits"`
					Tabs        int  `json:"tabWidgets"`
				} `json:"host"`
				Grants []string `json:"grantedCapabilities"`
			}
			if err = json.Unmarshal(request.Params, &params); err != nil {
				return err
			}
			if params.Host.Protocol != 1 || !params.Host.Edits {
				return p.reply(request, nil, invalid(errors.New("Update CED to a version that supports edits from interactive previews.")))
			}
			p.canEdit = slices.Contains(params.Grants, "documents.edit")
			p.tabWidgets = params.Host.Tabs
			if params.Host.Graph >= 1 && params.Host.Graph <= 3 {
				p.native = params.Host.Graph
				p.nodeDetails = p.native >= 2 && params.Host.NodeDetails
				p.monitorIcon = p.nodeDetails && params.Host.MonitorIcon
			}
			err = p.reply(request, map[string]any{
				"extension":           map[string]string{"id": extensionID, "version": version},
				"apiVersion":          "1.0",
				"requiredHostMethods": []string{"documents/get", "documents/applyEdits"},
			}, nil)
		case "ced/activate":
			err = p.reply(request, map[string]any{}, nil)
		case "ced/deactivate":
			return p.reply(request, map[string]any{}, nil)
		case "commands/invoke":
			result, err := p.invoke(request.Params)
			if errors.Is(err, stop) {
				return nil
			}
			if err != nil {
				if err = p.reply(request, nil, invalid(err)); err != nil {
					return err
				}
			} else if err = p.reply(request, result, nil); err != nil {
				return err
			}
		case "ced/cancel":
		default:
			if len(request.ID) != 0 {
				err = p.reply(request, nil, &rpcError{-32601, "Unknown method", map[string]string{"reason": "MethodNotFound"}})
			}
		}
		if err != nil {
			return err
		}
	}
}

func main() {
	p := peer{input: bufio.NewReaderSize(os.Stdin, 1024), output: os.Stdout, states: make(map[string]*uiState)}
	if err := p.run(); err != nil && !errors.Is(err, io.EOF) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
