package registry

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kaladinstorm84/SignalBox/internal/pipeline"
)

// Migration is one package version moved out of the flat registry layout.
type Migration struct {
	Kind    string `json:"kind"`
	Name    string `json:"name"`
	Version string `json:"version"`
	To      string `json:"to"`
}

// legacyPackages lists packages stored in the flat layout used before typed
// folders (<registry>/<name>/<version>/manifest.json). Typed folders never
// match because package names, unlike versions, cannot contain dots.
func legacyPackages(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() || !ValidName(e.Name()) {
			continue
		}
		versions, err := os.ReadDir(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		for _, v := range versions {
			if !v.IsDir() || !pipeline.ValidVersion(v.Name()) {
				continue
			}
			if _, err := os.Stat(filepath.Join(dir, e.Name(), v.Name(), ManifestFile)); err == nil {
				names = append(names, e.Name())
				break
			}
		}
	}
	return names, nil
}

// Migrate moves flat-layout packages into their kind's folder. Each version
// directory is renamed whole, so manifests, files and digests are unchanged.
// A failed migration can be rerun; versions already moved are not revisited.
func Migrate(dir string) ([]Migration, error) {
	if err := checkRegistryDir(dir); err != nil {
		return nil, err
	}
	names, err := legacyPackages(dir)
	if err != nil {
		return nil, fmt.Errorf("registry %s: %w", dir, err)
	}
	moved := []Migration{}
	for _, name := range names {
		legacyDir := filepath.Join(dir, name)
		entries, err := os.ReadDir(legacyDir)
		if err != nil {
			return moved, err
		}
		for _, e := range entries {
			if !e.IsDir() || !pipeline.ValidVersion(e.Name()) {
				continue
			}
			version := e.Name()
			from := filepath.Join(legacyDir, version)
			data, err := os.ReadFile(filepath.Join(from, ManifestFile))
			if errors.Is(err, os.ErrNotExist) {
				// Never advertised: publishing writes the manifest last.
				continue
			}
			if err != nil {
				return moved, err
			}
			var m Manifest
			if err := json.Unmarshal(data, &m); err != nil {
				return moved, fmt.Errorf("package %s@%s: invalid manifest: %w", name, version, err)
			}
			if m.Name != name || m.Version != version {
				return moved, fmt.Errorf("package %s@%s: manifest names %s@%s", name, version, m.Name, m.Version)
			}
			kind := m.PackageKind()
			if err := checkKind(kind); err != nil {
				return moved, fmt.Errorf("package %s@%s: %w", name, version, err)
			}
			to := filepath.Join(dir, kindDirs[kind], name, version)
			if _, err := os.Lstat(to); err == nil {
				return moved, fmt.Errorf("cannot migrate %s@%s: %s already exists; remove one of the copies and rerun migrate", name, version, to)
			}
			if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
				return moved, err
			}
			if err := os.Rename(from, to); err != nil {
				return moved, fmt.Errorf("moving %s@%s: %w", name, version, err)
			}
			rel, _ := filepath.Rel(dir, to)
			moved = append(moved, Migration{Kind: kind, Name: name, Version: version, To: filepath.ToSlash(rel)})
		}
		// Only removes the old directory once it is empty; a package named
		// like a kind folder may now hold that kind's packages.
		_ = os.Remove(legacyDir)
	}
	return moved, nil
}
