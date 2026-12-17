package cli

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/kaladinstorm84/SignalBox/internal/config"
	"github.com/kaladinstorm84/SignalBox/internal/registry"
)

const registryUsage = `Usage:
  signalbox registry search [query]
  signalbox registry versions <kind> <name>
  signalbox registry show <kind> <name[@version]> [--file path]
  signalbox registry publish <pipeline> [--version x.y.z] [--by name]
  signalbox registry publish-knowledge <base> [--version x.y.z] [--description text] [--by name]
  signalbox registry publish-plugin <name> [--version x.y.z] [--by name]
  signalbox registry install <kind> <name[@version]> [--digest sha256:...] [--force]
  signalbox registry installed
  signalbox registry migrate

Flags:
  --registry path    Registry directory (default: registry.path in signalbox.yaml)

<kind> is pipeline, knowledge or plugin. Each kind has its own folder and
namespace in the registry, so a pipeline and a knowledge base can share a
name. The kind may be omitted when only one kind publishes the name.

The registry shares pipeline, plugin and knowledge-base packages through a directory
or file share. Published versions are immutable; installs verify every file's
sha256 and the package digest, validate pipelines against this project's
runtimes, and record the result in
signalbox.lock.json. "migrate" moves packages from the older flat
<registry>/<name>/<version> layout into pipelines/, knowledge/ and plugins/.
`

// cmdRegistry works directly on the registry directory and the project in
// the current directory.
func cmdRegistry(args []string, out io.Writer) error {
	a, err := parseOpsArgs(args, []string{"registry", "file", "version", "by", "digest", "description"}, []string{"force"})
	if err != nil {
		return err
	}
	if len(a.positional) == 0 {
		return fmt.Errorf("missing registry command\n\n%s", registryUsage)
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	cfg, err := config.Load(cwd)
	if err != nil {
		return err
	}
	sub, rest := a.positional[0], a.positional[1:]
	if sub == "installed" {
		return registryInstalled(cfg, out)
	}
	dir := cfg.RegistryPath()
	if flag := a.value("registry"); flag != "" {
		dir = config.ResolveRegistryPath(cwd, flag)
	}
	if sub == "migrate" {
		if len(rest) != 0 {
			return fmt.Errorf("usage: signalbox registry migrate [--registry path]")
		}
		return registryMigrate(dir, out)
	}
	reg, err := registry.Open(dir)
	if err != nil {
		return err
	}
	need := func(n int, usage string) error {
		if len(rest) != n {
			return fmt.Errorf("usage: signalbox registry %s", usage)
		}
		return nil
	}
	// packageArgs accepts "<kind> <ref>", or "<ref>" when only one kind
	// publishes the name.
	packageArgs := func(usage string) (string, string, error) {
		switch len(rest) {
		case 1:
			name, _, _ := strings.Cut(rest[0], "@")
			kind, err := reg.KindOf(name)
			return kind, rest[0], err
		case 2:
			kind, ok := registry.ParseKind(rest[0])
			if !ok {
				return "", "", fmt.Errorf("unknown package type %q (use pipeline, knowledge or plugin)\nusage: signalbox registry %s", rest[0], usage)
			}
			return kind, rest[1], nil
		}
		return "", "", fmt.Errorf("usage: signalbox registry %s", usage)
	}

	switch sub {
	case "search":
		results, err := reg.Search(strings.Join(rest, " "))
		if err != nil {
			return err
		}
		if len(results) == 0 {
			fmt.Fprintln(out, "no packages found")
			return nil
		}
		w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
		fmt.Fprintln(w, "KIND\tNAME\tLATEST\tVERSIONS\tDESCRIPTION")
		for _, s := range results {
			fmt.Fprintf(w, "%s\t%s\t%s\t%d\t%s\n", s.Kind, s.Name, s.Latest, len(s.Versions), oneLine(s.Description, 70))
		}
		return w.Flush()
	case "versions":
		kind, name, err := packageArgs("versions <kind> <name>")
		if err != nil {
			return err
		}
		versions, err := reg.Versions(kind, name)
		if err != nil {
			return err
		}
		for _, v := range versions {
			m, err := reg.Manifest(kind, name, v)
			if err != nil {
				return err
			}
			fmt.Fprintf(out, "%s\t%s\t%s\n", v, m.PublishedAt.Local().Format("2006-01-02 15:04"), m.Digest)
		}
	case "show":
		kind, ref, err := packageArgs("show <kind> <name[@version]> [--file path]")
		if err != nil {
			return err
		}
		name, version, err := reg.Resolve(kind, ref)
		if err != nil {
			return err
		}
		m, err := reg.Manifest(kind, name, version)
		if err != nil {
			return err
		}
		if file := a.value("file"); file != "" {
			data, err := reg.ReadFile(m, file)
			if err != nil {
				return err
			}
			_, err = out.Write(data)
			return err
		}
		fmt.Fprintf(out, "%s@%s\n", m.Name, m.Version)
		fmt.Fprintf(out, "Kind: %s\n", m.PackageKind())
		if m.Description != "" {
			fmt.Fprintf(out, "%s\n", strings.TrimSpace(m.Description))
		}
		fmt.Fprintf(out, "\nPublished: %s", m.PublishedAt.Local().Format("2006-01-02 15:04"))
		if m.PublishedBy != "" {
			fmt.Fprintf(out, " by %s", m.PublishedBy)
		}
		fmt.Fprintf(out, "\nSchema:    %d\nDigest:    %s\nEntry:     %s\n", m.SchemaVersion, m.Digest, m.Entry)
		if len(m.Runtimes) > 0 {
			fmt.Fprintf(out, "Runtimes:  %s\n", strings.Join(m.Runtimes, ", "))
		}
		if len(m.Params) > 0 {
			fmt.Fprintf(out, "Params:    %s\n", strings.Join(m.Params, ", "))
		}
		fmt.Fprintln(out, "Files:")
		for _, f := range m.Files {
			fmt.Fprintf(out, "  %s  %6d  %s\n", f.SHA256[:12], f.Size, f.Path)
		}
	case "publish", "publish-knowledge", "publish-plugin":
		if err := need(1, sub+" <name> [--version x.y.z]"); err != nil {
			return err
		}
		by := a.value("by")
		if by == "" {
			by = cliUser()
		}
		opts := registry.PublishOptions{Version: a.value("version"), By: by}
		var m *registry.Manifest
		if sub == "publish-plugin" {
			m, err = reg.PublishPlugin(cfg, rest[0], opts)
		} else if sub == "publish-knowledge" {
			m, err = reg.PublishKnowledge(cfg, rest[0], a.value("description"), opts)
		} else {
			m, err = reg.Publish(cfg, rest[0], opts)
		}
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "published %s %s@%s (%d files, %s)\n", m.PackageKind(), m.Name, m.Version, len(m.Files), m.Digest)
	case "install":
		kind, ref, err := packageArgs("install <kind> <name[@version]> [--digest sha256:...] [--force]")
		if err != nil {
			return err
		}
		result, err := reg.Install(cfg, kind, ref, registry.InstallOptions{Digest: a.value("digest"), Force: a.switches["force"]})
		if err != nil {
			return err
		}
		m := result.Manifest
		fmt.Fprintf(out, "installed %s %s@%s (%s)\n", kind, m.Name, m.Version, m.Digest)
		for _, f := range result.Written {
			fmt.Fprintf(out, "  added     %s\n", f)
		}
		for _, f := range result.Replaced {
			fmt.Fprintf(out, "  replaced  %s\n", f)
		}
		for _, f := range result.Removed {
			fmt.Fprintf(out, "  removed   %s\n", f)
		}
		for _, f := range result.Skipped {
			fmt.Fprintf(out, "  unchanged %s\n", f)
		}
	default:
		return fmt.Errorf("unknown registry command %q\n\n%s", sub, registryUsage)
	}
	return nil
}

func registryInstalled(cfg *config.Config, out io.Writer) error {
	lock, err := registry.ReadLock(cfg.Root)
	if err != nil {
		return err
	}
	if len(lock.Packages) == 0 {
		fmt.Fprintln(out, "no packages installed")
		return nil
	}
	w := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "KIND\tNAME\tVERSION\tINSTALLED\tDIGEST")
	for _, key := range sortedNames(lock.Packages) {
		e := lock.Packages[key]
		kind, name := registry.SplitLockKey(key)
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", kind, name, e.Version, e.InstalledAt.Local().Format("2006-01-02 15:04"), e.Digest)
	}
	return w.Flush()
}

func registryMigrate(dir string, out io.Writer) error {
	moved, err := registry.Migrate(dir)
	for _, m := range moved {
		fmt.Fprintf(out, "moved %s %s@%s to %s\n", m.Kind, m.Name, m.Version, m.To)
	}
	if err != nil {
		return err
	}
	if len(moved) == 0 {
		fmt.Fprintf(out, "registry %s already uses pipelines/, knowledge/ and plugins/ folders\n", dir)
	} else {
		fmt.Fprintf(out, "migrated %d package version(s); manifests and digests are unchanged\n", len(moved))
	}
	return nil
}

func sortedNames(m map[string]registry.LockEntry) []string {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
