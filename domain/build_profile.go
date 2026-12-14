package domain

import (
	"regexp"
	"strings"
)

// releaseLine reads the release line (26.11) off a release such as 26.11.2-01 or 1.0.0-261118.
var releaseLine = regexp.MustCompile(`^(\d+\.\d+)(\.\d+)?(-\d+)?$`)

// ProfileFromVersion is the CapabilityProfile of a build of one track, from what its /api/version answers. track is
// "primary" or "stable" ("stable-release" is the same track as "stable"). The capability table (capability_table_gen.go) is
// keyed by the track and, for the stable track, the release line, never by the exact build. It fails open: an unknown
// track, an unchecked release line or a release that does not parse gives a profile with no features, so every request is
// tried.
func ProfileFromVersion(track string, version APIVersion) CapabilityProfile {
	track = strings.TrimSpace(track)
	if track == "stable-release" {
		track = "stable"
	}
	profile := CapabilityProfile{Track: track, Build: version.Build, Release: version.Release}
	match := releaseLine.FindStringSubmatch(version.Release)
	if match == nil {
		return profile
	}
	key := track
	if track == "stable" {
		key = track + " " + match[1]
	}
	if features, ok := capabilityTable[key]; ok {
		profile.Features = make(map[Capability]CapabilitySupport, len(features))
		for capability, support := range features {
			profile.Features[capability] = support
		}
	}
	return profile
}
