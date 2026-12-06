package profile

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net"
	"net/url"
	"regexp"
	"strings"
)

// hashDigits is the number of hexadecimal digits of the SHA-256 of the
// normalized server address in a profile name (design D2 of the change
// reuse-cli-profile).
const hashDigits = 16

// maxHostLength bounds the host part of a profile name, so that the name
// stays far below the limits of file names on every platform.
const maxHostLength = 64

// ErrServer is returned for a server address that cannot name a profile.
var ErrServer = errors.New("server address cannot name a profile")

var keptPattern = regexp.MustCompile(`^[a-z0-9._-]+-[0-9a-f]{16}$`)

// NormalizeServer returns the normalized form of a server address: the
// scheme, the host in lowercase, the port unless it is the default 443, and
// the path without trailing slashes. A query and a fragment are kept. The
// address must have a scheme and a host.
func NormalizeServer(address string) (string, error) {
	u, err := url.Parse(address)
	if err != nil || u.Scheme == "" || u.Opaque != "" || u.Hostname() == "" {
		return "", ErrServer
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	if port == "443" && scheme == "https" {
		port = ""
	}
	if port != "" || strings.Contains(host, ":") {
		// An IPv6 address keeps its brackets.
		host = net.JoinHostPort(host, port)
		if port == "" {
			host = strings.TrimSuffix(host, ":")
		}
	}
	s := scheme + "://" + host + strings.TrimRight(u.EscapedPath(), "/")
	if u.RawQuery != "" || u.ForceQuery {
		s += "?" + u.RawQuery
	}
	if u.Fragment != "" {
		s += "#" + u.EscapedFragment()
	}
	return s, nil
}

// SameServer reports whether two addresses have the same normalized form.
// An address that does not normalize matches nothing.
func SameServer(a, b string) bool {
	na, err := NormalizeServer(a)
	if err != nil {
		return false
	}
	nb, err := NormalizeServer(b)
	return err == nil && na == nb
}

// Name returns the name of the kept profile of a server: the host in
// lowercase, a hyphen and the first 16 hexadecimal digits of the SHA-256
// of the normalized address (design D2). A character of the host other
// than a lowercase letter, a digit, a dot or a hyphen becomes an
// underscore, and a host whose first label is a reserved device name of
// Windows, such as con or com1, gets a leading underscore, so that the
// name is valid as a file name on Linux, macOS and Windows (second review
// of 6 December 2026, finding C3).
func Name(server string) (string, error) {
	norm, err := NormalizeServer(server)
	if err != nil {
		return "", err
	}
	u, err := url.Parse(norm)
	if err != nil {
		return "", ErrServer
	}
	host := []byte(u.Hostname())
	for i, c := range host {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '.' || c == '-') {
			host[i] = '_'
		}
	}
	if label, _, _ := strings.Cut(string(host), "."); reservedOnWindows(label) {
		host = append([]byte{'_'}, host...)
	}
	if len(host) > maxHostLength {
		host = host[:maxHostLength]
	}
	sum := sha256.Sum256([]byte(norm))
	return string(host) + "-" + hex.EncodeToString(sum[:])[:hashDigits], nil
}

// reservedOnWindows reports whether a label is a device name that Windows
// reserves also when an extension follows it.
func reservedOnWindows(label string) bool {
	switch label {
	case "con", "prn", "aux", "nul":
		return true
	}
	if len(label) == 4 && (strings.HasPrefix(label, "com") || strings.HasPrefix(label, "lpt")) {
		return label[3] >= '0' && label[3] <= '9'
	}
	return false
}

// IsKeptName reports whether name has the form of the name of a kept
// profile.
func IsKeptName(name string) bool {
	return keptPattern.MatchString(name)
}
