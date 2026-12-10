// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/repoadv"
	"github.com/ohartwig/pinup/wire"
)

// sourceGitHubAdvisories names a dependency's coverage record for a
// GitHub repository's own security advisories.
const sourceGitHubAdvisories = "github-advisories"

// chartAdvisoryReader is the part of repoadv.Client the lookup uses.
type chartAdvisoryReader interface {
	ForRepository(ctx context.Context, repo string) ([]repoadv.Advisory, error)
}

// checkChartAdvisories asks the GitHub repositories that publish a chart's
// security advisories about the chart's current version. Neither OSV nor
// GitHub's global database has a Helm ecosystem, so checkAdvisories never
// asks about a chart; its vendor's repository advisories name it by where
// it is served - the HTTP repository or the OCI reference, plus the chart
// (repoadv's package comment has the measurement).
//
// The repositories are, in this order and never guessed:
//
//   - the ones a rule names (packageRules[].advisoryRepository), for any
//     datasource - an OCI chart pinned as a docker reference included;
//   - for a helm dependency without one, every github.com repository its
//     index names in the newest entry's sources and home.
//
// An advisory counts only when one of its packages is the dependency under
// the same name and its range covers the version in use. It is written on
// the dependency as checkAdvisories writes OSV's - its advisories and the
// highest fix as the vulnerability bound - so the planner takes the
// security fast path, KEV included by the advisory's CVE. An advisory
// without a fix is a finding without a branch. A repository that cannot be
// read is a warning, never a failed or held update.
func checkChartAdvisories(ctx context.Context, src chartAdvisoryReader, cfg map[string]any, deps []model.Dependency, coverage *model.AdvisoryCoverage, defaultVersioning func(string) string, releasesOf func(model.Dependency) *model.ReleaseSet) []model.Warning {
	if src == nil {
		return nil
	}
	if on, _ := cfg["osvVulnerabilityAlerts"].(bool); !on {
		return nil
	}
	if va, ok := cfg["vulnerabilityAlerts"].(map[string]any); ok {
		if enabled, ok := va["enabled"].(bool); ok && !enabled {
			return nil
		}
	}
	var warns []model.Warning
	seen := map[string]bool{}
	warn := func(d *model.Dependency, msg string) {
		if !seen[msg] {
			seen[msg] = true
			warns = append(warns, model.Warning{Stage: "lookup", File: d.File, Msg: msg})
		}
	}
	schemes := wire.Versionings()
	for i := range deps {
		d := &deps[i]
		if (d.SkipReason != "" && d.SkipReason != d.Disabled) || d.CurrentValue == "" {
			continue
		}
		rs := releasesOf(*d)
		repos, name := chartAdvisoryTarget(d, rs)
		if len(repos) == 0 || name == "" {
			continue
		}
		v, err := schemes.Get(cmp.Or(d.Versioning, defaultVersioning(d.Datasource)))
		if err != nil {
			continue
		}
		current := cmp.Or(d.LockedVersion, d.CurrentValue)
		if !v.IsVersion(current) {
			continue
		}
		var releases []string
		if rs != nil {
			for _, r := range rs.Releases {
				releases = append(releases, r.Version)
			}
		}
		var found []model.Advisory
		asked := false
		for _, repo := range repos {
			list, err := src.ForRepository(ctx, repo)
			if err != nil {
				warn(d, fmt.Sprintf("%s: %v; planned without that repository's advisories", d.DepName, err))
				continue
			}
			asked = true
			for _, a := range list {
				for _, vuln := range a.Vulnerabilities {
					if !vuln.Names(name) {
						continue
					}
					affected, err := vuln.Affects(current, v)
					if err != nil {
						warn(d, fmt.Sprintf("%s: %s (%s): %v; not applied", d.DepName, a.ID, repo, err))
						continue
					}
					if !affected {
						continue
					}
					found = append(found, model.Advisory{
						ID: a.ID, Aliases: a.Aliases(), Summary: a.Summary, Severity: a.Severity,
						Fixed: vuln.Fixed(current, v, releases), Published: a.Published, URL: a.URL,
					})
					break
				}
			}
		}
		if asked {
			coverUpstream(coverage, d, []string{sourceGitHubAdvisories})
		}
		bound := d.VulnerabilityBound
		for _, a := range found {
			if knownAdvisory(d.Advisories, a) {
				continue
			}
			d.Advisories = append(d.Advisories, a)
			if a.Fixed != "" && (bound == "" || !v.IsValid(bound) || v.Compare(a.Fixed, bound) > 0) {
				bound = a.Fixed
			}
		}
		d.VulnerabilityBound = bound
	}
	return warns
}

// chartAdvisoryTarget is where a dependency's advisories are asked and the
// package name they must carry. A rule's advisoryRepository wins; without
// one only a helm chart is asked, at the github.com repositories its index
// names. The name is the chart's repository and chart for helm - the OCI
// form where the registry URL is oci:// - and the package name itself for
// any other datasource, an OCI reference such as
// ghcr.io/grafana-community/helm-charts/loki.
func chartAdvisoryTarget(d *model.Dependency, rs *model.ReleaseSet) (repos []string, name string) {
	pkg := cmp.Or(d.PackageName, d.DepName)
	if d.Datasource == "helm" {
		registry := ""
		if len(d.RegistryURLs) > 0 {
			registry = d.RegistryURLs[0]
		}
		if rs != nil {
			registry = cmp.Or(registry, rs.RegistryURL)
		}
		if registry != "" {
			name = repoadv.ChartName(registry, pkg)
		}
	} else {
		name = repoadv.Normalize(pkg)
	}
	if len(d.AdvisoryRepositories) > 0 {
		return d.AdvisoryRepositories, name
	}
	if d.Datasource != "helm" || rs == nil || rs.Err != "" {
		return nil, name
	}
	for _, u := range append(slices.Clone(rs.SourceURLs), rs.SourceURL) {
		if r := repoadv.Repository(u); r != "" && !slices.ContainsFunc(repos, func(x string) bool { return strings.EqualFold(x, r) }) {
			repos = append(repos, r)
		}
	}
	return repos, name
}

// advisoryRepositories reads packageRules[].advisoryRepository: one
// "owner/repo" or a list of them. Anything else names none - the rule is
// reported by `pinup advise`, not guessed at here.
func advisoryRepositories(v any) []string {
	var out []string
	add := func(x any) {
		if s, ok := x.(string); ok {
			if s = strings.TrimSpace(s); s != "" && !slices.Contains(out, s) {
				out = append(out, s)
			}
		}
	}
	switch t := v.(type) {
	case string:
		add(t)
	case []any:
		for _, x := range t {
			add(x)
		}
	}
	return out
}
