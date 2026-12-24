// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

// Package report derives cross-repository views from plans.
//
// Layer 4. The consumer index is the first: every plan a run produces lists
// the dependencies of one repository, so the set of plans a partition
// produces is a reverse index from package to the repositories that depend
// on it - for free, from work already done. The release fast lane reads it
// to run against the consumers of a package that was just released, rather
// than searching or cloning the estate to find them, which is what cost the
// Renovate runner 30 to 120 minutes per release. The index also keeps each
// repository's dependencies with their versions, so the advisory watch can
// ask OSV about the whole estate without a clone (plan.md §6.5).
package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/ohartwig/pinup/model"
)

// Index maps a dependency reference to the repositories that carry it.
type Index struct {
	GeneratedAt time.Time `json:"generatedAt"`
	// Consumers is keyed "datasource|packageName" (packageName falling back
	// to depName), each value the sorted repository paths.
	Consumers map[string][]string `json:"consumers"`
	// Repositories records when each repository was last indexed, so a
	// repository that disappeared is not carried forever.
	Repositories map[string]time.Time `json:"repositories"`
	// Dependencies is what each repository carries, by version: the
	// advisory watch's input. A repository's list is replaced whole when
	// it is recorded again. Absent in an index written before it existed.
	Dependencies map[string][]Dependency `json:"dependencies,omitempty"`
}

// Dependency is one entry of Index.Dependencies: enough to ask a
// vulnerability database about it and to name it in a targeted run.
type Dependency struct {
	Datasource  string `json:"datasource"`
	PackageName string `json:"packageName"`
	// Version is the dependency's locked version when one is known, else
	// its current value - a range is not a version, and the watch says so
	// rather than asking about it.
	Version    string `json:"version"`
	Versioning string `json:"versioning,omitempty"`
	File       string `json:"file"`
	// OSVEcosystem is the advisory ecosystem the run's configuration named
	// for a custom datasource (model.Dependency.OSVEcosystem).
	OSVEcosystem string `json:"osvEcosystem,omitempty"`
	// Withdrawal is the withdrawal list that speaks for the dependency
	// (model.DependencyCoverage.Withdrawal), so the watch can tell
	// "covered by a withdrawal list only" from "not covered".
	Withdrawal string `json:"withdrawal,omitempty"`
	// OSVName is the package name a rule mapped the dependency to
	// (model.Dependency.OSVPackage), asked in OSVEcosystem instead of its
	// datasource's own ecosystem.
	OSVName string `json:"osvName,omitempty"`
	// Lock is set on a package only a lock pins (model.LockedPackage):
	// the lock file, which is also File. The watch asks about it like any
	// dependency; a hit starts the targeted run, whose lock advisory check
	// plans the lock's security refresh. Such an entry names no consumer:
	// a release of a transitive package is not news to the fast lane.
	Lock string `json:"lock,omitempty"`
	// Artifact is set on a component an artifact manifest named
	// (model.Dependency.Artifact): the manifest's source. Like a lock-only
	// package it names no consumer; the watch asks about it, and a hit
	// starts the targeted run that writes the pin.
	Artifact string `json:"artifact,omitempty"`
}

// NewIndex returns an empty index.
func NewIndex() *Index {
	return &Index{Consumers: map[string][]string{}, Repositories: map[string]time.Time{}, Dependencies: map[string][]Dependency{}}
}

// LoadIndex reads an index file; a missing file is an empty index.
func LoadIndex(path string) (*Index, error) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return NewIndex(), nil
	}
	if err != nil {
		return nil, err
	}
	idx := NewIndex()
	if err := json.Unmarshal(raw, idx); err != nil {
		return nil, err
	}
	if idx.Dependencies == nil {
		idx.Dependencies = map[string][]Dependency{}
	}
	return idx, nil
}

// LoadIndexes reads every index the patterns name - each a path or a
// filepath.Match pattern, a missing path an empty index - and merges them.
// The partitions of a runner each write their own index; a shared file
// they all wrote would carry whichever partition finished last (measured
// 2026-09-14: the control repository fell out of the watch's index every
// hour). Merged, each repository comes from the index that recorded it
// most recently.
func LoadIndexes(patterns ...string) (*Index, error) {
	merged := NewIndex()
	for _, pattern := range patterns {
		paths := []string{pattern}
		if strings.ContainsAny(pattern, "*?[") {
			var err error
			if paths, err = filepath.Glob(pattern); err != nil {
				return nil, fmt.Errorf("index %s: %w", pattern, err)
			}
		}
		for _, path := range paths {
			idx, err := LoadIndex(path)
			if err != nil {
				return nil, fmt.Errorf("index %s: %w", path, err)
			}
			merged.Merge(idx)
		}
	}
	return merged, nil
}

// IsPattern reports whether an --index value names several indexes to
// read rather than one file to write.
func IsPattern(value string) bool {
	return strings.ContainsAny(value, "*?[,")
}

// Merge takes every repository y recorded later than x did - or that x
// does not know - with its dependencies and its consumer entries.
func (x *Index) Merge(y *Index) {
	for repo, at := range y.Repositories {
		if known, ok := x.Repositories[repo]; ok && !at.After(known) {
			continue
		}
		x.forget(repo)
		x.Repositories[repo] = at
		if deps, ok := y.Dependencies[repo]; ok {
			x.Dependencies[repo] = slices.Clone(deps)
		}
		for k, repos := range y.Consumers {
			if contains(repos, repo) && !contains(x.Consumers[k], repo) {
				x.Consumers[k] = append(x.Consumers[k], repo)
			}
		}
		if at.After(x.GeneratedAt) {
			x.GeneratedAt = at
		}
	}
}

// Save writes the index, sorted, so two saves of the same state are the
// same bytes.
func (x *Index) Save(path string) error {
	for k := range x.Consumers {
		sort.Strings(x.Consumers[k])
	}
	raw, err := json.MarshalIndent(x, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

// Key is the index key for a dependency.
func Key(d model.Dependency) string {
	name := d.PackageName
	if name == "" {
		name = d.DepName
	}
	return d.Datasource + "|" + name
}

// Record replaces what the index knows about one repository with the
// dependencies of its plan. Skipped dependencies count too: a dependency
// held by a rule is still a dependency, and a release of it is still
// something that repository would want to hear about.
func (x *Index) Record(repo string, plan *model.Plan, now time.Time) {
	x.forget(repo)
	var deps []Dependency
	seen := map[Dependency]bool{}
	for _, d := range plan.Deps {
		if d.Datasource == "" || (d.PackageName == "" && d.DepName == "") {
			continue
		}
		k := Key(d)
		if d.Artifact == nil && !contains(x.Consumers[k], repo) {
			x.Consumers[k] = append(x.Consumers[k], repo)
		}
		_, name, _ := strings.Cut(k, "|")
		version := d.LockedVersion
		if version == "" {
			version = d.CurrentValue
		}
		e := Dependency{Datasource: d.Datasource, PackageName: name, Version: version, Versioning: d.Versioning, File: d.File, OSVEcosystem: d.OSVEcosystem}
		if d.Artifact != nil {
			e.Artifact = d.Artifact.Source
		}
		if d.AdvisoryCoverage != nil {
			e.Withdrawal = d.AdvisoryCoverage.Withdrawal
		}
		if d.OSVPackage != nil {
			e.OSVEcosystem, e.OSVName = d.OSVPackage.Ecosystem, d.OSVPackage.Name
		}
		if !seen[e] {
			seen[e] = true
			deps = append(deps, e)
		}
	}
	for _, l := range plan.LockedPackages {
		e := Dependency{Datasource: l.Datasource, PackageName: l.PackageName, Version: l.Version, Versioning: l.Versioning, File: l.Lock, Lock: l.Lock}
		if !seen[e] {
			seen[e] = true
			deps = append(deps, e)
		}
	}
	sort.Slice(deps, func(i, j int) bool {
		a, b := deps[i], deps[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.PackageName != b.PackageName {
			return a.PackageName < b.PackageName
		}
		return a.Version < b.Version
	})
	x.Dependencies[repo] = deps
	x.Repositories[repo] = now.UTC()
	x.GeneratedAt = now.UTC()
}

func (x *Index) forget(repo string) {
	delete(x.Dependencies, repo)
	for k, repos := range x.Consumers {
		kept := repos[:0]
		for _, r := range repos {
			if r != repo {
				kept = append(kept, r)
			}
		}
		if len(kept) == 0 {
			delete(x.Consumers, k)
		} else {
			x.Consumers[k] = kept
		}
	}
}

// ConsumersOf returns the repositories that depend on a released project,
// named by its project path as the release trigger names it -
// "devops/ci-cd-components/lint-tools". The match is by what the estate's
// managers extract for that project: the path itself (component includes,
// gitlab-tags), a registry image ending in the path or in the path plus
// one more segment (docker: a project publishes ".../commerce" as well as
// ".../commerce/sources", ".../commerce/ci" - GitLab's nested repositories,
// which only that project can own), or a composite "path:vendor/name"
// (the custom composer manager). Any datasource counts.
func (x *Index) ConsumersOf(projectPath string) []string {
	seen := map[string]bool{}
	var out []string
	for k, repos := range x.Consumers {
		if !RefersTo(k, projectPath) {
			continue
		}
		for _, r := range repos {
			if !seen[r] {
				seen[r] = true
				out = append(out, r)
			}
		}
	}
	sort.Strings(out)
	return out
}

// FloatingMajor reports whether repo refers to the released project only
// by a floating major that already admits the release: every entry the
// index records for it is a GitLab release or tag (a CI/CD catalog
// component, an include) whose value is a bare major - "2" - equal to the
// major of version. GitLab resolves `component@2` to the newest 2.x on
// its own, so a 2.x release gives such a consumer nothing to change; the
// default configuration freezes those references, and a run against it
// ends "1 updates (1 held), 0 branches". Measured 2026-10-23: 155 of the
// 158 consumers of composed-default-pipelines, about fourteen minutes of
// fast lane per release, for nothing.
//
// It answers false whenever it cannot tell: an index without the
// repository's dependencies, an exact or unresolvable value, any other
// datasource (a docker tag "2" may be digest-pinned, and the digest moves),
// a version whose major is not a number, a release of a newer major - the
// major update is news. The major it returns is the one it matched.
func (x *Index) FloatingMajor(repo, projectPath, version string) (string, bool) {
	major, ok := majorOf(version)
	if !ok {
		return "", false
	}
	deps, ok := x.Dependencies[repo]
	if !ok {
		return "", false
	}
	found := false
	for _, d := range deps {
		if d.Lock != "" || d.Artifact != "" || !RefersTo(d.Datasource+"|"+d.PackageName, projectPath) {
			continue
		}
		if !floatingDatasources[d.Datasource] || d.Version != major {
			return "", false
		}
		found = true
	}
	return major, found
}

// floatingDatasources are those whose bare-major value GitLab itself
// resolves to the newest release of that major: catalog components and
// project includes, looked up through gitlab-releases or gitlab-tags.
var floatingDatasources = map[string]bool{"gitlab-releases": true, "gitlab-tags": true}

// majorOf is the major of a released version, "v2.28.87" -> "2"; false when
// it is not a run of digits.
func majorOf(version string) (string, bool) {
	major, _, _ := strings.Cut(strings.TrimPrefix(version, "v"), ".")
	if major == "" || strings.Trim(major, "0123456789") != "" {
		return "", false
	}
	return major, true
}

// RefersTo reports whether an index key ("datasource|name") names the
// released project.
func RefersTo(key, projectPath string) bool {
	_, name, _ := strings.Cut(key, "|")
	if name == projectPath || strings.HasPrefix(name, projectPath+":") || strings.HasSuffix(name, "/"+projectPath) {
		return true
	}
	// A nested registry repository: "<registry>/<project path>/<name>",
	// one segment and no more - measured 2026-09-16, the release of
	// ai-ready-platform/platform/commerce found no consumer although
	// gitops-repo pins ".../commerce/sources", and the tenants waited for
	// the hourly wave instead of the fast lane.
	i := strings.LastIndex(name, "/"+projectPath+"/")
	return i >= 0 && !strings.Contains(name[i+len(projectPath)+2:], "/")
}

func contains(ss []string, s string) bool {
	for _, x := range ss {
		if x == s {
			return true
		}
	}
	return false
}
