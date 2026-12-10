// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

// Package model holds the typed data the pipeline stages pass to one another,
// and the on-disk shape of plan.json.
//
// It is layer 0: pure data, standard library only, no knowledge of any stage.
//
// Two of the repository's invariants are carried by the types here rather than
// by anyone remembering them:
//
//   - An Update that does not happen carries its Blocks, so a plan states why
//     nothing happens. Absence is never expressed as absence.
//   - Apply consumes Edits - byte ranges plus replacements - not Dependencies,
//     so nothing downstream of the planner can invent a change, and format
//     preservation stops being a rule someone has to follow.
package model

import (
	"slices"
	"strconv"
	"strings"
	"time"
)

// SchemaVersion is the version of the plan.json contract. Bump it when a
// change would make an older reader wrong, not merely incomplete.
const SchemaVersion = 1

// Origin says where a resolved value came from. Provenance is kept as a chain
// rather than a winner: print-config --explain prints every place that set a
// key and which one won, which is what makes a rule-ordering surprise
// diagnosable instead of repeatable.
type Origin struct {
	// Source is "file:<path>", "preset:<name>", "env:<var>", "cli" or
	// "builtin".
	Source string `json:"source"`
	// Pointer is an RFC 6901 JSON pointer into that source.
	Pointer string `json:"pointer,omitempty"`
	// Rule is the index into the flattened packageRules array, or -1.
	Rule int `json:"rule"`
	// Order is a monotonic application counter: the tiebreak, and the audit
	// trail.
	Order int `json:"order"`
}

// NoRule is the Rule value for a value that did not come from a packageRule.
const NoRule = -1

// RepoRef identifies one repository.
type RepoRef struct {
	Path   string `json:"path"`             // "pinup/pinup"
	Host   string `json:"host,omitempty"`   // "git.ole-hartwig.eu"
	Branch string `json:"branch,omitempty"` // the base branch
	SHA    string `json:"sha,omitempty"`    // the base commit
}

// Locus is what makes a text manager format-preserving: byte offsets into the
// file exactly as it was read. Nothing is ever re-serialized.
type Locus struct {
	ValueStart int `json:"valueStart"`
	ValueEnd   int `json:"valueEnd"`
	// DigestStart and DigestEnd are -1 when the digest group did not
	// participate in the match.
	DigestStart int `json:"digestStart"`
	DigestEnd   int `json:"digestEnd"`
	// Line is for humans reading the report; offsets are what edits use.
	Line int `json:"line,omitempty"`
}

// NoDigest is the Locus offset for an absent digest.
const NoDigest = -1

// Dependency is one reference to something versioned, found in one file.
type Dependency struct {
	Manager string `json:"manager"`
	File    string `json:"file"`
	// CustomManager is the index of the custom manager that produced this
	// dependency, or -1 for a built-in manager.
	CustomManager int `json:"customManager"`

	DepName     string `json:"depName"`
	PackageName string `json:"packageName,omitempty"`
	DepType     string `json:"depType,omitempty"`

	CurrentValue  string `json:"currentValue"`
	CurrentDigest string `json:"currentDigest,omitempty"`
	// LockedVersion is the version a lock file pins this dependency to, when
	// a manager's caller supplies one; extraction from the manifest alone
	// leaves it empty.
	LockedVersion string `json:"lockedVersion,omitempty"`

	Datasource   string   `json:"datasource"`
	Versioning   string   `json:"versioning,omitempty"`
	RegistryURLs []string `json:"registryUrls,omitempty"`
	// SourceURL is where the package's source lives, as the datasource
	// reported it during lookup. Empty until then; the rules that match on
	// it (matchSourceUrls, 445 of the resolved rules) cannot fire before.
	SourceURL string `json:"sourceUrl,omitempty"`
	// AllowedVersions, when set by a rule, restricts the candidates: a range
	// in the dependency's scheme, or /regex/, or !/regex/.
	AllowedVersions string `json:"allowedVersions,omitempty"`
	// AllowedVersionsBy names the rule that set AllowedVersions, so a
	// dependency whose every newer release it excludes can say who holds
	// it rather than reading as up to date.
	AllowedVersionsBy string `json:"allowedVersionsBy,omitempty"`
	// HeldBack is set when the dependency gets an update and allowedVersions
	// still keeps newer releases out: the update is what the rule admits,
	// and this names what it costs. One whose every newer release the rule
	// excludes says the same in SkipReason instead.
	HeldBack string `json:"heldBack,omitempty"`
	// RangeStrategy is how a range current value moves: replace (a newer
	// version outside the range replaces it), bump (the range's floor is
	// raised even for a version it admits), update-lockfile (a version the
	// range admits moves only the lock), pin (the range becomes the one
	// version it resolves to). Empty means replace.
	RangeStrategy string `json:"rangeStrategy,omitempty"`
	// PinDigests asks for a reference without a digest to be pinned to
	// the digest its value resolves to (a pinDigest update). Rule 760 of
	// the estate's configuration sets it for every docker dependency.
	PinDigests bool `json:"pinDigests,omitempty"`
	// Analyze asks for the effective classification of this dependency's
	// updates, from a rule's `analyze: true`; off by default, since an
	// analyzer fetches both versions of the thing.
	Analyze bool `json:"analyze,omitempty"`
	// AllowUnstable is a rule's `ignoreUnstable: false`: prereleases are
	// candidates even for a stable current version. The default (true,
	// Renovate's and the estate's) leaves it off, and a stable pin then
	// moves to stable releases only.
	AllowUnstable bool `json:"allowUnstable,omitempty"`
	// MinimumReleaseAge and InternalChecksFilter, from the pre-lookup rule
	// pass, let the planner choose among candidates by age: under
	// "strict" the newest release that already satisfies the age is the
	// candidate, under "flexible" the same with the newest as fallback,
	// under "none" (the default) the newest, held until it is old enough.
	MinimumReleaseAge    string `json:"minimumReleaseAge,omitempty"`
	InternalChecksFilter string `json:"internalChecksFilter,omitempty"`
	TimestampOptional    bool   `json:"timestampOptional,omitempty"`

	// ExtractVersion is a regex with a named group "version", applied to a
	// release before comparison.
	ExtractVersion string `json:"extractVersion,omitempty"`

	// Advisories are the security advisories that affect the current
	// version, as the advisory database answered; VulnerabilityBound is
	// the highest of their fix versions. A bound turns the dependency's
	// plan into a fix: the lowest release at or above it, on the fast
	// path, instead of the usual buckets. Empty when nothing affects the
	// current version or the datasource has no advisory ecosystem.
	Advisories         []Advisory `json:"advisories,omitempty"`
	VulnerabilityBound string     `json:"vulnerabilityBound,omitempty"`
	// OSVEcosystem is the advisory ecosystem a custom datasource's
	// configuration names for this dependency (customDatasources.<name>.
	// osvEcosystem); empty for the built-in datasources, whose ecosystem
	// follows from the datasource. It travels into the consumer index so
	// the advisory watch, which reads no configuration, asks the same.
	OSVEcosystem string `json:"osvEcosystem,omitempty"`
	// OSVPackage is the advisory package a rule mapped this dependency to
	// (packageRules[].osvPackage) - a pin whose datasource has no advisory
	// ecosystem, such as a github-releases binary that is a Go module.
	// OSVPackageBy names the rule. Nil without such a rule: pinup never
	// guesses a mapping from a repository name.
	OSVPackage   *OSVPackage `json:"osvPackage,omitempty"`
	OSVPackageBy string      `json:"osvPackageBy,omitempty"`
	// AdvisoryRepositories are the GitHub repositories ("owner/repo") a
	// rule says publish this dependency's security advisories
	// (packageRules[].advisoryRepository); AdvisoryRepositoriesBy names
	// the rule. Without one, a helm chart's repositories come from its
	// index's sources and home.
	AdvisoryRepositories   []string `json:"advisoryRepositories,omitempty"`
	AdvisoryRepositoriesBy string   `json:"advisoryRepositoriesBy,omitempty"`
	// AdvisoryCoverage says whether anything would tell the run that this
	// dependency's current version is vulnerable, and how: an advisory
	// source was asked, only a withdrawal list speaks for it, or nothing
	// does - with the reason. Nil when the run asked no advisory source
	// (osvVulnerabilityAlerts off) or skipped the dependency.
	AdvisoryCoverage *DependencyCoverage `json:"advisoryCoverage,omitempty"`

	// Artifact is set on a component read from an artifact manifest
	// (artifactManifests): a module or package the build of File shipped
	// without a line that names it. It says which manifest named the
	// component and how a pin for it is written when an advisory names a
	// fix. Nil for every dependency a manager extracted from the file.
	Artifact *ArtifactRef `json:"artifact,omitempty"`

	// Captures holds every named regex group the manager matched, so
	// templates can reference groups this package has never heard of.
	Captures map[string]string `json:"captures,omitempty"`
	// Absent names the groups that did not participate. Present-but-empty and
	// absent are different: an absent group leaves a templated field unset
	// rather than empty, and that difference is what lets one manager replace
	// the pairs Renovate needs.
	Absent map[string]bool `json:"absent,omitempty"`

	Locus Locus `json:"locus"`

	// SkipReason is set when this dependency yields no update. A dependency
	// with neither an update nor a skip reason is a bug, and the golden tests
	// assert against it.
	SkipReason string `json:"skipReason,omitempty"`

	// Disabled is why this dependency is not updated on its own - an
	// indirect Go module, a rule that says enabled: false. Unlike a skip it
	// is still asked about advisories: a security fix reaches a disabled
	// dependency (measured: Renovate opens "update module golang.org/x/mod
	// to v0.40.0 [security]" for a `// indirect` requirement). Without one
	// the reason becomes the skip.
	Disabled string `json:"disabled,omitempty"`

	LockFiles []string `json:"lockFiles,omitempty"`
}

// Advisory is one security advisory affecting a dependency's current
// version. Fixed is the version that resolves it for the range the current
// version sits in, or empty when the advisory names none.
type Advisory struct {
	ID        string    `json:"id"`
	Aliases   []string  `json:"aliases,omitempty"`
	Summary   string    `json:"summary,omitempty"`
	Severity  string    `json:"severity,omitempty"`
	Fixed     string    `json:"fixed,omitempty"`
	Published time.Time `json:"published,omitzero"`
	// URL is the advisory's own page where its source has one that is not
	// derivable from the id: a GitHub repository advisory, which no global
	// database carries.
	URL string `json:"url,omitempty"`
	// Withdrawn marks an advisory that is the repository's own withdrawal
	// of the current version (ReleaseSet.Withdrawn), not a database record.
	// Fixed is then the replacement.
	Withdrawn bool `json:"withdrawn,omitempty"`
	// Package and Installed name the locked package an advisory was found
	// on when it is not the dependency itself: a transitive package in the
	// lock a lock-file refresh moves (osvTransitiveAlerts).
	Package   string `json:"package,omitempty"`
	Installed string `json:"installed,omitempty"`
	// Exploited is the CISA KEV entry for the advisory's CVE: the
	// vulnerability is being exploited, not only exploitable. nil when it
	// is not listed, or the catalog was not read.
	Exploited *Exploited `json:"exploited,omitempty"`
}

// Exploited is the part of a CISA Known Exploited Vulnerabilities entry a
// plan, a dashboard and a merge request name. DateAdded and DueDate are as
// the catalog writes them (YYYY-MM-DD); Ransomware is its
// knownRansomwareCampaignUse.
type Exploited struct {
	CVE        string `json:"cve"`
	DateAdded  string `json:"dateAdded,omitempty"`
	DueDate    string `json:"dueDate,omitempty"`
	Ransomware string `json:"ransomware,omitempty"`
}

// ExploitedCVEs names the dependency's advisories that CISA lists as
// exploited, each CVE once, in advisory order. Empty when none is.
func (d Dependency) ExploitedCVEs() []string {
	var out []string
	for _, a := range d.Advisories {
		if a.Exploited != nil && !slices.Contains(out, a.Exploited.CVE) {
			out = append(out, a.Exploited.CVE)
		}
	}
	return out
}

// WithdrawnNote says why a dependency's current version was withdrawn -
// "withdrawn: CVE-…, replacement 1.20.0-r0" - or "" when it was not. The
// dashboard, the plan report and the merge request all name it the same way.
func (d Dependency) WithdrawnNote() string {
	var ids []string
	replacement, found := "", false
	for _, a := range d.Advisories {
		if !a.Withdrawn {
			continue
		}
		found = true
		if a.ID != "withdrawn" {
			ids = append(ids, a.ID)
		}
		replacement = a.Fixed
	}
	if !found {
		return ""
	}
	note := "withdrawn"
	if len(ids) > 0 {
		note += ": " + strings.Join(ids, ", ")
	}
	if replacement != "" {
		note += ", replacement " + replacement
	}
	return note
}

// NoCustomManager is the CustomManager value for a built-in manager.
const NoCustomManager = -1

// Key identifies a dependency within a plan, for cross-referencing from
// branches without repeating the whole record. The locus is part of it:
// the same include named three times in one file is three dependencies
// with three edits, and a key that did not tell them apart made every
// consumer of the plan dedupe by hand (measured: lint-tools in pinup's
// own .gitlab-ci.yml, 2026-09-13).
// The manager is part of it too: the estate's gitlabci manager and a
// custom regex manager read the same include on the same line and decide
// differently about it (one under semver-partial, one under semver).
func (d Dependency) Key() string {
	manager := d.Manager
	if d.CustomManager != NoCustomManager {
		manager += "#" + strconv.Itoa(d.CustomManager)
	}
	return d.File + "|" + manager + "|" + d.DepName + "|" + d.CurrentValue + "|" + strconv.Itoa(d.Locus.ValueStart)
}

// Release is one version a datasource offers.
type Release struct {
	Version string `json:"version"`
	Digest  string `json:"digest,omitempty"`
	// Timestamp is the zero time when the datasource supplies none. That is a
	// correctness-relevant distinction: it drives minimumReleaseAgeBehaviour
	// and the firstseen fallback.
	Timestamp time.Time `json:"timestamp,omitzero"`
	// FirstSeen is when this process's cache first observed the version -
	// the fallback age for a datasource that publishes no timestamp. It is
	// never earlier than the cache's own life, which is why a near-empty
	// cache must be warned about rather than trusted.
	FirstSeen   time.Time `json:"firstSeen,omitzero"`
	Deprecated  bool      `json:"deprecated,omitempty"`
	RegistryURL string    `json:"registryUrl,omitempty"`
	SourceURL   string    `json:"sourceUrl,omitempty"`
}

// ReleaseSet is what a datasource returns for one package.
type ReleaseSet struct {
	PackageName string    `json:"packageName"`
	Datasource  string    `json:"datasource"`
	RegistryURL string    `json:"registryUrl,omitempty"`
	Releases    []Release `json:"releases"`
	SourceURL   string    `json:"sourceUrl,omitempty"`
	// SourceURLs are every place the package's index names for its
	// source, in its order - a helm chart's sources, then home - where
	// SourceURL keeps only the first. The GitHub advisory lookup reads
	// them; nothing else does.
	SourceURLs []string  `json:"sourceUrls,omitempty"`
	FetchedAt  time.Time `json:"fetchedAt,omitzero"`
	FromCache  bool      `json:"fromCache,omitempty"`
	// Err records a soft failure. A datasource that fails degrades to a plan
	// warning; it never fails the run for the whole repository.
	Err string `json:"err,omitempty"`
	// NewerStream names a sibling package of a higher series where the
	// package is one of a series - kubectl-1.36 beside kubectl-1.37,
	// valkey-cli beside valkey-9.1-cli. A series pin cannot see the next
	// series through its own releases: the name is the series. Set by
	// datasources whose index carries the whole family (apk).
	NewerStream *Stream `json:"newerStream,omitempty"`
	// Withdrawn lists the versions of this package its repository has
	// withdrawn - a known vulnerability, a broken build - with the
	// replacement it names. Such a version is never among Releases; a
	// dependency still on one is moved off it like a security fix. Set by
	// datasources whose repository publishes a withdrawal list (apk).
	Withdrawn []Withdrawal `json:"withdrawn,omitempty"`
	// WithdrawnErr is why the withdrawal list could not be read. It is a
	// warning, never a failed lookup: without the list the run plans as it
	// did before there was one.
	WithdrawnErr string `json:"withdrawnErr,omitempty"`
	// WithdrawnWarn is a doubt about the withdrawal list that did not stop
	// it from being used: its signature could not be verified and the
	// installation chose to warn rather than refuse (docker, the image
	// list). The run says so once and plans with the list.
	WithdrawnWarn string `json:"withdrawnWarn,omitempty"`
	// WithdrawalList is the withdrawal list that speaks for this package:
	// read without error from a source that serves it - an apk mirror
	// whose index carries the package, the installation's image list for
	// an image on a registry that list names. Empty when none does.
	WithdrawalList string `json:"withdrawalList,omitempty"`
}

// LinkedAdvisories names the advisories that carry their own page -
// GitHub repository advisories, which no database a reader would look an
// id up in carries - as markdown links with their severity:
// "[GHSA-jmcf-mrh6-hp33](https://github.com/…) (MEDIUM)". "" when none
// does; an OSV id needs no link to be found.
func LinkedAdvisories(advisories []Advisory) string {
	var parts []string
	for _, a := range advisories {
		if a.URL == "" {
			continue
		}
		p := "[" + a.ID + "](" + a.URL + ")"
		if a.Severity != "" {
			p += " (" + a.Severity + ")"
		}
		if a.Fixed != "" {
			p += " fixed in " + a.Fixed
		}
		parts = append(parts, p)
	}
	return strings.Join(parts, ", ")
}

// OSVPackage names a package in an OSV ecosystem.
type OSVPackage struct {
	Ecosystem string `json:"ecosystem"`
	Name      string `json:"name"`
}

// The three coverage states of a dependency (DependencyCoverage.State).
const (
	// CoveredByAdvisories: an advisory source was asked about the
	// current version.
	CoveredByAdvisories = "advisories"
	// CoveredByWithdrawal: no advisory source has an ecosystem for it, but
	// its publisher's withdrawal list would move it off a withdrawn version.
	CoveredByWithdrawal = "withdrawal"
	// NotCovered: nothing would tell the run that the version is
	// vulnerable.
	NotCovered = "none"
)

// The reasons a dependency is not asked about (DependencyCoverage.Reason).
const (
	// ReasonNoEcosystem: the datasource has no advisory ecosystem, and its
	// configuration names none.
	ReasonNoEcosystem = "no-ecosystem"
	// ReasonOtherVersioning: the datasource names an ecosystem, but this
	// dependency is not written in that ecosystem's versioning (composer's
	// php platform entries resolved through an apk datasource).
	ReasonOtherVersioning = "other-versioning"
	// ReasonNoVersion: no single version could be asked about - a range
	// without a lock that admits no known release, or a value the
	// versioning does not read.
	ReasonNoVersion = "no-version"
)

// DependencyCoverage is one dependency's advisory coverage.
type DependencyCoverage struct {
	// State is CoveredByAdvisories, CoveredByWithdrawal or NotCovered.
	State string `json:"state"`
	// Sources are the advisory sources asked: "osv", "packagist", "private".
	Sources []string `json:"sources,omitempty"`
	// Withdrawal is the withdrawal list that speaks for the dependency,
	// in either covered state.
	Withdrawal string `json:"withdrawal,omitempty"`
	// Reason is why no advisory source was asked; set unless State is
	// CoveredByAdvisories.
	Reason string `json:"reason,omitempty"`
}

// Withdrawal is one withdrawn version of a package: the advisory ids that
// withdrew it, the version to move to instead, and why.
type Withdrawal struct {
	Version     string    `json:"version"`
	IDs         []string  `json:"ids,omitempty"`
	Replacement string    `json:"replacement,omitempty"`
	Reason      string    `json:"reason,omitempty"`
	Date        time.Time `json:"date,omitzero"`
	Source      string    `json:"source,omitempty"`
}

// Stream is a sibling package of a higher series and its versions, in
// the index's order; the planner picks the newest with the dependency's
// own versioning.
type Stream struct {
	Package  string   `json:"package"`
	Versions []string `json:"versions"`
}

// ArtifactManager is the manager name a component of an artifact manifest
// is recorded under. It extracts nothing - the manifest stage reads the
// components - and edits one thing: the line a configured pin writes.
const ArtifactManager = "artifact"

// ArtifactRef is what a dependency read from an artifact manifest carries:
// the manifest that named it and, when the configuration says how, the
// place and the shape of the pin an advisory would make pinup write.
type ArtifactRef struct {
	// Manifest is the index into the flattened artifactManifests list.
	Manifest int `json:"manifest"`
	// Source is where the manifest was read from, for the reader of the
	// plan: a path in the repository, a URL, or "artifact <project>@<ref>
	// <job>:<path>".
	Source string `json:"source"`
	// After and Line are the pin's `after` pattern and `line` template as
	// configured; both empty when the manifest configures no pin, or the
	// pin does not cover this component's datasource. The edit is computed
	// from them against the file as read, so a file that changed under the
	// run is refused rather than patched.
	After string `json:"after,omitempty"`
	Line  string `json:"line,omitempty"`
}

// Pinnable reports whether the configuration says how a pin for this
// component is written.
func (a *ArtifactRef) Pinnable() bool { return a != nil && a.After != "" && a.Line != "" }

// ArtifactManifest is one `artifactManifests` entry from the configuration:
// the files whose build a manifest describes, where the manifest is read
// from, its format, and how a missing pin is written.
type ArtifactManifest struct {
	// Index is the position in the flattened artifactManifests list; it
	// travels onto every dependency the manifest produces.
	Index int
	// FilePatterns are matchFileNames, in the `/regex/` or glob form.
	FilePatterns []string
	// Format is "cyclonedx", "spdx", "trivy" or "go-modules".
	Format string
	// Exactly one of Path, URL and Artifact names the source; each is a
	// template rendered per matching file.
	Path     string
	URL      string
	Artifact *ArtifactSource
	// Datasources, when set, keeps only components of these datasources.
	Datasources []string
	// Pin, when set, says how a component without a line is written.
	Pin         *ArtifactPin
	Description []string
}

// ArtifactSource is a CI artifact read through the platform.
type ArtifactSource struct {
	// Project is the platform project; "" means the repository itself.
	Project string
	// Ref is the branch or tag whose latest successful pipeline is read;
	// "" means the project's default branch.
	Ref  string
	Job  string
	Path string
}

// ArtifactPin says how a component without a line is written into the file
// the manifest belongs to.
type ArtifactPin struct {
	// After is the RE2 pattern whose last match marks the place: the line
	// is inserted after the line that match ends on.
	After string
	// Line is the template of the new line.
	Line string
	// Datasources, when set, narrows the pin to components of these
	// datasources; the rest stay reported.
	Datasources []string
}

// Covers reports whether the pin writes components of a datasource.
func (p *ArtifactPin) Covers(datasource string) bool {
	if p == nil || p.After == "" || p.Line == "" {
		return false
	}
	return len(p.Datasources) == 0 || slices.Contains(p.Datasources, datasource)
}

// CustomDatasource is one `customDatasources` entry from the configuration:
// a URL template, a format, and JSONata transforms that shape the fetched
// document into {"releases": [{"version": ...}]}.
type CustomDatasource struct {
	Name string
	// DefaultRegistryURLTemplate renders with {{packageName}}.
	DefaultRegistryURLTemplate string
	// Format is "json" or "plain" (one version per line).
	Format             string
	TransformTemplates []string
}

// CustomManager is one `customManagers` entry from the configuration.
type CustomManager struct {
	// Index is the position in the flattened customManagers array. It travels
	// onto every dependency this manager produces, so a plan can say which
	// definition found a thing.
	Index int

	FilePatterns  []string
	MatchStrings  []string
	MatchStrategy string // "any" (default) or "recursive"; "combination" is refused

	DepNameTemplate        string
	PackageNameTemplate    string
	DatasourceTemplate     string
	VersioningTemplate     string
	RegistryURLTemplate    string
	ExtractVersionTemplate string
	DepTypeTemplate        string
	CurrentValueTemplate   string

	Description []string
}
