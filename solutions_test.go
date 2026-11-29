package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSolutionsSidebar(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	dir := filepath.Join(home, ".ced", "solutions")
	p := peer{tabWidgets: 11}
	modelFor := func(action string) map[string]any {
		t.Helper()
		params := fmt.Sprintf(`{"commandId":%q,"arguments":[{"tabId":%q,"action":%q}]}`, sidebarCommand, solutionsTabID, action)
		result, err := p.invoke([]byte(params))
		if err != nil {
			t.Fatal(err)
		}
		return result.(map[string]any)["tab"].(map[string]any)
	}
	if model := modelFor("open"); model["text"] != "No .asln files in ~/.ced/solutions." {
		t.Fatalf("unexpected empty state: %v", model)
	}
	if err := os.MkdirAll(filepath.Join(dir, "folder.asln"), 0755); err != nil {
		t.Fatal(err)
	}
	write := func(name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("00.ASLN")
	for i := 1; i < solutionsPageSize; i++ {
		write(fmt.Sprintf("%02d.asln", i))
	}
	write("z.asln")
	write("legacy.alsn")
	_ = os.Symlink(filepath.Join(dir, "z.asln"), filepath.Join(dir, "link.asln"))

	first := modelFor("refresh-files")["solutions"].([]string)
	if len(first) != solutionsPageSize || first[0] != "00.ASLN" || first[len(first)-1] != "31.asln" {
		t.Fatalf("unexpected first page: %v", first)
	}
	if second := modelFor("next")["solutions"].([]string); !slices.Equal(second, []string{"z.asln"}) {
		t.Fatalf("unexpected second page: %v", second)
	}
	if err := os.Remove(filepath.Join(dir, "z.asln")); err != nil {
		t.Fatal(err)
	}
	if latest := modelFor("refresh-files")["solutions"].([]string); !slices.Equal(latest, first) {
		t.Fatalf("refresh did not return to the first page: %v", latest)
	}
	p.tabWidgets = 13
	if model := modelFor("refresh-files"); model["refreshSolution"] != "refresh-files" || len(model["actions"].([]tabAction)) != 0 {
		t.Fatalf("expected only the icon refresh control: %v", model)
	}

	p.tabWidgets = 10
	if model := modelFor("open"); model["solutions"] != nil || model["text"] == "" {
		t.Fatalf("unexpected model for an older host: %v", model)
	}
}

func TestCreateSolutionFromSidebar(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	p := peer{canEdit: true, tabWidgets: 12}
	invoke := func(action, value string) (map[string]any, error) {
		t.Helper()
		params := fmt.Sprintf(`{"commandId":%q,"arguments":[{"tabId":%q,"action":%q,"value":%q}]}`,
			sidebarCommand, solutionsTabID, action, value)
		result, err := p.invoke([]byte(params))
		if err != nil {
			return nil, err
		}
		return result.(map[string]any)["tab"].(map[string]any), nil
	}
	modelFor := func(action, value string) map[string]any {
		t.Helper()
		model, err := invoke(action, value)
		if err != nil {
			t.Fatal(err)
		}
		return model
	}
	if _, err := invoke("create-solution", "Original"); err == nil {
		t.Fatal("creation without opening the form was accepted")
	}
	if model := modelFor("open", ""); model["createSolution"] != "new-solution" || model["input"] != nil {
		t.Fatalf("unexpected initial model: %v", model)
	}
	if model := modelFor("new-solution", ""); model["input"] == nil {
		t.Fatal("the + action did not add a creation form")
	}
	if model := modelFor("create-solution", "../Outside"); model["input"] == nil || model["text"] != "Enter a valid filename without folders." {
		t.Fatalf("traversal was not rejected: %v", model)
	}
	model := modelFor("create-solution", " Design ")
	if model["input"] != nil || !slices.Equal(model["solutions"].([]string), []string{"Design.asln"}) {
		t.Fatalf("created file did not appear in the list: %v", model)
	}
	path := filepath.Join(home, ".ced", "solutions", "Design.asln")
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parseGraph(string(contents)); err != nil {
		t.Fatalf("created file did not contain a valid empty diagram: %v", err)
	}
	const existing = "{\"nodes\":[],\"links\":[]}\n"
	if err := os.WriteFile(path, []byte(existing), 0600); err != nil {
		t.Fatal(err)
	}
	modelFor("new-solution", "")
	model = modelFor("create-solution", "Design.asln")
	if model["input"] == nil || model["text"] != "A solution with that name already exists." {
		t.Fatalf("existing file was not reported: %v", model)
	}
	contents, err = os.ReadFile(path)
	if err != nil || string(contents) != existing {
		t.Fatalf("existing contents changed: %q (%v)", contents, err)
	}
	modelFor("cancel-solution", "")
	p.canEdit = false
	if model := modelFor("open", ""); model["createSolution"] != nil {
		t.Fatal("read-only tabs still offer creation")
	}
	if _, err := invoke("new-solution", ""); err == nil {
		t.Fatal("read-only extension accepted creation")
	}
}
