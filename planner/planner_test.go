// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package planner

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/semverx"
	"github.com/ohartwig/pinup/versioning"
)

// testScheme is a small semver on top of the L0 parser. The planner is L2
// and may not import the L3 schemes, which is the right constraint: what is
// under test here is the selection policy, not any scheme's parsing.
type testScheme struct {
	// family, when true, makes the scheme behave like docker's compatibility
	// rule: a candidate must share the current value's suffix and precision.
	family bool
	// partial, when true, reads a bare major ("1") as the range every 1.x.y
	// satisfies - the rolling-pin shape semver-partial gives the estate.
	partial bool
}

func (testScheme) Name() string { return "test" }

func split(s string) (semverx.Version, string, bool) {
	body, suffix, _ := strings.Cut(s, "-")
	parts := strings.Split(body, ".")
	for len(parts) < 3 {
		parts = append(parts, "0")
	}
	v, ok := semverx.Parse(strings.Join(parts, "."))
	return v, suffix, ok
}

func (t testScheme) IsValid(s string) bool {
	_, _, ok := split(strings.TrimPrefix(s, "^"))
	return ok
}
func (t testScheme) IsVersion(s string) bool {
	return !strings.HasPrefix(s, "^") && t.IsValid(s) && !(t.partial && !strings.Contains(s, "."))
}
func (t testScheme) IsStable(s string) bool {
	_, suffix, ok := split(s)
	if t.family {
		return ok
	}
	return ok && suffix == ""
}
func (t testScheme) Major(s string) (int, bool) { v, _, ok := split(s); return v.Major, ok }
func (t testScheme) Minor(s string) (int, bool) { v, _, ok := split(s); return v.Minor, ok }
func (t testScheme) Patch(s string) (int, bool) { v, _, ok := split(s); return v.Patch, ok }
func (t testScheme) Compare(a, b string) int {
	va, sa, _ := split(a)
	vb, sb, _ := split(b)
	if c := semverx.CompareVersions(va, vb); c != 0 || t.family {
		return c
	}
	// A plain release beats its prereleases.
	switch {
	case sa == sb:
		return 0
	case sa == "":
		return 1
	case sb == "":
		return -1
	}
	return strings.Compare(sa, sb)
}
func (t testScheme) Equal(a, b string) bool { return t.Compare(a, b) == 0 }
func (t testScheme) Satisfies(v, rng string) bool {
	// A caret range, enough for the strategy tests: same major, at or
	// above the floor.
	if strings.HasPrefix(rng, "^") {
		floor := strings.TrimPrefix(rng, "^")
		fm, _ := t.Major(floor)
		vm, _ := t.Major(v)
		return fm == vm && t.Compare(v, floor) >= 0
	}
	if t.partial && !strings.Contains(rng, ".") {
		maj, _ := t.Major(v)
		want, _ := t.Major(rng)
		return maj == want
	}
	return t.Equal(v, rng)
}
func (t testScheme) NewValue(current, target string, strategy versioning.RangeStrategy) (string, error) {
	if strings.HasPrefix(current, "^") {
		switch strategy {
		case versioning.StrategyPin:
			return target, nil
		case versioning.StrategyBump:
			return "^" + target, nil
		default:
			// replace keeps the shape: ^major.minor of the target.
			maj, _ := t.Major(target)
			min, _ := t.Minor(target)
			return fmt.Sprintf("^%d.%d", maj, min), nil
		}
	}
	if t.partial && !strings.Contains(current, ".") {
		maj, _ := t.Major(target)
		return fmt.Sprint(maj), nil
	}
	return target, nil
}
func (t testScheme) IsCompatible(candidate, current string) bool {
	_, sc, ok := split(candidate)
	_, sr, ok2 := split(current)
	if !ok || !ok2 {
		return false
	}
	if !t.family {
		return true
	}
	return sc == sr && strings.Count(candidate, ".") == strings.Count(current, ".")
}

var now = time.Date(2026, 9, 11, 12, 0, 0, 0, time.UTC)

func registry() versioning.Registry {
	return versioning.Registry{
		"semver": testScheme{}, "docker": testScheme{family: true}, "semver-partial": testScheme{partial: true},
	}
}

func dep(name, current, scheme string) model.Dependency {
	return model.Dependency{
		Manager: "gitlabci", File: ".gitlab-ci.yml", DepName: name,
		CurrentValue: current, Datasource: "gitlab-tags", Versioning: scheme,
		CustomManager: model.NoCustomManager,
	}
}

func releases(vs ...string) *model.ReleaseSet {
	rs := &model.ReleaseSet{PackageName: "p", Datasource: "gitlab-tags"}
	for _, v := range vs {
		rs.Releases = append(rs.Releases, model.Release{Version: v})
	}
	return rs
}

func plan(t *testing.T, d model.Dependency, rs *model.ReleaseSet) Result {
	t.Helper()
	res := Plan(Request{
		Deps:        []model.Dependency{d},
		Releases:    func(model.Dependency) *model.ReleaseSet { return rs },
		Versionings: registry(),
		Now:         now,
	})
	// The invariant this package exists to uphold, checked on every case.
	p := &model.Plan{SchemaVersion: model.SchemaVersion, Deps: res.Deps, Updates: res.Updates}
	if err := p.Validate(); err != nil {
		t.Fatalf("planner produced an invalid plan: %v", err)
	}
	return res
}

func TestSeparatesMajorFromMinorAndOffersOnlyTheHighestMajor(t *testing.T) {
	res := plan(t, dep("lint", "1.33.59", "semver"),
		releases("1.33.58", "1.33.60", "1.34.0", "2.0.0", "2.1.0", "3.0.0"))
	if len(res.Updates) != 2 {
		t.Fatalf("want a minor and a major update, got %d: %+v", len(res.Updates), res.Updates)
	}
	minor, major := res.Updates[0], res.Updates[1]
	if minor.Type != model.UpdateMinor || minor.NewValue != "1.34.0" {
		t.Errorf("minor bucket: got %s to %s, want minor to 1.34.0", minor.Type, minor.NewValue)
	}
	if major.Type != model.UpdateMajor || major.NewValue != "3.0.0" {
		t.Errorf("major bucket: got %s to %s, want major to 3.0.0 (only the highest major)", major.Type, major.NewValue)
	}
	if minor.Declared != model.RiskMinor || major.Declared != model.RiskMajor {
		t.Errorf("declared risk: minor=%s major=%s", minor.Declared, major.Declared)
	}
	if res.Deps[0].SkipReason != "" {
		t.Errorf("a dependency with updates must carry no skip reason, got %q", res.Deps[0].SkipReason)
	}
}

func TestPatchFoldsIntoMinorBucket(t *testing.T) {
	res := plan(t, dep("lint", "1.33.59", "semver"), releases("1.33.60", "1.33.64"))
	if len(res.Updates) != 1 || res.Updates[0].Type != model.UpdatePatch || res.Updates[0].NewValue != "1.33.64" {
		t.Fatalf("want one patch update to 1.33.64, got %+v", res.Updates)
	}
}

func TestUpToDateIsASkipReasonNotSilence(t *testing.T) {
	res := plan(t, dep("lint", "1.33.64", "semver"), releases("1.33.59", "1.33.64"))
	if len(res.Updates) != 0 {
		t.Fatalf("no update expected, got %+v", res.Updates)
	}
	if !strings.HasPrefix(res.Deps[0].SkipReason, "up to date") {
		t.Errorf("skip reason %q should say up to date", res.Deps[0].SkipReason)
	}
}

func TestUnstableCandidatesAreSkippedForAStableCurrent(t *testing.T) {
	res := plan(t, dep("lint", "1.0.0", "semver"), releases("1.1.0-rc.1", "2.0.0-beta"))
	if len(res.Updates) != 0 {
		t.Fatalf("prereleases must not be offered to a stable pin, got %+v", res.Updates)
	}
	res = plan(t, dep("lint", "1.1.0-rc.1", "semver"), releases("1.1.0-rc.2", "1.1.0"))
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "1.1.0" {
		t.Fatalf("an unstable current may move to the latest, got %+v", res.Updates)
	}

	// ignoreUnstable: false on a rule lets them in for a stable pin too.
	open := dep("lint", "1.0.0", "semver")
	open.AllowUnstable = true
	res = plan(t, open, releases("1.1.0-rc.1"))
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "1.1.0-rc.1" {
		t.Fatalf("a rule that allows prereleases must get one, got %+v", res.Updates)
	}
}

// A security bound that is itself a prerelease - a withdrawn version whose
// repository names an _rc build as the replacement - is reached from a
// stable pin. Before, the fast path held the pin to stable releases and
// reported no fix, so the dependency stayed on the withdrawn version until
// the build broke (koh crowdsec-firewall-bouncer, 2026-10-11). A stable
// bound still passes prereleases over.
func TestAPrereleaseBoundIsReachedFromAStablePin(t *testing.T) {
	d := dep("bouncer", "0.0.37", "semver")
	d.VulnerabilityBound = "0.0.38-rc.1"
	d.Advisories = []model.Advisory{{ID: "withdrawn", Fixed: "0.0.38-rc.1", Withdrawn: true}}
	res := plan(t, d, releases("0.0.38-rc.1", "0.0.38-rc.2"))
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "0.0.38-rc.1" || !res.Updates[0].SecurityFix {
		t.Fatalf("want a security fix to 0.0.38-rc.1, got %+v %q", res.Updates, res.Deps[0].SkipReason)
	}

	stable := dep("bouncer", "0.0.37", "semver")
	stable.VulnerabilityBound = "0.0.38"
	stable.Advisories = []model.Advisory{{ID: "GHSA-x", Fixed: "0.0.38"}}
	res = plan(t, stable, releases("0.0.39-rc.1", "0.0.39"))
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "0.0.39" {
		t.Fatalf("a stable bound must still skip prereleases, got %+v", res.Updates)
	}
}

func TestDockerKeepsFamilyAndPrecision(t *testing.T) {
	d := dep("node", "22-alpine3.20", "docker")
	res := plan(t, d, releases("22-alpine3.21", "22-bookworm", "23-alpine3.20", "23.1-alpine3.20", "24-alpine3.20"))
	if len(res.Updates) != 1 {
		t.Fatalf("want exactly one update (the major within the family), got %+v", res.Updates)
	}
	u := res.Updates[0]
	if u.NewValue != "24-alpine3.20" || u.Type != model.UpdateMajor {
		t.Errorf("got %s to %q, want major to 24-alpine3.20", u.Type, u.NewValue)
	}
}

func TestLookupFailureAndMissingLookupAreDistinctSkips(t *testing.T) {
	res := plan(t, dep("x", "1.0.0", "semver"), &model.ReleaseSet{Err: "connection refused"})
	if got := res.Deps[0].SkipReason; !strings.Contains(got, "lookup failed") || !strings.Contains(got, "connection refused") {
		t.Errorf("failed lookup skip reason: %q", got)
	}
	res = plan(t, dep("x", "1.0.0", "semver"), nil)
	if got := res.Deps[0].SkipReason; !strings.Contains(got, "no lookup") {
		t.Errorf("missing lookup skip reason: %q", got)
	}
}

func TestInvalidCurrentAndUnknownSchemeAreExplained(t *testing.T) {
	res := plan(t, dep("x", "latest", "semver"), releases("1.0.0"))
	if got := res.Deps[0].SkipReason; !strings.Contains(got, `"latest" is not a valid semver`) {
		t.Errorf("invalid current: %q", got)
	}
	res = plan(t, dep("x", "1.0.0", "no-such-scheme"), releases("1.0.0"))
	if got := res.Deps[0].SkipReason; !strings.Contains(got, "no-such-scheme") {
		t.Errorf("unknown scheme: %q", got)
	}
	if len(res.Warnings) != 1 {
		t.Errorf("an unknown scheme is a config problem and must warn, got %d warnings", len(res.Warnings))
	}
}

func TestDefaultVersioningComesFromTheDatasource(t *testing.T) {
	d := dep("x", "1.0.0", "")
	res := Plan(Request{
		Deps:              []model.Dependency{d},
		Releases:          func(model.Dependency) *model.ReleaseSet { return releases("1.1.0") },
		Versionings:       registry(),
		DefaultVersioning: func(ds string) string { return "semver" },
		Now:               now,
	})
	if len(res.Updates) != 1 {
		t.Fatalf("want one update via the datasource default scheme, got %+v", res.Updates)
	}
}

func TestReleaseTimeIsRecordedWithItsSource(t *testing.T) {
	rs := releases("1.1.0")
	rs.Releases[0].Timestamp = now.Add(-48 * time.Hour)
	res := plan(t, dep("x", "1.0.0", "semver"), rs)
	if u := res.Updates[0]; u.TimeSource != model.TimeFromDatasource || u.ReleaseTime.IsZero() {
		t.Errorf("timestamped release: source=%s time=%v", u.TimeSource, u.ReleaseTime)
	}
	res = plan(t, dep("x", "1.0.0", "semver"), releases("1.1.0"))
	if u := res.Updates[0]; u.TimeSource != model.TimeUnknown {
		t.Errorf("untimestamped release must say unknown, got %s", u.TimeSource)
	}
}

// A rolling major pin "1" is a range: releases it admits are not updates,
// and a release beyond it is a major written in the pin's own precision.
func TestRollingMajorPinIsResolvedAsARange(t *testing.T) {
	res := plan(t, dep("lint", "1", "semver-partial"), releases("1.33.59", "1.33.64"))
	if len(res.Updates) != 0 {
		t.Fatalf("1.33.64 is admitted by \"1\"; no update expected, got %+v", res.Updates)
	}
	if got := res.Deps[0].SkipReason; !strings.Contains(got, "admits 1.33.64") {
		t.Errorf("skip reason should name the release the pin resolves to: %q", got)
	}

	res = plan(t, dep("lint", "1", "semver-partial"), releases("1.33.59", "1.33.64", "2.0.0", "2.3.0"))
	if len(res.Updates) != 1 {
		t.Fatalf("want exactly one major update, got %+v", res.Updates)
	}
	u := res.Updates[0]
	if u.Type != model.UpdateMajorAvailable || u.NewValue != "2" || u.NewVersion != "2.3.0" {
		t.Errorf("got %s to value %q version %q; want majorAvailable to \"2\" (2.3.0)", u.Type, u.NewValue, u.NewVersion)
	}

	res = plan(t, dep("lint", "9", "semver-partial"), releases("1.0.0"))
	if got := res.Deps[0].SkipReason; !strings.Contains(got, `no release satisfies "9"`) {
		t.Errorf("a range nothing satisfies must say so: %q", got)
	}
}

// extractVersion rewrites release versions before comparison and drops
// releases it does not match; the plan records the scheme that was used.
func TestExtractVersionAndRecordedScheme(t *testing.T) {
	d := dep("editorconfig-checker/editorconfig-checker", "3.11.1", "")
	d.ExtractVersion = `^v?(?<version>.+)$`
	res := Plan(Request{
		Deps:              []model.Dependency{d},
		Releases:          func(model.Dependency) *model.ReleaseSet { return releases("v3.11.2", "v3.11.3", "nightly-2026") },
		Versionings:       registry(),
		DefaultVersioning: func(string) string { return "semver" },
		Now:               now,
	})
	if len(res.Updates) != 1 || res.Updates[0].NewVersion != "3.11.3" || res.Updates[0].NewValue != "3.11.3" {
		t.Fatalf("want one update to 3.11.3 with the v stripped, got %+v", res.Updates)
	}
	if res.Deps[0].Versioning != "semver" || res.Updates[0].Dep.Versioning != "semver" {
		t.Errorf("the resolved scheme must be written back: dep=%q update=%q", res.Deps[0].Versioning, res.Updates[0].Dep.Versioning)
	}
	d.ExtractVersion = `^v(.+)$` // no named group
	res = Plan(Request{Deps: []model.Dependency{d}, Releases: func(model.Dependency) *model.ReleaseSet { return releases("v1.0.0") }, Versionings: registry(), Now: now})
	if !strings.Contains(res.Deps[0].SkipReason, "version") || len(res.Warnings) != 1 {
		t.Errorf("a pattern without a version group must be refused: skip=%q warnings=%v", res.Deps[0].SkipReason, res.Warnings)
	}
}

// extractVersion without a version group reads major, minor and patch
// groups joined with dots, for tags like VER-2-15-0.
func TestVersionExtractorSemverGroups(t *testing.T) {
	cases := []struct {
		name, pattern, tag, want string
		ok                       bool
	}{
		{"version group unchanged", `^v?(?<version>.+)$`, "v3.11.3", "3.11.3", true},
		{"major minor patch", `^VER-(?<major>\d+)-(?<minor>\d+)-(?<patch>\d+)$`, "VER-2-15-0", "2.15.0", true},
		{"major only", `^R(?<major>\d+)$`, "R2", "2", true},
		{"major and minor", `^v(?<major>\d+)_(?<minor>\d+)$`, "v2_15", "2.15", true},
		{"optional patch absent", `^VER-(?<major>\d+)-(?<minor>\d+)(?:-(?<patch>\d+))?$`, "VER-2-15", "2.15", true},
		{"version wins over major", `^(?<major>\d+)-(?<version>[\d.]+)$`, "9-2.15.0", "2.15.0", true},
		{"no match", `^VER-(?<major>\d+)-(?<minor>\d+)-(?<patch>\d+)$`, "v2.15.0", "", false},
	}
	for _, c := range cases {
		extract, err := VersionExtractor(c.pattern)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		got, ok := extract(c.tag)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: %q → (%q, %v), want (%q, %v)", c.name, c.tag, got, ok, c.want, c.ok)
		}
	}
	for _, p := range []string{`^v(.+)$`, `^v(?<minor>\d+)$`} {
		if _, err := VersionExtractor(p); err == nil || !strings.Contains(err.Error(), "(?<version>...) group") {
			t.Errorf("%q has neither a version nor a major group and must be refused the same way as before: %v", p, err)
		}
	}
}

// allowedVersions narrows the candidates: a range, a regex, a negated regex.
func TestAllowedVersionsNarrowsCandidates(t *testing.T) {
	d := dep("x", "1.0.0", "semver")
	d.AllowedVersions = "!/^2\\./"
	res := plan(t, d, releases("1.1.0", "2.0.0", "2.1.0"))
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "1.1.0" {
		t.Errorf("negated regex: %+v", res.Updates)
	}
	d.AllowedVersions = "/^2\\.1/"
	res = plan(t, d, releases("1.1.0", "2.0.0", "2.1.0"))
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "2.1.0" {
		t.Errorf("regex: %+v", res.Updates)
	}
	d.AllowedVersions = "1.1.0" // the test scheme's Satisfies is equality
	res = plan(t, d, releases("1.1.0", "2.0.0"))
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "1.1.0" {
		t.Errorf("range: %+v", res.Updates)
	}
	d.AllowedVersions = "!1.1.0"
	res = plan(t, d, releases("1.1.0"))
	if !strings.Contains(res.Deps[0].SkipReason, "allowedVersions") || len(res.Warnings) != 1 {
		t.Errorf("a negated range is refused: %q %v", res.Deps[0].SkipReason, res.Warnings)
	}
}

// The source URL is a lookup result, and the rules that key on it
// (matchSourceUrls, 445 resolved rules) run per update, after lookup. The
// planner writes it back to the dependency so the update carries it; a
// dependency whose manager already knew it keeps its own.
func TestLookupSourceURLReachesTheUpdate(t *testing.T) {
	rs := releases("1.33.60")
	rs.SourceURL = "https://github.com/foo/bar"
	res := plan(t, dep("lint", "1.33.59", "semver"), rs)
	if len(res.Updates) != 1 || res.Updates[0].Dep.SourceURL != rs.SourceURL {
		t.Fatalf("update does not carry the looked-up source URL: %+v", res.Updates)
	}
	if res.Deps[0].SourceURL != rs.SourceURL {
		t.Errorf("dependency in the plan lacks the source URL: %+v", res.Deps[0])
	}

	own := dep("lint", "1.33.59", "semver")
	own.SourceURL = "https://gitlab.example/foo/bar"
	res = plan(t, own, rs)
	if res.Updates[0].Dep.SourceURL != own.SourceURL {
		t.Errorf("the manager's own source URL was overwritten: %q", res.Updates[0].Dep.SourceURL)
	}
}

// A bare-major pin (`@1`) floats within its major by design; a newer major
// is planned as majorAvailable and held as a rolling major - reported,
// never written. A full version with the same releases is an ordinary
// major. Rules and templates see majorAvailable as "major".
func TestBareMajorPinPlansANotificationNotAnEdit(t *testing.T) {
	rs := releases("1.33.83", "2.0.0")
	res := plan(t, dep("lint", "1", "semver-partial"), rs)
	var got *model.Update
	for i := range res.Updates {
		if res.Updates[i].NewVersion == "2.0.0" {
			got = &res.Updates[i]
		}
	}
	if got == nil {
		t.Fatalf("no update to 2.0.0 planned: %+v", res.Updates)
	}
	if got.Type != model.UpdateMajorAvailable {
		t.Errorf("type = %s, want majorAvailable", got.Type)
	}
	if got.Type.Renovate() != model.UpdateMajor {
		t.Errorf("Renovate() = %s, want major", got.Type.Renovate())
	}
	decided, err := Decide(*got, Policy{Enabled: true}, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(decided.Blocks) != 1 || decided.Blocks[0].Reason != model.BlockRollingMajor {
		t.Errorf("blocks = %+v, want exactly the rolling-major hold", decided.Blocks)
	}

	full := plan(t, dep("lint", "1.33.83", "semver"), rs)
	if len(full.Updates) != 1 || full.Updates[0].Type != model.UpdateMajor {
		t.Errorf("a full version pin must plan an ordinary major: %+v", full.Updates)
	}
	for _, tc := range []struct {
		cur  string
		want bool
	}{{"1", true}, {"12", true}, {"1.0", false}, {"v1", false}, {"^1", false}, {"", false}} {
		if isRollingMajor(tc.cur) != tc.want {
			t.Errorf("isRollingMajor(%q) = %v", tc.cur, !tc.want)
		}
	}
}

// A reference pinned by digest moves value and digest together or not at
// all. The planner asks for the digest of every value it would write, drops
// the update - with a warning - when it cannot learn it, refreshes the
// digest when the tag is current, and reads a bare digest as latest.
func TestDigestPinnedReferencesMoveWholeOrNotAtAll(t *testing.T) {
	digests := map[string]string{"3.22": "sha256:new22", "3.23": "sha256:new23", "latest": "sha256:latest"}
	req := func(d model.Dependency, rs *model.ReleaseSet) Request {
		return Request{
			Deps:        []model.Dependency{d},
			Releases:    func(model.Dependency) *model.ReleaseSet { return rs },
			Versionings: registry(),
			Digest: func(_ model.Dependency, version string) (string, error) {
				if v, ok := digests[version]; ok {
					return v, nil
				}
				return "", fmt.Errorf("manifest for %s: 404", version)
			},
			Now: now,
		}
	}
	pinned := dep("alpine", "3.22", "semver")
	pinned.CurrentDigest = "sha256:old22"

	// A newer tag carries its own digest.
	res := Plan(req(pinned, releases("3.22", "3.23")))
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "3.23" || res.Updates[0].NewDigest != "sha256:new23" {
		t.Fatalf("want 3.23@sha256:new23, got %+v", res.Updates)
	}
	// A tag with a v the scheme drops is asked for as the file spells it.
	vpinned := dep("ntfy", "v2.27.0", "semver")
	vpinned.CurrentDigest = "sha256:old27"
	digests["v2.28.0"] = "sha256:new28"
	res = Plan(req(vpinned, releases("v2.27.0", "v2.28.0")))
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "v2.28.0" || res.Updates[0].NewDigest != "sha256:new28" {
		t.Fatalf("want v2.28.0@sha256:new28, got %+v warnings %v", res.Updates, res.Warnings)
	}
	// The tag is current but its digest moved: a digest update.
	res = Plan(req(pinned, releases("3.22")))
	if len(res.Updates) != 1 || res.Updates[0].Type != model.UpdateDigest || res.Updates[0].NewValue != "3.22" || res.Updates[0].NewDigest != "sha256:new22" {
		t.Fatalf("want a digest update to sha256:new22, got %+v", res.Updates)
	}
	// Nothing moved.
	same := pinned
	same.CurrentDigest = "sha256:new22"
	res = Plan(req(same, releases("3.22")))
	if len(res.Updates) != 0 || !strings.Contains(res.Deps[0].SkipReason, "still resolves") {
		t.Errorf("unchanged digest: %+v %q", res.Updates, res.Deps[0].SkipReason)
	}
	// The new tag's digest cannot be learned: that update is dropped with
	// a warning; the current tag's moved digest is still refreshed.
	res = Plan(req(pinned, releases("3.22", "3.24")))
	if len(res.Updates) != 1 || res.Updates[0].Type != model.UpdateDigest || len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0].Msg, "3.24") {
		t.Errorf("unknown digest: updates %+v, warnings %+v", res.Updates, res.Warnings)
	}
	// ... and with nothing to refresh either, the dependency says which
	// update it dropped rather than "up to date".
	res = Plan(req(same, releases("3.22", "3.24")))
	if len(res.Updates) != 0 || !strings.Contains(res.Deps[0].SkipReason, "3.24") {
		t.Errorf("unknown digest, nothing to refresh: %+v %q", res.Updates, res.Deps[0].SkipReason)
	}
	// No digest source at all: nothing is written half-way.
	noSource := req(pinned, releases("3.22", "3.23"))
	noSource.Digest = nil
	res = Plan(noSource)
	if len(res.Updates) != 0 || !strings.Contains(res.Deps[0].SkipReason, "no digest source") {
		t.Errorf("no digest source: %+v %q", res.Updates, res.Deps[0].SkipReason)
	}
	// A bare digest is the digest of latest.
	bare := dep("alpine", "", "semver")
	bare.CurrentDigest = "sha256:old"
	res = Plan(req(bare, releases("3.22")))
	if len(res.Updates) != 1 || res.Updates[0].Type != model.UpdateDigest || res.Updates[0].NewDigest != "sha256:latest" || res.Updates[0].NewValue != "" {
		t.Errorf("bare digest: %+v", res.Updates)
	}
	// An unpinned reference is never asked for a digest.
	asked := false
	plain := req(dep("alpine", "3.22", "semver"), releases("3.22", "3.23"))
	plain.Digest = func(model.Dependency, string) (string, error) { asked = true; return "", nil }
	res = Plan(plain)
	if asked || len(res.Updates) != 1 || res.Updates[0].NewDigest != "" {
		t.Errorf("unpinned: asked=%v %+v", asked, res.Updates)
	}
}

// ignoreDeprecated defaults to true: a deprecated release is never offered.
// Measured on lodash 4.17.20, where the deprecated 4.18.0 is passed over
// for 4.18.1.
func TestDeprecatedReleasesAreNotCandidates(t *testing.T) {
	rs := releases("4.17.21", "4.18.0", "4.18.1")
	rs.Releases[1].Deprecated = true
	res := plan(t, dep("lodash", "4.17.20", "semver"), rs)
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "4.18.1" {
		t.Fatalf("want 4.18.1, got %+v", res.Updates)
	}
	only := releases("4.18.0")
	only.Releases[0].Deprecated = true
	res = plan(t, dep("lodash", "4.17.20", "semver"), only)
	if len(res.Updates) != 0 {
		t.Errorf("a deprecated release was offered: %+v", res.Updates)
	}
}

// The vulnerability fast path, measured on lodash 4.17.20: with a bound of
// 4.18.0 the one update is the lowest released, non-deprecated version at
// or above it - 4.18.1 - whatever the buckets would have offered, and it is
// marked as a security fix. No release at or above the bound is a warning
// and a skip that names the advisories, never a silent nothing.
func TestVulnerabilityBoundPlansTheLowestFixOnly(t *testing.T) {
	d := dep("lodash", "4.17.20", "semver")
	d.VulnerabilityBound = "4.18.0"
	d.Advisories = []model.Advisory{{ID: "GHSA-r5fr-rjxr-66jc", Fixed: "4.18.0"}, {ID: "GHSA-29mw-wpgm-hmr9", Fixed: "4.17.21"}}
	rs := releases("4.17.21", "4.17.23", "4.18.0", "4.18.1", "4.19.0", "5.0.0")
	rs.Releases[2].Deprecated = true
	res := plan(t, d, rs)
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "4.18.1" || !res.Updates[0].SecurityFix || res.Updates[0].Type != model.UpdateMinor {
		t.Fatalf("want one security fix to 4.18.1, got %+v", res.Updates)
	}

	none := plan(t, d, releases("4.17.21", "4.17.23"))
	if len(none.Updates) != 0 || !strings.Contains(none.Deps[0].SkipReason, "GHSA-r5fr-rjxr-66jc") || len(none.Warnings) != 1 {
		t.Errorf("no fix available: %+v %q %+v", none.Updates, none.Deps[0].SkipReason, none.Warnings)
	}

	// Without a bound the same releases plan the usual buckets.
	plain := plan(t, dep("lodash", "4.17.20", "semver"), rs)
	if len(plain.Updates) != 2 {
		t.Errorf("without a bound: %+v", plain.Updates)
	}
}

// A security fix of a reference pinned by digest carries the fix's digest,
// as an ordinary update does: apply refuses a tag without one. Measured on
// gitops-repo, 2026-11-13: crowdsec 2.9.102@sha256 withdrawn for 2.9.117,
// the branch planned and then refused (editRefused). A digest that cannot be
// learned plans nothing and says so - never the current tag's refresh,
// since the current version is the one being moved off.
func TestSecurityFixOfADigestPinnedReferenceCarriesTheDigest(t *testing.T) {
	digests := map[string]string{"2.9.117": "sha256:fix117", "2.9.120": "sha256:new120", "2.9.102": "sha256:moved102"}
	req := func(d model.Dependency, rs *model.ReleaseSet) Request {
		return Request{
			Deps:        []model.Dependency{d},
			Releases:    func(model.Dependency) *model.ReleaseSet { return rs },
			Versionings: registry(),
			Digest: func(_ model.Dependency, version string) (string, error) {
				if v, ok := digests[version]; ok {
					return v, nil
				}
				return "", fmt.Errorf("manifest for %s: 404", version)
			},
			Now: now,
		}
	}
	d := dep("registry.example/images/crowdsec", "2.9.102", "semver")
	d.CurrentDigest = "sha256:old102"
	d.VulnerabilityBound = "2.9.117"
	d.Advisories = []model.Advisory{{ID: "CVE-2026-97054", Fixed: "2.9.117"}}
	res := Plan(req(d, releases("2.9.102", "2.9.117", "2.9.120")))
	if len(res.Updates) != 1 || !res.Updates[0].SecurityFix || res.Updates[0].NewValue != "2.9.117" || res.Updates[0].NewDigest != "sha256:fix117" {
		t.Fatalf("want one security fix to 2.9.117@sha256:fix117, got %+v warnings %+v", res.Updates, res.Warnings)
	}

	delete(digests, "2.9.117")
	res = Plan(req(d, releases("2.9.102", "2.9.117", "2.9.120")))
	if len(res.Updates) != 0 || len(res.Warnings) != 1 || !strings.Contains(res.Deps[0].SkipReason, "security fix to 2.9.117 not planned") {
		t.Errorf("unknown digest of the fix: updates %+v, warnings %+v, skip %q", res.Updates, res.Warnings, res.Deps[0].SkipReason)
	}
}

// Range strategies, measured against the estate's composer rules: bump
// raises the floor even for a version the range admits and compares
// against the lock; update-lockfile moves only the lock for an admitted
// version; pin writes the resolved version exactly; replace (the default)
// offers only what the range does not admit.
func TestRangeStrategiesDecideWhatMovesForARange(t *testing.T) {
	rs := releases("2.52.0", "2.52.5", "2.53.0", "3.0.0")
	base := dep("ergebnis/composer-normalize", "^2.52", "semver")
	base.LockedVersion = "2.52.5"

	replace := plan(t, base, rs)
	if len(replace.Updates) != 1 || replace.Updates[0].NewVersion != "3.0.0" {
		t.Errorf("replace: %+v", replace.Updates)
	}

	bump := base
	bump.RangeStrategy = "bump"
	res := plan(t, bump, rs)
	got := map[string]model.Update{}
	for _, u := range res.Updates {
		got[u.NewVersion] = u
	}
	if u, ok := got["2.53.0"]; !ok || u.NewValue != "^2.53.0" || u.Type != model.UpdateMinor || u.LockOnly {
		t.Errorf("bump in range: %+v", got)
	}
	if u, ok := got["3.0.0"]; !ok || u.NewValue != "^3.0.0" || u.Type != model.UpdateMajor {
		t.Errorf("bump major: %+v", got)
	}

	lock := base
	lock.RangeStrategy = "update-lockfile"
	res = plan(t, lock, rs)
	got = map[string]model.Update{}
	for _, u := range res.Updates {
		got[u.NewVersion] = u
	}
	if u, ok := got["2.53.0"]; !ok || !u.LockOnly || u.NewValue != "^2.52" {
		t.Errorf("update-lockfile in range: %+v", got)
	}
	if u, ok := got["3.0.0"]; !ok || u.LockOnly || u.NewValue != "^3.0" {
		t.Errorf("update-lockfile out of range: %+v", got)
	}

	pin := base
	pin.RangeStrategy = "pin"
	res = plan(t, pin, rs)
	if len(res.Updates) != 1 || res.Updates[0].Type != model.UpdatePin || res.Updates[0].NewValue != "2.52.5" {
		t.Errorf("pin: %+v", res.Updates)
	}
	// Without a lock the range resolves to the highest it admits.
	unlocked := pin
	unlocked.LockedVersion = ""
	res = plan(t, unlocked, rs)
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "2.53.0" {
		t.Errorf("pin without lock: %+v", res.Updates)
	}
	// An exact current value has nothing to bump; the strategies agree.
	exact := dep("x", "2.52.5", "semver")
	exact.RangeStrategy = "bump"
	res = plan(t, exact, rs)
	if len(res.Updates) != 2 || res.Updates[0].NewValue != "2.53.0" {
		t.Errorf("bump on a pin: %+v", res.Updates)
	}
}

// pinDigests (rule 760 of the estate: every docker dependency): a
// reference with a tag and no digest gets the digest pinned onto it as a
// pinDigest update, before any version moves; a reference that already
// carries a digest is unaffected.
func TestPinDigestsPinsAnUnpinnedTag(t *testing.T) {
	digests := map[string]string{"3.13": "sha256:c6ead21ffff", "3.14": "sha256:eeee"}
	req := func(d model.Dependency, rs *model.ReleaseSet) Request {
		return Request{
			Deps: []model.Dependency{d}, Releases: func(model.Dependency) *model.ReleaseSet { return rs }, Versionings: registry(), Now: now,
			Digest: func(_ model.Dependency, v string) (string, error) {
				if d, ok := digests[v]; ok {
					return d, nil
				}
				return "", fmt.Errorf("no manifest for %s", v)
			},
		}
	}
	d := dep("docker.io/library/python", "3.13", "semver")
	d.PinDigests = true
	res := Plan(req(d, releases("3.13", "3.14")))
	if len(res.Updates) != 1 || res.Updates[0].Type != model.UpdatePinDigest || res.Updates[0].NewValue != "3.13" || res.Updates[0].NewDigest != "sha256:c6ead21ffff" {
		t.Errorf("pinDigest: %+v", res.Updates)
	}
	pinned := d
	pinned.CurrentDigest = "sha256:c6ead21ffff"
	res = Plan(req(pinned, releases("3.13", "3.14")))
	if len(res.Updates) != 1 || res.Updates[0].Type == model.UpdatePinDigest {
		t.Errorf("already pinned: %+v", res.Updates)
	}
	d.PinDigests = false
	res = Plan(req(d, releases("3.13", "3.14")))
	if len(res.Updates) != 1 || res.Updates[0].Type != model.UpdateMinor {
		t.Errorf("without pinDigests: %+v", res.Updates)
	}
}

// A Go pseudo-version pins a commit inside the value. Commit to commit is
// a digest move carrying the new commit; commit to a tagged release is an
// ordinary version update that needs no digest lookup, and the pin's own
// commit is not what the digest source is asked about.
func TestGoPseudoVersionsMoveAsDigestsAndLeaveForTags(t *testing.T) {
	d := dep("golang.org/x/mobile", "v0.0.0-20260821190718-4776eadac327", "semver")
	d.Manager, d.Datasource = "gomod", "go"
	d.CurrentDigest = "4776eadac327"
	rs := &model.ReleaseSet{PackageName: "golang.org/x/mobile", Datasource: "go", Releases: []model.Release{
		{Version: "v0.0.0-20260908204917-8b95e45f8d3e", Digest: "8b95e45f8d3e"},
	}}
	res := Plan(Request{Deps: []model.Dependency{d}, Releases: func(model.Dependency) *model.ReleaseSet { return rs }, Versionings: registry(), Now: now})
	if len(res.Updates) != 1 {
		t.Fatalf("updates = %+v, want the one commit move", res.Updates)
	}
	u := res.Updates[0]
	if u.Type != model.UpdateDigest || u.NewValue != "v0.0.0-20260908204917-8b95e45f8d3e" || u.NewDigest != "8b95e45f8d3e" {
		t.Errorf("update = type %s value %s digest %s, want a digest move to the new pseudo-version", u.Type, u.NewValue, u.NewDigest)
	}

	rs.Releases = []model.Release{{Version: "v0.1.0"}}
	res = Plan(Request{Deps: []model.Dependency{d}, Releases: func(model.Dependency) *model.ReleaseSet { return rs }, Versionings: registry(),
		Digest: func(model.Dependency, string) (string, error) { return "", fmt.Errorf("go has no digest source") }, Now: now})
	if len(res.Updates) != 1 || res.Updates[0].Type == model.UpdateDigest || res.Updates[0].NewValue != "v0.1.0" || res.Updates[0].NewDigest != "" {
		t.Fatalf("updates = %+v, warnings %+v; want a plain version update to v0.1.0", res.Updates, res.Warnings)
	}
}

// pinDigests leaves a custom regex match alone: Renovate pins what the
// dockerfile and gitlabci managers read, never a regex-matched value.
func TestPinDigestsSkipsCustomRegexMatches(t *testing.T) {
	digest := func(model.Dependency, string) (string, error) { return "sha256:abc", nil }
	d := dep("registry.example/bash", "v5.3", "semver")
	d.Manager, d.Datasource, d.PinDigests = "custom.regex", "docker", true
	res := Plan(Request{Deps: []model.Dependency{d}, Releases: func(model.Dependency) *model.ReleaseSet { return releases("v5.3") }, Versionings: registry(), Digest: digest, Now: now})
	for _, u := range res.Updates {
		if u.Type == model.UpdatePinDigest {
			t.Fatalf("a regex match was pinned: %+v", u)
		}
	}
	d.Manager = "gitlabci"
	res = Plan(Request{Deps: []model.Dependency{d}, Releases: func(model.Dependency) *model.ReleaseSet { return releases("v5.3") }, Versionings: registry(), Digest: digest, Now: now})
	if len(res.Updates) != 1 || res.Updates[0].Type != model.UpdatePinDigest {
		t.Fatalf("the gitlabci reference was not pinned: %+v", res.Updates)
	}
}

// Under bump a range is raised to the highest release it admits even when
// nothing newer exists - "^8.5" becomes "^8.5.10" - typed from the range's
// floor; under replace the same range is up to date.
func TestBumpRaisesARangeToItsHighestAdmittedRelease(t *testing.T) {
	d := dep("php", "^8.5", "semver")
	d.RangeStrategy = "bump"
	rs := releases("8.5.0", "8.5.3", "8.5.10")
	res := plan(t, d, rs)
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "^8.5.10" || res.Updates[0].Type != model.UpdatePatch {
		t.Fatalf("updates = %+v, want one patch bump to ^8.5.10", res.Updates)
	}
	d.RangeStrategy = "replace"
	res = plan(t, d, rs)
	if len(res.Updates) != 0 || !strings.Contains(res.Deps[0].SkipReason, "up to date") {
		t.Fatalf("replace: updates %+v, skip %q", res.Updates, res.Deps[0].SkipReason)
	}
	// Already at the ceiling: nothing to bump.
	d.RangeStrategy, d.CurrentValue = "bump", "^8.5.10"
	res = plan(t, d, rs)
	if len(res.Updates) != 0 {
		t.Fatalf("a range at its ceiling was bumped: %+v", res.Updates)
	}
}

// allowedVersions bounds a range's bump as it bounds the candidates: the
// highest release the range admits is the highest the rule allows, not
// the highest the range would take. Measured 2026-10-15 in sylius-consent:
// doctrine/orm "^3.6.9" under allowedVersions "<3.7" was bumped to
// "^3.7.5", the version the rule exists to keep out, and composer could
// not resolve it against Sylius 2.3. The exclusion is counted once, by
// the candidate pass, and named on the dependency.
func TestAllowedVersionsBoundsTheRangeBump(t *testing.T) {
	d := dep("doctrine/orm", "^3.6.9", "semver")
	d.RangeStrategy = "bump"
	d.AllowedVersions = "!/^3\\.7/"
	d.AllowedVersionsBy = "packageRules[67]"
	res := plan(t, d, releases("3.6.9", "3.6.10", "3.7.5"))
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "^3.6.10" {
		t.Fatalf("updates = %+v, want one bump to ^3.6.10", res.Updates)
	}
	if !strings.Contains(res.Deps[0].HeldBack, "allowedVersions") || !strings.Contains(res.Deps[0].HeldBack, "1 newer release excluded") {
		t.Errorf("heldBack = %q", res.Deps[0].HeldBack)
	}
	// Nothing above the floor is allowed: no bump, and the reason is the
	// rule, not "up to date" and not "no release satisfies".
	res = plan(t, d, releases("3.6.9", "3.7.5"))
	if len(res.Updates) != 0 || !strings.Contains(res.Deps[0].SkipReason, "held by allowedVersions") {
		t.Fatalf("updates %+v, skip %q", res.Updates, res.Deps[0].SkipReason)
	}
	// Every admitted release kept out: the same reason, from the base.
	res = plan(t, d, releases("3.7.5", "3.7.6"))
	if len(res.Updates) != 0 || !strings.Contains(res.Deps[0].SkipReason, "held by allowedVersions") {
		t.Fatalf("all kept out: updates %+v, skip %q", res.Updates, res.Deps[0].SkipReason)
	}
}

// A vulnerable range without a lock runs its lowest admitted release; the
// fix may sit inside the range and is typed from that floor, never as a
// rollback from the range's ceiling.
func TestSecurityFixInsideARangeIsTypedFromTheFloor(t *testing.T) {
	d := dep("minimist", "^1.2.5", "semver")
	d.RangeStrategy = "bump"
	d.VulnerabilityBound = "1.2.6"
	d.Advisories = []model.Advisory{{ID: "GHSA-x"}}
	res := plan(t, d, releases("1.2.5", "1.2.6", "1.2.8"))
	if len(res.Updates) != 1 {
		t.Fatalf("updates = %+v, skip %q", res.Updates, res.Deps[0].SkipReason)
	}
	u := res.Updates[0]
	if !u.SecurityFix || u.NewVersion != "1.2.6" || u.NewValue != "^1.2.6" || u.Type != model.UpdatePatch {
		t.Errorf("update = %s %s %s security=%v, want a patch security fix to ^1.2.6", u.Type, u.NewVersion, u.NewValue, u.SecurityFix)
	}
}

// update-lockfile with no lock moves nothing: the range admits the target
// and there is no lock to carry it, so the dependency is up to date - even
// for a security fix. With a lock the same update is lock-only.
func TestUpdateLockfileWithoutALockIsUpToDate(t *testing.T) {
	d := dep("typo3/cms-core", "^14.0", "semver")
	d.RangeStrategy = "update-lockfile"
	d.VulnerabilityBound = "14.3.6"
	d.Advisories = []model.Advisory{{ID: "GHSA-x"}}
	rs := releases("14.0.0", "14.3.6")
	res := plan(t, d, rs)
	if len(res.Updates) != 0 || !strings.Contains(res.Deps[0].SkipReason, "up to date") {
		t.Fatalf("updates %+v, skip %q; want up to date", res.Updates, res.Deps[0].SkipReason)
	}
	d.LockedVersion = "14.0.0"
	res = plan(t, d, rs)
	if len(res.Updates) != 1 || !res.Updates[0].LockOnly || !res.Updates[0].SecurityFix {
		t.Fatalf("with a lock: updates %+v; want one lock-only security fix", res.Updates)
	}
}

// A valid range no release satisfies is skipped, pin and all - measured:
// registry.ole-hartwig.eu/devops/images/node:24 with 2.x releases only is
// an invalid value to Renovate - while an invalid value (24-alpine, latest)
// and a satisfied range are pinned.
func TestPinDigestsSkipsARangeNothingSatisfies(t *testing.T) {
	digest := func(model.Dependency, string) (string, error) { return "sha256:abc", nil }
	plan := func(cur string, rs *model.ReleaseSet) []model.Update {
		d := dep("registry.example/node", cur, "semver-partial")
		d.Datasource, d.PinDigests = "docker", true
		return Plan(Request{Deps: []model.Dependency{d}, Releases: func(model.Dependency) *model.ReleaseSet { return rs }, Versionings: registry(), Digest: digest, Now: now}).Updates
	}
	pinned := func(ups []model.Update) bool {
		for _, u := range ups {
			if u.Type == model.UpdatePinDigest {
				return true
			}
		}
		return false
	}
	if pinned(plan("24", releases("2.1.6", "2.3.10"))) {
		t.Error("a range nothing satisfies was pinned")
	}
	if !pinned(plan("24", releases("24.8.0"))) {
		t.Error("a satisfied range was not pinned")
	}
	if !pinned(plan("24-alpine", releases("24.8.0"))) {
		t.Error("an invalid value was not pinned")
	}
}

// internalChecksFilter: strict offers the newest release that already
// satisfies the age, flexible the same with the newest as fallback, none
// the newest regardless (the policy then holds it).
func TestInternalChecksFilterChoosesByAge(t *testing.T) {
	d := dep("left-pad", "1.0.0", "semver")
	d.MinimumReleaseAge = "3 days"
	rs := &model.ReleaseSet{PackageName: "p", Datasource: "npm", Releases: []model.Release{
		{Version: "1.0.0", Timestamp: now.Add(-30 * 24 * time.Hour)},
		{Version: "1.0.1", Timestamp: now.Add(-5 * 24 * time.Hour)},
		{Version: "1.0.2", Timestamp: now.Add(-2 * 24 * time.Hour)},
		{Version: "1.0.3", Timestamp: now.Add(-1 * time.Hour)},
	}}
	pick := func(filter string) string {
		d.InternalChecksFilter = filter
		res := plan(t, d, rs)
		if len(res.Updates) != 1 {
			t.Fatalf("%s: updates %+v skip %q", filter, res.Updates, res.Deps[0].SkipReason)
		}
		return res.Updates[0].NewValue
	}
	if got := pick("none"); got != "1.0.3" {
		t.Errorf("none picked %s, want the newest", got)
	}
	if got := pick("strict"); got != "1.0.1" {
		t.Errorf("strict picked %s, want the newest old enough", got)
	}
	if got := pick("flexible"); got != "1.0.1" {
		t.Errorf("flexible picked %s, want the newest old enough", got)
	}
	// Nothing old enough: strict offers the newest for the policy to hold
	// as pending, flexible the newest with the age waived.
	rs.Releases = rs.Releases[2:]
	d.InternalChecksFilter = "strict"
	res := plan(t, d, rs)
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "1.0.3" || res.Updates[0].AgeWaived {
		t.Errorf("strict with nothing old enough: %+v", res.Updates)
	}
	d.InternalChecksFilter = "flexible"
	res = plan(t, d, rs)
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "1.0.3" || !res.Updates[0].AgeWaived {
		t.Errorf("flexible fallback: %+v", res.Updates)
	}
	// A release without any time counts as young unless timestamp-optional.
	rs.Releases = []model.Release{{Version: "1.0.0"}, {Version: "1.0.5", Timestamp: now.Add(-10 * 24 * time.Hour)}, {Version: "1.0.9"}}
	if got := pick("strict"); got != "1.0.5" {
		t.Errorf("strict passed an undated release over a dated one: %s", got)
	}
	d.TimestampOptional = true
	if got := pick("strict"); got != "1.0.9" {
		t.Errorf("timestamp-optional strict picked %s", got)
	}
}

// A series pin whose index carries a higher series: the pin itself is up
// to date (its own releases stop where the series stops), and the plan
// still says the family moved on - as a notice, never as an edit.
func TestASeriesWithANewerSiblingIsReportedNotRewritten(t *testing.T) {
	rs := releases("1.36.4", "1.36.3")
	rs.NewerStream = &model.Stream{Package: "kubectl-1.37", Versions: []string{"1.37.0", "1.37.2", "not-a-version"}}
	res := plan(t, dep("kubectl-1.36", "1.36.4", "semver"), rs)
	if res.Deps[0].SkipReason == "" || !strings.Contains(res.Deps[0].SkipReason, "up to date") {
		t.Errorf("the pin is up to date within its series: %q", res.Deps[0].SkipReason)
	}
	if len(res.Updates) != 1 {
		t.Fatalf("one notice expected, got %+v", res.Updates)
	}
	u := res.Updates[0]
	if u.Type != model.UpdateMajorAvailable || u.Stream != "kubectl-1.37" || u.NewValue != "1.37.2" {
		t.Errorf("notice %+v", u)
	}
	decided, err := Decide(u, PolicyOf(map[string]any{"enabled": true}, func(string) model.Origin { return model.Origin{Source: "test"} }), now)
	if err != nil {
		t.Fatal(err)
	}
	if len(decided.Blocks) != 1 || decided.Blocks[0].Reason != model.BlockRollingMajor || !strings.Contains(decided.Blocks[0].Note, "kubectl-1.37 carries 1.37.2") {
		t.Errorf("the notice must be held as a rolling major naming the sibling: %+v", decided.Blocks)
	}
	// Beside an ordinary update the notice is a second update of its own.
	rs = releases("1.36.5", "1.36.4")
	rs.NewerStream = &model.Stream{Package: "kubectl-1.37", Versions: []string{"1.37.0"}}
	res = plan(t, dep("kubectl-1.36", "1.36.4", "semver"), rs)
	if len(res.Updates) != 2 {
		t.Fatalf("an update and a notice expected, got %+v", res.Updates)
	}
	// No sibling, no notice.
	res = plan(t, dep("kubectl-1.36", "1.36.4", "semver"), releases("1.36.4"))
	if len(res.Updates) != 0 {
		t.Errorf("without a sibling nothing is reported: %+v", res.Updates)
	}
	// A sibling that is older than the package itself is a pinned old
	// series beside the main line, not a newer stream.
	rs = releases("2.15.4")
	rs.NewerStream = &model.Stream{Package: "libxml2-2.13-utils", Versions: []string{"2.13.9"}}
	res = plan(t, dep("libxml2-utils", "2.15.4", "semver"), rs)
	if len(res.Updates) != 0 {
		t.Errorf("an older sibling series is no notice: %+v", res.Updates)
	}
}

// A released version whose digest moved is not an update: the tag was
// re-pushed. Without the warning the merge request reads "digest bump", which
// is the same title a moving `latest` gets.
func TestAMovedReleaseTagIsWarnedAbout(t *testing.T) {
	digests := map[string]string{"2.10.0": "sha256:bbbb", "2": "sha256:dddd", "latest": "sha256:ffff"}
	req := func(d model.Dependency, rs *model.ReleaseSet) Request {
		return Request{
			Deps: []model.Dependency{d}, Releases: func(model.Dependency) *model.ReleaseSet { return rs },
			Versionings: registry(), Now: now,
			Digest: func(_ model.Dependency, v string) (string, error) {
				if x, ok := digests[v]; ok {
					return x, nil
				}
				return "", fmt.Errorf("no manifest for %s", v)
			},
		}
	}

	// The release moved: one update AND one warning saying what happened.
	released := dep("app", "2.10.0", "semver")
	released.CurrentDigest = "sha256:aaaa"
	res := Plan(req(released, releases("2.10.0")))
	if len(res.Updates) != 1 || res.Updates[0].Type != model.UpdateDigest {
		t.Fatalf("expected one digest update: %+v", res.Updates)
	}
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0].Msg, "released version") ||
		!strings.Contains(res.Warnings[0].Msg, "aaaa") || !strings.Contains(res.Warnings[0].Msg, "bbbb") {
		t.Errorf("no warning naming both digests: %+v", res.Warnings)
	}

	// A major LINE moves by design - that is what asking for `2` means. The
	// first version of this check warned here, and the golden estate caught it.
	line := dep("app", "2", "semver")
	line.CurrentDigest = "sha256:cccc"
	res = Plan(req(line, releases("2")))
	if len(res.Updates) != 1 {
		t.Fatalf("the line still refreshes its digest: %+v", res.Updates)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("a moving line must not warn: %+v", res.Warnings)
	}

	// Neither does a tag that is no version at all.
	rolling := dep("app", "", "semver")
	rolling.CurrentDigest = "sha256:eeee"
	res = Plan(req(rolling, releases("2.10.0")))
	if len(res.Warnings) != 0 {
		t.Errorf("latest is expected to move: %+v", res.Warnings)
	}
}

func TestReleasedTagIsACompleteVersion(t *testing.T) {
	for _, tc := range []struct {
		tag  string
		want bool
	}{
		{"latest", false}, {"stable", false}, {"edge", false}, {"main", false},
		{"2", false}, {"24", false}, {"3.22", false}, {"3.22-alpine", false},
		{"v2.10.0", true}, {"2.10.0", true}, {"1.36.4-k3s1", true}, {"v1.36.4+k3s1", true},
		{"", false},
	} {
		if got := releasedTag(tc.tag); got != tc.want {
			t.Errorf("releasedTag(%q) = %v, want %v", tc.tag, got, tc.want)
		}
	}
}

// npmRangeForTest reads a space-separated conjunction of >= and < bounds, the
// shape wolfi-packages' interpreter rules use, and records the version it
// was asked about - the coerced candidate, not the release's own spelling.
type npmRangeForTest struct {
	testScheme
	asked *[]string
}

func (npmRangeForTest) Name() string { return "npm" }
func (npmRangeForTest) IsValid(s string) bool {
	return strings.HasPrefix(s, ">=") && strings.Contains(s, " <")
}
func (n npmRangeForTest) Satisfies(v, rng string) bool {
	*n.asked = append(*n.asked, v)
	lo, hi, _ := strings.Cut(strings.TrimPrefix(rng, ">="), " <")
	pv, _ := semverx.Parse(v)
	plo, _ := semverx.Parse(lo)
	phi, _ := semverx.Parse(hi)
	return semverx.CompareVersions(pv, plo) >= 0 && semverx.CompareVersions(pv, phi) < 0
}

// A scheme without a range form reads allowedVersions as an npm range, as
// Renovate does. wolfi-packages holds its PHP 8.4 interpreter on the 8.4 line
// with ">=8.4.0 <8.5.0" under semver; before this the planner refused the
// constraint with a warning and planned no update at all - not the patch
// release the rule exists to let through. Without an npm scheme to fall back
// on, the constraint is still refused, by name.
func TestAllowedVersionsFallsBackToAnNpmRange(t *testing.T) {
	var asked []string
	reg := registry()
	reg["npm"] = npmRangeForTest{asked: &asked}
	d := dep("php/php-src", "8.4.12", "semver")
	d.AllowedVersions = ">=8.4.0 <8.5.0"
	res := Plan(Request{Deps: []model.Dependency{d}, Releases: func(model.Dependency) *model.ReleaseSet {
		return releases("8.4.13", "8.5.0", "v8.4.14")
	}, Versionings: reg, Now: now})
	if len(res.Warnings) != 0 || len(res.Updates) != 1 || res.Updates[0].NewValue != "v8.4.14" {
		t.Errorf("updates %+v, warnings %v; want v8.4.14 alone", res.Updates, res.Warnings)
	}
	if !slices.Contains(asked, "8.4.14") || slices.Contains(asked, "v8.4.14") {
		t.Errorf("the npm range was asked about %v; want the coerced 8.4.14", asked)
	}

	res = Plan(Request{Deps: []model.Dependency{d}, Releases: func(model.Dependency) *model.ReleaseSet {
		return releases("8.4.13")
	}, Versionings: registry(), Now: now})
	if len(res.Warnings) != 1 || !strings.Contains(res.Warnings[0].Msg, "nor an npm range") {
		t.Errorf("without an npm scheme: warnings %v", res.Warnings)
	}
}

// A dependency whose every newer release allowedVersions keeps out is not
// up to date: the plan names the constraint, the rule that set it and the
// newest release it costs, and the dashboard shows that line where it hides
// "up to date". One that still gets an update, or has nothing newer at all,
// reads as before.
func TestAllowedVersionsExcludingEverythingSaysSo(t *testing.T) {
	d := dep("php", "8.2.30", "semver")
	d.AllowedVersions = "/^8\\.2\\./"
	d.AllowedVersionsBy = "packageRules[12]"
	res := plan(t, d, releases("8.2.30", "8.3.1", "8.5.2", "8.4.9"))
	want := `held by allowedVersions "/^8\\.2\\./" (packageRules[12]): 3 newer releases excluded, the newest 8.5.2`
	if len(res.Updates) != 0 || res.Deps[0].SkipReason != want {
		t.Errorf("skip %q, updates %+v; want %q", res.Deps[0].SkipReason, res.Updates, want)
	}

	res = plan(t, d, releases("8.2.30", "8.2.31", "8.3.1"))
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "8.2.31" {
		t.Errorf("an admitted release is still offered: %+v %q", res.Updates, res.Deps[0].SkipReason)
	}
	res = plan(t, d, releases("8.2.29", "8.2.30"))
	if !strings.HasPrefix(res.Deps[0].SkipReason, "up to date") {
		t.Errorf("nothing newer is up to date, whatever the constraint: %q", res.Deps[0].SkipReason)
	}
	d.AllowedVersionsBy = ""
	res = plan(t, d, releases("8.3.1"))
	if want := `held by allowedVersions "/^8\\.2\\./" (the configuration): 1 newer release excluded, the newest 8.3.1`; res.Deps[0].SkipReason != want {
		t.Errorf("without a rule: %q", res.Deps[0].SkipReason)
	}
}

// A dependency that gets the update its rule admits still names what the
// rule keeps out, when that is newer than every update planned - and only
// then: a release excluded below the target costs nothing.
func TestAllowedVersionsBesideAnUpdateNamesWhatItKeepsOut(t *testing.T) {
	d := dep("php", "8.2.30", "semver")
	d.AllowedVersions = "/^8\\.2\\./"
	d.AllowedVersionsBy = "packageRules[12]"
	res := plan(t, d, releases("8.2.31", "8.3.1", "8.4.2"))
	want := `held by allowedVersions "/^8\\.2\\./" (packageRules[12]): 2 newer releases excluded, the newest 8.4.2`
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "8.2.31" || res.Deps[0].HeldBack != want {
		t.Errorf("updates %+v, heldBack %q; want 8.2.31 and %q", res.Updates, res.Deps[0].HeldBack, want)
	}
	if res.Deps[0].SkipReason != "" {
		t.Errorf("a dependency with an update has no skip reason: %q", res.Deps[0].SkipReason)
	}

	d.AllowedVersions = "!/^8\\.2\\.31$/"
	res = plan(t, d, releases("8.2.31", "8.2.32"))
	if len(res.Updates) != 1 || res.Updates[0].NewValue != "8.2.32" || res.Deps[0].HeldBack != "" {
		t.Errorf("an exclusion below the target: updates %+v, heldBack %q", res.Updates, res.Deps[0].HeldBack)
	}
}

// coerce is semver.coerce's reading: the first one to three numbers, padded.
func TestCoerce(t *testing.T) {
	for _, tc := range []struct {
		in, want string
		ok       bool
	}{
		{"8.4.13", "8.4.13", true},
		{"v8.4.13", "8.4.13", true},
		{"8.4", "8.4.0", true},
		{"8", "8.0.0", true},
		{"1.2.3.4", "1.2.3", true},
		{"1.2.3-rc1", "1.2.3", true},
		{"php-8.04.1", "8.4.1", true},
		{"latest", "", false},
	} {
		got, ok := coerce(tc.in)
		if got != tc.want || ok != tc.ok {
			t.Errorf("coerce(%q) = %q, %t; want %q, %t", tc.in, got, ok, tc.want, tc.ok)
		}
	}
}

// A withdrawal list - or a mistaken advisory - may name a fix version
// below the one in use. The fast path then has nothing to do: it never
// moves a dependency down, and it never reports the lower bound as a
// missing fix either (AUD-007, the withdrawn-images list drives the fast
// path with no signature; a downgrade through it must be impossible).
func TestASecurityFixNeverMovesBelowTheVersionInUse(t *testing.T) {
	d := dep("lodash", "4.18.1", "semver")
	d.VulnerabilityBound = "4.17.21"
	d.Advisories = []model.Advisory{{ID: "GHSA-x", Fixed: "4.17.21"}}
	res := plan(t, d, releases("4.17.20", "4.17.21", "4.18.0", "4.18.1"))
	for _, u := range res.Updates {
		if u.NewValue != "4.18.1" && u.NewVersion != "4.18.1" {
			t.Fatalf("planned a move to %s from a bound below the version in use", u.NewValue)
		}
	}
	if len(res.Updates) != 0 {
		t.Errorf("want no update, got %+v", res.Updates)
	}
	if len(res.Warnings) != 0 {
		t.Errorf("a bound already satisfied is not a missing fix: %+v", res.Warnings)
	}
}
