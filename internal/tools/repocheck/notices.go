package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// NoticesName is the file of third-party notices in the repository root
// (design D7 of the change first-release-candidate).
const NoticesName = "THIRD_PARTY_NOTICES.md"

// stdlibName is the heading of the Go standard library and runtime.
const stdlibName = "Go standard library"

// licenseNames are the names of a license file at the root of a module
// directory, in the order they are tried. Most modules use LICENSE;
// github.com/BurntSushi/toml uses COPYING.
var licenseNames = []string{"LICENSE", "LICENSE.md", "LICENSE.txt", "COPYING", "COPYING.md", "COPYING.txt"}

// noticePlatforms are the platforms whose linked modules the file lists:
// the archives of a release and the Windows build that a later archive
// needs. The x/sys files differ per system.
var noticePlatforms = [][2]string{{"linux", "amd64"}, {"linux", "arm64"}, {"darwin", "arm64"}, {"windows", "amd64"}}

// noticeModule is a module linked into the command.
type noticeModule struct {
	Path, Version, Dir string
}

// noticeSource gives the linked modules of a platform and the Go toolchain.
// Tests replace it with a fake module cache.
type noticeSource struct {
	// modules lists the modules of the command for one platform, without
	// the main module and the standard library.
	modules func(goos, goarch string) ([]noticeModule, error)
	// toolchain returns the Go version and GOROOT.
	toolchain func() (version, root string, err error)
}

// goSource asks the go command in dir.
func goSource(dir string) noticeSource {
	return noticeSource{
		modules: func(goos, goarch string) ([]noticeModule, error) {
			out, err := goCommand(dir, []string{"GOOS=" + goos, "GOARCH=" + goarch, "CGO_ENABLED=0"},
				"list", "-deps", "-json=Module", "./cmd/bw-takeout")
			if err != nil {
				return nil, fmt.Errorf("go list for %s/%s: %w", goos, goarch, err)
			}
			return parseModules(out)
		},
		toolchain: func() (string, string, error) {
			out, err := goCommand(dir, nil, "env", "GOVERSION", "GOROOT")
			if err != nil {
				return "", "", fmt.Errorf("go env: %w", err)
			}
			fields := strings.Split(strings.TrimSpace(strings.ReplaceAll(string(out), "\r\n", "\n")), "\n")
			if len(fields) != 2 || fields[0] == "" || fields[1] == "" {
				return "", "", fmt.Errorf("go env printed %q", out)
			}
			return fields[0], fields[1], nil
		},
	}
}

// goCommand runs the go command in dir with extra environment variables.
func goCommand(dir string, env []string, args ...string) ([]byte, error) {
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), env...)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%w: %s", err, bytes.TrimSpace(errOut.Bytes()))
	}
	return out.Bytes(), nil
}

// parseModules reads the package stream of go list -json and returns the
// modules other than the main module. A replaced module counts with its
// replacement, which is what the build links.
func parseModules(data []byte) ([]noticeModule, error) {
	type mod struct {
		Path, Version, Dir string
		Main               bool
		Replace            *mod
	}
	var out []noticeModule
	dec := json.NewDecoder(bytes.NewReader(data))
	for {
		var pkg struct{ Module *mod }
		if err := dec.Decode(&pkg); errors.Is(err, io.EOF) {
			return out, nil
		} else if err != nil {
			return nil, fmt.Errorf("go list output: %w", err)
		}
		m := pkg.Module
		if m == nil || m.Main {
			continue
		}
		if m.Replace != nil {
			m = m.Replace
		}
		out = append(out, noticeModule{Path: m.Path, Version: m.Version, Dir: m.Dir})
	}
}

// notice is one entry of the file: a heading, a version and a license.
type notice struct {
	name, version, license string
}

// collectNotices returns the Go standard library first, then the union of
// the modules of every platform, sorted by module path.
func collectNotices(src noticeSource) ([]notice, error) {
	goVersion, root, err := src.toolchain()
	if err != nil {
		return nil, err
	}
	stdlib, err := readLicense(root)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", stdlibName, err)
	}
	byPath := map[string]noticeModule{}
	for _, p := range noticePlatforms {
		mods, err := src.modules(p[0], p[1])
		if err != nil {
			return nil, err
		}
		for _, m := range mods {
			if prev, ok := byPath[m.Path]; ok && prev.Version != m.Version {
				return nil, fmt.Errorf("module %s has versions %s and %s on different platforms", m.Path, prev.Version, m.Version)
			}
			byPath[m.Path] = m
		}
	}
	paths := make([]string, 0, len(byPath))
	for p := range byPath {
		paths = append(paths, p)
	}
	slices.Sort(paths)
	notices := []notice{{name: stdlibName, version: goVersion, license: stdlib}}
	for _, p := range paths {
		m := byPath[p]
		text, err := readLicense(m.Dir)
		if err != nil {
			return nil, fmt.Errorf("module %s %s: %w", m.Path, m.Version, err)
		}
		notices = append(notices, notice{name: m.Path, version: m.Version, license: text})
	}
	return notices, nil
}

// readLicense reads the first license file of licenseNames at the root of
// dir, with line feeds only. A directory without one fails.
func readLicense(dir string) (string, error) {
	if dir == "" {
		return "", errors.New("no directory in the module cache; run go mod download")
	}
	for _, name := range licenseNames {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		if strings.TrimSpace(text) == "" {
			return "", fmt.Errorf("the %s file in %s is empty", name, dir)
		}
		return strings.TrimRight(text, "\n") + "\n", nil
	}
	return "", fmt.Errorf("no license file (%s) in %s", strings.Join(licenseNames, ", "), dir)
}

const noticesPreface = `# Third-Party Notices

The bw-takeout executable contains the Go standard library and runtime and
the modules below, each under its own license. Their license texts follow.
Every release archive ships this file next to the executable.

This file is generated by ` + "`mise run notices`" + ` from the modules that the
command links on linux/amd64, linux/arm64, darwin/arm64 and windows/amd64.
Do not edit it by hand; ` + "`mise run lint`" + ` fails when it does not match
go.mod.
`

// fence returns a code fence longer than any run of backticks in text.
func fence(text string) string {
	longest, run := 0, 0
	for _, r := range text {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return strings.Repeat("`", max(3, longest+1))
}

// renderNotices writes the file.
func renderNotices(notices []notice) string {
	var b strings.Builder
	b.WriteString(noticesPreface)
	for _, n := range notices {
		f := fence(n.license)
		fmt.Fprintf(&b, "\n## %s\n\nVersion: %s\n\n%stext\n%s%s\n", n.name, n.version, f, n.license, f)
	}
	return b.String()
}

// splitNotices returns the entries of a notices file by heading, for the
// message of the check.
func splitNotices(text string) map[string]string {
	out := map[string]string{}
	parts := strings.Split(text, "\n## ")
	for _, p := range parts[1:] {
		name, _, _ := strings.Cut(p, "\n")
		out[name] = p
	}
	return out
}

// notices writes the notices file in dir, or with check compares it and
// names each module whose entry is missing, differs or is no longer linked.
func notices(dir string, check bool, src noticeSource, stdout, stderr io.Writer) int {
	ns, err := collectNotices(src)
	if err != nil {
		fmt.Fprintln(stderr, "notices:", err)
		return 1
	}
	want := renderNotices(ns)
	path := filepath.Join(dir, NoticesName)
	if !check {
		if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
			fmt.Fprintln(stderr, "notices:", err)
			return 2
		}
		return 0
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(stdout, "%s cannot be read: %v; run mise run notices\n", NoticesName, err)
		return 1
	}
	got := strings.ReplaceAll(string(data), "\r\n", "\n")
	if got == want {
		return 0
	}
	have, need := splitNotices(got), splitNotices(want)
	var lines []string
	for _, n := range ns {
		switch entry, ok := have[n.name]; {
		case !ok:
			lines = append(lines, fmt.Sprintf("%s %s is linked but not in %s", n.name, n.version, NoticesName))
		case entry != need[n.name]:
			lines = append(lines, fmt.Sprintf("%s: the version or the license text differs from %s %s", n.name, n.name, n.version))
		}
	}
	for name := range have {
		if _, ok := need[name]; !ok {
			lines = append(lines, fmt.Sprintf("%s is in %s but no longer linked", name, NoticesName))
		}
	}
	slices.Sort(lines)
	if len(lines) == 0 {
		lines = append(lines, fmt.Sprintf("%s differs from the generated file outside the module entries", NoticesName))
	}
	for _, l := range lines {
		fmt.Fprintln(stdout, l)
	}
	fmt.Fprintf(stdout, "%s does not match the linked modules; run mise run notices\n", NoticesName)
	return 1
}
