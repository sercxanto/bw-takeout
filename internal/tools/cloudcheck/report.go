package main

import (
	"strconv"
	"strings"
)

// RunReport holds the fields of the report of one backup run that the
// record may show. The parser keeps nothing else: no account address or ID,
// no path, no item ID and no text bw wrote (design: Reading the report).
type RunReport struct {
	Version         string
	BWVersion       string
	BWSHA256        string
	Server          string
	ProfileState    string
	Verdict         string
	Logout          string
	ProfileEnd      string
	Generation      string
	Planned         int
	DownloadsOK     int
	DownloadsFailed int
	Findings        int
	Warnings        int
	LoginAttempts   int
	// FindingKinds holds the severity and the reason code of each finding
	// and warning, without the IDs and values that follow them.
	FindingKinds  []string
	InterruptedIn string
	FailedPhase   string
}

// VerifyReport holds the fields of the output of `bw-takeout verify`.
type VerifyReport struct {
	Tool        string
	Verdict     string
	Items       int
	Attachments int
	Findings    int
	Warnings    int
	Intact      bool
}

// Labels of the report lines, padded as the report writer pads them.
const (
	lVersion     = "Version:     "
	lBWVersion   = "bw version:  "
	lServer      = "Server:      "
	lProfile     = "Profile:     "
	lAttachments = "Attachments: "
	lVerdict     = "Verdict:     "
	lFindings    = "Findings:    "
	lWarnings    = "Warnings:    "
	lLogin       = "Login:       "
	lGeneration  = "Generation:  "
	lFailed      = "Failed:      "
	lLogout      = "Logout:      "
	lInterrupted = "Interrupted during "
	lTool        = "Tool:        "
	lItems       = "Items:       "
	lArchive     = "Archive:     "
)

func lines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.Split(text, "\n")
}

// atoiPrefix reads the leading number of s, or 0.
func atoiPrefix(s string) int {
	f := strings.Fields(s)
	if len(f) == 0 {
		return 0
	}
	n, err := strconv.Atoi(f[0])
	if err != nil {
		return 0
	}
	return n
}

func parseRun(text string) RunReport {
	var r RunReport
	block := ""
	for _, line := range lines(text) {
		if strings.HasPrefix(line, "  ") {
			rest := strings.TrimSpace(line)
			switch block {
			case "attachments":
				// "<n>/<m> ok" or "<n>/<m> failed (...)": the second word.
				if f := strings.Fields(rest); len(f) >= 2 {
					switch f[1] {
					case "ok":
						r.DownloadsOK++
					case "failed":
						r.DownloadsFailed++
					}
				}
			case "findings":
				if f := strings.Fields(rest); len(f) >= 2 {
					r.FindingKinds = append(r.FindingKinds, f[0]+" "+f[1])
				}
			}
			continue
		}
		block = ""
		switch {
		case strings.HasPrefix(line, lVersion):
			r.Version = strings.TrimPrefix(line, lVersion)
		case strings.HasPrefix(line, lBWVersion):
			rest := strings.TrimPrefix(line, lBWVersion)
			version, hash, found := strings.Cut(rest, ", sha256 ")
			r.BWVersion = version
			if found {
				r.BWSHA256 = hash
			}
		case strings.HasPrefix(line, lServer):
			r.Server = strings.TrimPrefix(line, lServer)
		case strings.HasPrefix(line, lProfile):
			rest := strings.TrimPrefix(line, lProfile)
			if i := strings.LastIndex(rest, " ("); i >= 0 && strings.HasSuffix(rest, ")") {
				r.ProfileState = strings.TrimSuffix(rest[i+2:], ")")
			} else {
				r.ProfileEnd = rest
			}
		case strings.HasPrefix(line, lAttachments):
			r.Planned = atoiPrefix(strings.TrimPrefix(line, lAttachments))
			block = "attachments"
		case strings.HasPrefix(line, lVerdict):
			r.Verdict = strings.TrimPrefix(line, lVerdict)
		case strings.HasPrefix(line, lFindings):
			r.Findings = atoiPrefix(strings.TrimPrefix(line, lFindings))
			block = "findings"
		case strings.HasPrefix(line, lWarnings):
			r.Warnings = atoiPrefix(strings.TrimPrefix(line, lWarnings))
			block = "findings"
		case strings.HasPrefix(line, lLogin):
			r.LoginAttempts = atoiPrefix(strings.TrimPrefix(line, lLogin))
		case strings.HasPrefix(line, lGeneration):
			r.Generation = strings.TrimPrefix(line, lGeneration)
		case strings.HasPrefix(line, lFailed):
			phase, _, _ := strings.Cut(strings.TrimPrefix(line, lFailed), ":")
			r.FailedPhase = phase
		case strings.HasPrefix(line, lLogout):
			r.Logout = strings.TrimPrefix(line, lLogout)
		case strings.HasPrefix(line, lInterrupted):
			r.InterruptedIn = strings.TrimSuffix(strings.TrimPrefix(line, lInterrupted), ".")
		}
	}
	return r
}

func parseVerify(text string) VerifyReport {
	var v VerifyReport
	for _, line := range lines(text) {
		switch {
		case strings.HasPrefix(line, lTool):
			v.Tool = strings.TrimPrefix(line, lTool)
		case strings.HasPrefix(line, lItems):
			v.Items = atoiPrefix(strings.TrimPrefix(line, lItems))
		case strings.HasPrefix(line, lAttachments):
			v.Attachments = atoiPrefix(strings.TrimPrefix(line, lAttachments))
		case strings.HasPrefix(line, lArchive):
			v.Intact = strings.HasPrefix(strings.TrimPrefix(line, lArchive), "intact")
		case strings.HasPrefix(line, lVerdict):
			v.Verdict = strings.TrimPrefix(line, lVerdict)
		case strings.HasPrefix(line, lFindings):
			v.Findings = atoiPrefix(strings.TrimPrefix(line, lFindings))
		case strings.HasPrefix(line, lWarnings):
			v.Warnings = atoiPrefix(strings.TrimPrefix(line, lWarnings))
		}
	}
	return v
}
