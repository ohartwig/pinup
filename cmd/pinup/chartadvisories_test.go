// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ohartwig/pinup/lookup"
	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/repoadv"
)

// chartRepos answers repository advisories from memory and records which
// repositories were asked; a repository in fail answers its error.
type chartRepos struct {
	advisories map[string][]repoadv.Advisory
	fail       map[string]error
	asked      []string
}

func (c *chartRepos) ForRepository(_ context.Context, repo string) ([]repoadv.Advisory, error) {
	c.asked = append(c.asked, repo)
	if err := c.fail[repo]; err != nil {
		return nil, err
	}
	return c.advisories[repo], nil
}

// lokiAdvisory is GHSA-jmcf-mrh6-hp33 as grafana-community/helm-charts
// published it on 2026-12-10: both package-name forms, < 22.0.0, patched
// 22.0.0.
func lokiAdvisory() repoadv.Advisory {
	return repoadv.Advisory{
		ID: "GHSA-jmcf-mrh6-hp33", Severity: "MEDIUM", Summary: "Loki chart gateway exposes Loki operational endpoints",
		URL:        "https://github.com/grafana-community/helm-charts/security/advisories/GHSA-jmcf-mrh6-hp33",
		Repository: "grafana-community/helm-charts", Published: time.Date(2026, 12, 10, 13, 17, 10, 0, time.UTC),
		Vulnerabilities: []repoadv.Vulnerability{
			{Ecosystem: "helm", Package: "ghcr.io/grafana-community/helm-charts/loki", Range: "< 22.0.0", Patched: "22.0.0"},
			{Ecosystem: "helm", Package: "grafana-community.github.io/helm-charts/loki", Range: "< 22.0.0", Patched: "22.0.0"},
		},
	}
}

func lokiReleases() *model.ReleaseSet {
	return &model.ReleaseSet{
		PackageName: "loki", Datasource: "helm", RegistryURL: "https://grafana-community.github.io/helm-charts",
		SourceURL:  "https://github.com/grafana/loki",
		SourceURLs: []string{"https://github.com/grafana/loki", "https://github.com/grafana-community/helm-charts/tree/main/charts/loki", "https://grafana.com/oss/loki/"},
		Releases:   []model.Release{{Version: "21.4.1"}, {Version: "22.0.0"}, {Version: "22.0.1"}},
	}
}

func TestChartAdvisories(t *testing.T) {
	const grafana = "grafana-community/helm-charts"
	helm := func(registry, chart, version string) model.Dependency {
		return model.Dependency{DepName: chart, PackageName: chart, Datasource: "helm", RegistryURLs: []string{registry}, CurrentValue: version, File: "charts/catalog.txt",
			AdvisoryCoverage: &model.DependencyCoverage{State: model.NotCovered, Reason: model.ReasonNoEcosystem}}
	}
	oci := model.Dependency{DepName: "loki", PackageName: "ghcr.io/grafana-community/helm-charts/loki", Datasource: "docker", CurrentValue: "21.4.1",
		AdvisoryRepositories: []string{grafana}, AdvisoryCoverage: &model.DependencyCoverage{State: model.NotCovered, Reason: model.ReasonNoEcosystem}}
	mapped := helm("https://grafana-community.github.io/helm-charts", "loki", "21.4.1")
	mapped.AdvisoryRepositories = []string{"someone/else"}
	unfixed := lokiAdvisory()
	unfixed.Vulnerabilities[1].Patched = ""
	on := map[string]any{"osvVulnerabilityAlerts": true}
	for _, tc := range []struct {
		name     string
		dep      model.Dependency
		cfg      map[string]any
		repos    *chartRepos
		rs       *model.ReleaseSet
		ids      []string
		bound    string
		asked    []string
		covered  bool
		warnings int
	}{
		{name: "the HTTP form, repository from the index", dep: helm("https://grafana-community.github.io/helm-charts/", "loki", "21.4.1"),
			ids: []string{"GHSA-jmcf-mrh6-hp33"}, bound: "22.0.0", asked: []string{"grafana/loki", grafana}, covered: true},
		{name: "the OCI form, an oci:// registry URL", dep: helm("oci://ghcr.io/grafana-community/helm-charts", "loki", "21.4.1"),
			ids: []string{"GHSA-jmcf-mrh6-hp33"}, bound: "22.0.0", asked: []string{"grafana/loki", grafana}, covered: true},
		{name: "the OCI form, a docker reference a rule maps", dep: oci, rs: &model.ReleaseSet{},
			ids: []string{"GHSA-jmcf-mrh6-hp33"}, bound: "22.0.0", asked: []string{grafana}, covered: true},
		{name: "at the patched version", dep: helm("https://grafana-community.github.io/helm-charts", "loki", "22.0.0"),
			asked: []string{"grafana/loki", grafana}, covered: true},
		{name: "another chart of the same repository", dep: helm("https://grafana-community.github.io/helm-charts", "loki-distributed", "0.80.0"),
			asked: []string{"grafana/loki", grafana}, covered: true},
		{name: "the same chart from a mirror", dep: helm("https://charts.example.org/mirror", "loki", "21.4.1"),
			asked: []string{"grafana/loki", grafana}, covered: true},
		{name: "a rule's repository replaces the index's", dep: mapped, asked: []string{"someone/else"}, covered: true},
		{name: "no fix named and none released yet", dep: helm("https://grafana-community.github.io/helm-charts", "loki", "21.4.1"),
			repos: &chartRepos{advisories: map[string][]repoadv.Advisory{grafana: {unfixed}}},
			rs:    &model.ReleaseSet{RegistryURL: "https://grafana-community.github.io/helm-charts", SourceURLs: []string{"https://github.com/" + grafana}, Releases: []model.Release{{Version: "21.4.1"}}},
			ids:   []string{"GHSA-jmcf-mrh6-hp33"}, asked: []string{grafana}, covered: true},
		{name: "the repository cannot be read", dep: helm("https://grafana-community.github.io/helm-charts", "loki", "21.4.1"),
			repos: &chartRepos{fail: map[string]error{grafana: errors.New("github advisories: grafana-community/helm-charts: GitHub rate limit exhausted (403)")}},
			rs:    &model.ReleaseSet{RegistryURL: "https://grafana-community.github.io/helm-charts", SourceURLs: []string{"https://github.com/" + grafana}},
			asked: []string{grafana}, warnings: 1},
		{name: "a datasource other than helm, no rule", dep: model.Dependency{DepName: "loki", PackageName: "ghcr.io/grafana-community/helm-charts/loki", Datasource: "docker", CurrentValue: "21.4.1"}},
		{name: "advisories off", dep: helm("https://grafana-community.github.io/helm-charts", "loki", "21.4.1"), cfg: map[string]any{}},
		{name: "vulnerabilityAlerts disabled", dep: helm("https://grafana-community.github.io/helm-charts", "loki", "21.4.1"),
			cfg: map[string]any{"osvVulnerabilityAlerts": true, "vulnerabilityAlerts": map[string]any{"enabled": false}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repos := tc.repos
			if repos == nil {
				repos = &chartRepos{advisories: map[string][]repoadv.Advisory{grafana: {lokiAdvisory()}}}
			}
			rs := tc.rs
			if rs == nil {
				rs = lokiReleases()
			}
			cfg := tc.cfg
			if cfg == nil {
				cfg = on
			}
			deps := []model.Dependency{tc.dep}
			coverage := &model.AdvisoryCoverage{NotCovered: map[string]int{deps[0].Datasource: 1}, Reasons: map[string]int{model.ReasonNoEcosystem: 1}}
			warns := checkChartAdvisories(t.Context(), repos, cfg, deps, coverage, semverDefault, func(model.Dependency) *model.ReleaseSet { return rs })
			d := deps[0]
			var ids []string
			for _, a := range d.Advisories {
				ids = append(ids, a.ID)
				if a.URL == "" || a.Severity == "" {
					t.Errorf("advisory %+v carries no page or severity for the merge request", a)
				}
			}
			if !slices.Equal(ids, tc.ids) || d.VulnerabilityBound != tc.bound {
				t.Errorf("advisories %v bound %q, want %v bound %q", ids, d.VulnerabilityBound, tc.ids, tc.bound)
			}
			if !slices.Equal(repos.asked, tc.asked) {
				t.Errorf("asked %v, want %v", repos.asked, tc.asked)
			}
			covered := d.AdvisoryCoverage != nil && d.AdvisoryCoverage.State == model.CoveredByAdvisories && slices.Contains(d.AdvisoryCoverage.Sources, sourceGitHubAdvisories)
			if covered != tc.covered {
				t.Errorf("coverage %+v, want covered %v", d.AdvisoryCoverage, tc.covered)
			}
			if len(warns) != tc.warnings {
				t.Errorf("warnings %+v, want %d", warns, tc.warnings)
			}
		})
	}
}

func TestAdvisoryRepositoryRuleValue(t *testing.T) {
	for _, tc := range []struct {
		in   any
		want []string
	}{
		{"grafana-community/helm-charts", []string{"grafana-community/helm-charts"}},
		{[]any{"falcosecurity/charts", "falcosecurity/falco", "falcosecurity/charts"}, []string{"falcosecurity/charts", "falcosecurity/falco"}},
		{"", nil},
		{map[string]any{"repo": "x/y"}, nil},
		{nil, nil},
	} {
		if got := advisoryRepositories(tc.in); !slices.Equal(got, tc.want) {
			t.Errorf("advisoryRepositories(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

// lokiDS is the helm datasource for the end-to-end case: the chart's index
// as grafana-community serves it, two weeks before the run.
type lokiDS struct{}

func (lokiDS) Name() string              { return "helm" }
func (lokiDS) DefaultVersioning() string { return "semver" }
func (lokiDS) Releases(context.Context, lookup.Ref) (*model.ReleaseSet, error) {
	rs := lokiReleases()
	for i := range rs.Releases {
		rs.Releases[i].Timestamp = chartNow.Add(-time.Hour)
	}
	return rs, nil
}

var chartNow = time.Date(2026, 12, 10, 15, 0, 0, 0, time.UTC)

// End to end, as devops/ci-mirrors' catalog pins a chart: with the
// vendor's repository advisory, loki 21.4.1 -> 22.0.0 is a security fix -
// not held by the release age the hour-old release is inside, labelled
// security, the advisory linked. With the repository unreadable it is the
// routine update the release age holds, and the plan says why.
func TestChartGetsItsSecurityFixFromTheVendorsRepositoryAdvisory(t *testing.T) {
	for _, tc := range []struct {
		name     string
		repos    *chartRepos
		security bool
	}{
		{"advisory published", &chartRepos{advisories: map[string][]repoadv.Advisory{"grafana-community/helm-charts": {lokiAdvisory()}}}, true},
		{"github down", &chartRepos{fail: map[string]error{"grafana-community/helm-charts": errors.New("github advisories: unexpected status 502"), "grafana/loki": errors.New("github advisories: unexpected status 502")}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			os.MkdirAll(root+"/charts", 0o755)
			os.WriteFile(root+"/charts/catalog.txt", []byte("# renovate: datasource=helm depName=loki registryUrl=https://grafana-community.github.io/helm-charts\n"+
				"https://grafana-community.github.io/helm-charts loki 21.4.1\n"), 0o644)
			os.WriteFile(root+"/renovate.json", []byte(`{
				"minimumReleaseAge": "3 days",
				"osvVulnerabilityAlerts": true,
				"vulnerabilityAlerts": {"enabled": true, "labels": ["security"], "schedule": ["at any time"], "minimumReleaseAge": null, "automerge": true},
				"customManagers": [{"customType": "regex", "managerFilePatterns": ["/(^|/)charts/catalog\\.txt$/"],
					"matchStrings": ["# renovate: datasource=(?<datasource>[a-z-]+) depName=(?<depName>\\S+) registryUrl=(?<registryUrl>\\S+)\\n\\S+ \\S+ (?<currentValue>\\S+)"]}]
			}`), 0o644)
			opts := treeOptions(t, root, "devops/ci-mirrors", chartNow)
			opts.Datasources["helm"] = lokiDS{}
			opts.Advisories = &askedAdvisories{}
			opts.ChartAdvisories = tc.repos
			plan, err := whatif(t.Context(), opts)
			if err != nil {
				t.Fatal(err)
			}
			var u *model.Update
			for i := range plan.Updates {
				if plan.Updates[i].Dep.DepName == "loki" {
					u = &plan.Updates[i]
				}
			}
			if u == nil {
				t.Fatalf("no update for loki: %+v", plan.Updates)
			}
			if tc.security {
				if u.NewValue != "22.0.0" || !u.SecurityFix || u.Blocked() {
					t.Fatalf("update to %s, security %t, blocks %+v; want 22.0.0, a security fix, not held", u.NewValue, u.SecurityFix, u.Blocks)
				}
				if got := model.LinkedAdvisories(u.Dep.Advisories); !strings.Contains(got, "[GHSA-jmcf-mrh6-hp33](https://github.com/grafana-community/helm-charts/security/advisories/GHSA-jmcf-mrh6-hp33) (MEDIUM)") {
					t.Errorf("the merge request's evidence is %q", got)
				}
				labelled := false
				for _, b := range plan.Branches {
					labelled = labelled || (slices.Contains(b.UpdateKeys, u.Key()) && slices.Contains(b.Labels, "security") && strings.HasSuffix(b.Title, "[security]"))
				}
				if !labelled {
					t.Errorf("the branch is not titled and labelled security: %+v", plan.Branches)
				}
				return
			}
			if u.SecurityFix || !slices.ContainsFunc(u.Blocks, func(b model.Block) bool { return b.Reason == model.BlockMinimumReleaseAge }) {
				t.Errorf("security %t, blocks %+v; want the routine update held by the release age", u.SecurityFix, u.Blocks)
			}
			warned := false
			for _, w := range plan.Warnings {
				warned = warned || strings.Contains(w.Msg, "planned without that repository's advisories")
			}
			if !warned {
				t.Errorf("no warning for the unreachable repository: %+v", plan.Warnings)
			}
		})
	}
}
