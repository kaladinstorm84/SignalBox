package registry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// flatten moves every version in a typed registry into a new registry using
// the flat <name>/<version> layout from before typed folders.
func flatten(t *testing.T, typed string) string {
	t.Helper()
	flat := t.TempDir()
	for _, kind := range Kinds {
		names, _ := os.ReadDir(filepath.Join(typed, KindDir(kind)))
		for _, name := range names {
			versions, err := os.ReadDir(filepath.Join(typed, KindDir(kind), name.Name()))
			if err != nil {
				t.Fatal(err)
			}
			for _, v := range versions {
				if err := os.MkdirAll(filepath.Join(flat, name.Name()), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.Rename(filepath.Join(typed, KindDir(kind), name.Name(), v.Name()), filepath.Join(flat, name.Name(), v.Name())); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	return flat
}

func TestMigrateMovesFlatPackagesIntoKindFolders(t *testing.T) {
	cfg := publisher(t)
	writeFiles(t, cfg.Root, map[string]string{
		"knowledge-bases/handbook/guide.md": "Reference",
		"plugins/example/plugin.yaml":       "language: python\nentry: main.py\n",
		"plugins/example/main.py":           "print('ok')\n",
		// Named like the plugins folder, which migration must still create.
		"pipelines/plugins.yaml": "name: plugins\nagents:\n  - id: a\n    runtime: mock\n",
	})
	typed := newRegistry(t)
	for _, publish := range []func() (*Manifest, error){
		func() (*Manifest, error) { return typed.Publish(cfg, "flow", PublishOptions{}) },
		func() (*Manifest, error) { return typed.Publish(cfg, "flow", PublishOptions{}) },
		func() (*Manifest, error) { return typed.Publish(cfg, "plugins", PublishOptions{}) },
		func() (*Manifest, error) { return typed.PublishKnowledge(cfg, "handbook", "", PublishOptions{}) },
		func() (*Manifest, error) { return typed.PublishPlugin(cfg, "example", PublishOptions{}) },
	} {
		if _, err := publish(); err != nil {
			t.Fatal(err)
		}
	}
	flat := flatten(t, typed.Dir)
	// Manifests published before kinds existed have no kind and are pipelines.
	manifestPath := filepath.Join(flat, "flow", "0.1.0", ManifestFile)
	var old map[string]any
	data, _ := os.ReadFile(manifestPath)
	if err := json.Unmarshal(data, &old); err != nil {
		t.Fatal(err)
	}
	delete(old, "kind")
	data, _ = json.Marshal(old)
	if err := os.WriteFile(manifestPath, data, 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := Open(flat); err == nil || !strings.Contains(err.Error(), "signalbox registry migrate") {
		t.Fatalf("opened flat registry: %v", err)
	}
	moved, err := Migrate(flat)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range moved {
		got = append(got, m.To)
	}
	sort.Strings(got)
	if strings.Join(got, ",") != "knowledge/handbook/0.1.0,pipelines/flow/0.1.0,pipelines/flow/0.1.1,pipelines/plugins/0.1.0,plugins/example/0.1.0" {
		t.Fatalf("moved = %v", got)
	}
	r, err := Open(flat)
	if err != nil {
		t.Fatal(err)
	}
	results, err := r.Search("")
	if err != nil || len(results) != 4 {
		t.Fatalf("search = %+v, %v", results, err)
	}
	consumer := project(t, "version: 1\nruntimes:\n  mock: {type: mock}\n", nil)
	if _, err := r.Install(consumer, KindPipeline, "flow@0.1.0", InstallOptions{}); err != nil {
		t.Fatalf("install migrated kindless pipeline: %v", err)
	}
	if _, err := r.Install(consumer, KindPlugin, "example", InstallOptions{}); err != nil {
		t.Fatalf("install migrated plugin: %v", err)
	}
	if again, err := Migrate(flat); err != nil || len(again) != 0 {
		t.Fatalf("second migration = %+v, %v", again, err)
	}

	// A version present in both layouts needs a person to choose.
	data, _ = os.ReadFile(filepath.Join(flat, "pipelines", "flow", "0.1.1", ManifestFile))
	writeFiles(t, flat, map[string]string{"flow/0.1.1/" + ManifestFile: string(data)})
	if _, err := Migrate(flat); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("duplicate version = %v", err)
	}
}

func TestReadLockConvertsBareNames(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{LockFile: `{"packages": {
		"flow": {"version": "1.0.0"},
		"handbook": {"kind": "knowledge", "version": "2.0.0"},
		"plugin/example": {"version": "3.0.0"}
	}}`})
	lock, err := ReadLock(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(lock.Packages) != 3 ||
		lock.Packages["pipeline/flow"].Kind != KindPipeline ||
		lock.Packages["knowledge/handbook"].Version != "2.0.0" ||
		lock.Packages["plugin/example"].Kind != KindPlugin {
		t.Fatalf("lock = %+v", lock.Packages)
	}
}
