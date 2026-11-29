package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	sidebarCommand    = extensionID + ".sidebar"
	solutionsTabID    = extensionID + ".solutions"
	solutionsPageSize = 32
)

type tabAction struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

func solutionsDirectory() (string, error) {
	home := os.Getenv("HOME")
	if home == "" {
		var err error
		home, err = os.UserHomeDir()
		if err != nil {
			return "", err
		}
	}
	return filepath.Join(home, ".ced", "solutions"), nil
}

func checkSolutionDirectory(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return errors.New("The solutions path is not a directory.")
	}
	return nil
}

func validSolutionName(name string) bool {
	return len(name) <= 255 && utf8.ValidString(name) && strings.EqualFold(filepath.Ext(name), ".asln") &&
		!strings.ContainsAny(name, "/\\:") && !strings.ContainsFunc(name, func(r rune) bool { return r < 32 || r == 127 })
}

func createSolutionFile(dir, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." || strings.EqualFold(name, ".asln") {
		return "", errors.New("Enter a name for the solution.")
	}
	if !strings.EqualFold(filepath.Ext(name), ".asln") {
		name += ".asln"
	}
	if !validSolutionName(name) || !filepath.IsLocal(name) || strings.ContainsAny(name, "<>\"|?*") {
		return "", errors.New("Enter a valid filename without folders.")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	if err := checkSolutionDirectory(dir); err != nil {
		return "", err
	}
	file, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return "", err
	}
	return name, file.Close()
}

func solutionNames(dir string) ([]string, error) {
	if err := checkSolutionDirectory(dir); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0)
	for _, entry := range entries {
		name := entry.Name()
		if !validSolutionName(name) {
			continue
		}
		if entry.Type().IsRegular() {
			info, err := entry.Info()
			if err == nil && info.Mode().IsRegular() {
				names = append(names, name)
			}
		}
	}
	return names, nil
}

func (p *peer) solutions(request invocation) (any, error) {
	action, value := "open", ""
	if len(request.Arguments) != 0 {
		if len(request.Arguments) != 1 || request.Arguments[0].TabID != solutionsTabID {
			return nil, errors.New("Invalid Agentic Solutions tab event.")
		}
		action, value = request.Arguments[0].Action, request.Arguments[0].Value
	}
	canCreate := p.canEdit && p.tabWidgets >= 12
	dir, err := solutionsDirectory()
	status, created := "", ""
	switch action {
	case "open":
		p.solutionPage = 0
		p.solutionCreating = false
	case "refresh", "refresh-files":
	case "previous":
		p.solutionPage = max(0, p.solutionPage-1)
	case "next":
		p.solutionPage++
	case "new-solution", "cancel-solution":
		if !canCreate {
			return nil, errors.New("Solution creation is unavailable.")
		}
		p.solutionCreating = action == "new-solution"
	case "create-solution":
		if !canCreate || !p.solutionCreating {
			return nil, errors.New("Start a new solution first.")
		}
		if err == nil {
			created, err = createSolutionFile(dir, value)
		}
		var pathError *os.PathError
		switch {
		case err == nil:
			p.solutionCreating = false
		case errors.Is(err, os.ErrExist):
			status = "A solution with that name already exists."
		case errors.As(err, &pathError):
			status = "Could not create a file in ~/.ced/solutions."
		default:
			status = err.Error()
		}
	default:
		return nil, errors.New("Unknown Agentic Solutions tab action.")
	}

	var names []string
	if dir != "" {
		names, err = solutionNames(dir)
	}
	if status == "" {
		switch {
		case errors.Is(err, os.ErrNotExist), err == nil && len(names) == 0:
			status = "No .asln files in ~/.ced/solutions."
		case err != nil:
			status = "Could not read ~/.ced/solutions."
		}
	}
	if index := slices.Index(names, created); index >= 0 {
		p.solutionPage = index / solutionsPageSize
	}
	p.solutionPage = min(p.solutionPage, max(0, (len(names)-1)/solutionsPageSize))
	start := p.solutionPage * solutionsPageSize
	page := append([]string{}, names[start:min(start+solutionsPageSize, len(names))]...)
	actions := make([]tabAction, 0, 3)
	if p.tabWidgets < 13 {
		actions = append(actions, tabAction{"refresh-files", "Refresh"})
	}
	if p.solutionCreating {
		actions = append(actions, tabAction{"cancel-solution", "Cancel"})
	}
	if start > 0 {
		actions = append(actions, tabAction{"previous", "Previous"})
	}
	if start+len(page) < len(names) {
		actions = append(actions, tabAction{"next", "Next"})
	}
	if status == "" && len(names) > solutionsPageSize {
		status = fmt.Sprintf("%d–%d of %d", start+1, start+len(page), len(names))
	}
	model := map[string]any{"heading": "", "text": status, "actions": actions}
	if p.tabWidgets >= 11 {
		model["solutions"] = page
	} else if len(page) != 0 {
		model["text"] = strings.TrimSpace(status + "\n" + strings.Join(page, "\n"))
	}
	if p.tabWidgets >= 13 {
		model["refreshSolution"] = "refresh-files"
	}
	if canCreate {
		model["createSolution"] = "new-solution"
		if p.solutionCreating {
			model["input"] = map[string]string{"id": "create-solution", "label": "Create", "placeholder": "Solution name"}
		}
	}
	return map[string]any{"tab": model}, nil
}
