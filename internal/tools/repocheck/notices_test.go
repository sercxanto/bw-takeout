package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The tests of this file belong to the change first-release-candidate,
// requirement "Notices of third-party code ship with every binary" of the
// spec release-distribution. They use a fake module cache.

// fakeCache is a module cache with a license file per module, a GOROOT
// and the modules each platform links.
type fakeCache struct {
	t         *testing.T
	root      string
	goVersion string
	// linked are the modules per platform "goos/goarch"; the key "" holds
	// the modules of every platform.
	linked map[string][]noticeModule
}

func newFakeCache(t *testing.T) *fakeCache {
	t.Helper()
	c := &fakeCache{t: t, root: t.TempDir(), goVersion: "go1.27.3", linked: map[string][]noticeModule{}}
	writeFile(t, filepath.Join(c.root, "goroot"), "LICENSE", "Copyright 2009 The Go Authors.\nBSD license text.\n")
	c.add("", "example.org/a", "v1.0.0", "LICENSE", "License of a v1.0.0\n")
	c.add("", "example.org/b", "v0.2.0", "COPYING", "License of b\r\nwith CRLF\r\n")
	c.add("windows/amd64", "example.org/win", "v0.1.0", "LICENSE", "License of win\n")
	return c
}

// add places a module with its license file into the cache and makes the
// platform link it.
func (c *fakeCache) add(platform, path, version, licenseFile, license string) {
	c.t.Helper()
	dir := filepath.Join(c.root, "mod", path+"@"+version)
	if licenseFile != "" {
		writeFile(c.t, dir, licenseFile, license)
	} else if err := os.MkdirAll(dir, 0o755); err != nil {
		c.t.Fatal(err)
	}
	c.linked[platform] = append(c.linked[platform], noticeModule{Path: path, Version: version, Dir: dir})
}

// raise replaces the version of a linked module with a new one.
func (c *fakeCache) raise(path, version string) {
	c.t.Helper()
	for platform, mods := range c.linked {
		for i, m := range mods {
			if m.Path == path {
				c.linked[platform] = append(mods[:i:i], mods[i+1:]...)
				c.add(platform, path, version, "LICENSE", "License of "+path+" "+version+"\n")
				return
			}
		}
	}
	c.t.Fatalf("no module %s", path)
}

func (c *fakeCache) source() noticeSource {
	return noticeSource{
		modules: func(goos, goarch string) ([]noticeModule, error) {
			return append(append([]noticeModule(nil), c.linked[""]...), c.linked[goos+"/"+goarch]...), nil
		},
		toolchain: func() (string, string, error) {
			return c.goVersion, filepath.Join(c.root, "goroot"), nil
		},
	}
}

func runNotices(t *testing.T, dir string, check bool, src noticeSource) (int, string, string) {
	t.Helper()
	var stdout, stderr strings.Builder
	code := notices(dir, check, src, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func readNotices(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, NoticesName))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Scenario "Up to date", and the content of the generated file.
func TestNoticesUpToDate(t *testing.T) {
	c := newFakeCache(t)
	dir := t.TempDir()
	if code, out, errOut := runNotices(t, dir, false, c.source()); code != 0 || out != "" || errOut != "" {
		t.Fatalf("generate: exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	if code, out, errOut := runNotices(t, dir, true, c.source()); code != 0 || out != "" || errOut != "" {
		t.Fatalf("check: exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	text := readNotices(t, dir)
	// The standard library first, then the modules sorted by path, the
	// module of one platform included.
	var order []int
	for _, h := range []string{"\n## Go standard library\n\nVersion: go1.27.3\n", "\n## example.org/a\n\nVersion: v1.0.0\n", "\n## example.org/b\n\nVersion: v0.2.0\n", "\n## example.org/win\n\nVersion: v0.1.0\n"} {
		i := strings.Index(text, h)
		if i < 0 {
			t.Fatalf("file lacks %q\n%s", h, text)
		}
		order = append(order, i)
	}
	for i := 1; i < len(order); i++ {
		if order[i] < order[i-1] {
			t.Errorf("entries out of order\n%s", text)
		}
	}
	for _, want := range []string{"```text\nLicense of a v1.0.0\n```\n", "```text\nLicense of b\nwith CRLF\n```\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("file lacks %q", want)
		}
	}
	// A checkout with CRLF line endings still passes.
	writeFile(t, dir, NoticesName, strings.ReplaceAll(text, "\n", "\r\n"))
	if code, out, _ := runNotices(t, dir, true, c.source()); code != 0 {
		t.Errorf("CRLF checkout: exit %d, stdout %q", code, out)
	}
}

// Scenario "Standard library": the file names it with its license text.
func TestNoticesNameTheStandardLibrary(t *testing.T) {
	c := newFakeCache(t)
	dir := t.TempDir()
	runNotices(t, dir, false, c.source())
	if text := readNotices(t, dir); !strings.Contains(text, "## Go standard library\n\nVersion: go1.27.3\n\n```text\nCopyright 2009 The Go Authors.\nBSD license text.\n```\n") {
		t.Errorf("no standard library entry\n%s", text)
	}
}

// Scenario "Dependency raised": the check fails and names the module.
func TestNoticesDependencyRaised(t *testing.T) {
	c := newFakeCache(t)
	dir := t.TempDir()
	runNotices(t, dir, false, c.source())
	c.raise("example.org/a", "v1.1.0")
	code, out, _ := runNotices(t, dir, true, c.source())
	if code != 1 || !strings.Contains(out, "example.org/a: the version or the license text differs from example.org/a v1.1.0") || strings.Contains(out, "example.org/b") {
		t.Errorf("exit %d, stdout %q", code, out)
	}
}

// A changed toolchain changes the entry of the standard library.
func TestNoticesGoVersionRaised(t *testing.T) {
	c := newFakeCache(t)
	dir := t.TempDir()
	runNotices(t, dir, false, c.source())
	c.goVersion = "go1.27.4"
	code, out, _ := runNotices(t, dir, true, c.source())
	if code != 1 || !strings.Contains(out, "Go standard library: the version or the license text differs") {
		t.Errorf("exit %d, stdout %q", code, out)
	}
}

// Scenario "New dependency": the check fails and names the module.
func TestNoticesNewDependency(t *testing.T) {
	c := newFakeCache(t)
	dir := t.TempDir()
	runNotices(t, dir, false, c.source())
	c.add("darwin/arm64", "example.org/new", "v0.0.1", "LICENSE", "License of new\n")
	code, out, _ := runNotices(t, dir, true, c.source())
	if code != 1 || !strings.Contains(out, "example.org/new v0.0.1 is linked but not in "+NoticesName) {
		t.Errorf("exit %d, stdout %q", code, out)
	}
}

// A module that is no longer linked fails the check as well.
func TestNoticesModuleRemoved(t *testing.T) {
	c := newFakeCache(t)
	dir := t.TempDir()
	runNotices(t, dir, false, c.source())
	delete(c.linked, "windows/amd64")
	code, out, _ := runNotices(t, dir, true, c.source())
	if code != 1 || !strings.Contains(out, "example.org/win is in "+NoticesName+" but no longer linked") {
		t.Errorf("exit %d, stdout %q", code, out)
	}
}

// A license text changed by hand fails the check.
func TestNoticesEditedByHand(t *testing.T) {
	c := newFakeCache(t)
	dir := t.TempDir()
	runNotices(t, dir, false, c.source())
	writeFile(t, dir, NoticesName, strings.Replace(readNotices(t, dir), "License of b", "License of B", 1))
	code, out, _ := runNotices(t, dir, true, c.source())
	if code != 1 || !strings.Contains(out, "example.org/b: the version or the license text differs") {
		t.Errorf("exit %d, stdout %q", code, out)
	}
}

// A module without a license file fails the run and writes nothing.
func TestNoticesModuleWithoutLicense(t *testing.T) {
	for _, check := range []bool{false, true} {
		c := newFakeCache(t)
		c.add("linux/arm64", "example.org/unlicensed", "v1.0.0", "", "")
		dir := t.TempDir()
		code, _, errOut := runNotices(t, dir, check, c.source())
		if code != 1 || !strings.Contains(errOut, "module example.org/unlicensed v1.0.0: no license file") {
			t.Errorf("check %v: exit %d, stderr %q", check, code, errOut)
		}
		if _, err := os.Stat(filepath.Join(dir, NoticesName)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("check %v: the file was written: %v", check, err)
		}
	}
}

func TestNoticesMissingFile(t *testing.T) {
	code, out, _ := runNotices(t, t.TempDir(), true, newFakeCache(t).source())
	if code != 1 || !strings.Contains(out, "run mise run notices") {
		t.Errorf("exit %d, stdout %q", code, out)
	}
}

func TestNoticesFenceAroundBackticks(t *testing.T) {
	c := newFakeCache(t)
	c.add("", "example.org/ticks", "v1.0.0", "LICENSE", "Text with ```` four backticks\n")
	dir := t.TempDir()
	runNotices(t, dir, false, c.source())
	if text := readNotices(t, dir); !strings.Contains(text, "`````text\nText with ```` four backticks\n`````\n") {
		t.Errorf("fence\n%s", text)
	}
}

func TestParseModules(t *testing.T) {
	out := `{"ImportPath":"fmt"}
{"Module":{"Path":"github.com/sercxanto/bw-takeout","Main":true,"Dir":"/src"}}
{"Module":{"Path":"example.org/a","Version":"v1.0.0","Dir":"/mod/a"}}
{"Module":{"Path":"example.org/r","Version":"v1.0.0","Dir":"/mod/r","Replace":{"Path":"example.org/fork","Version":"v1.0.1","Dir":"/mod/fork"}}}
`
	mods, err := parseModules([]byte(out))
	if err != nil {
		t.Fatal(err)
	}
	want := []noticeModule{{"example.org/a", "v1.0.0", "/mod/a"}, {"example.org/fork", "v1.0.1", "/mod/fork"}}
	if len(mods) != len(want) || mods[0] != want[0] || mods[1] != want[1] {
		t.Errorf("modules %+v", mods)
	}
	if _, err := parseModules([]byte("{")); err == nil {
		t.Error("broken output accepted")
	}
}
