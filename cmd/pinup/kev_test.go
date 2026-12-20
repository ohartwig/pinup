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

	"github.com/ohartwig/pinup/kev"
	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/osv"
	"github.com/ohartwig/pinup/planner"
)

// cannedCatalog answers Load from a table; Err makes it fail.
type cannedCatalog struct {
	Cat   kev.Catalog
	Err   error
	Loads int
}

func (c *cannedCatalog) Load(context.Context, time.Time) (kev.Catalog, []string, error) {
	c.Loads++
	return c.Cat, nil, c.Err
}

var log4shell = kev.Catalog{"CVE-2021-44228": {CVE: "CVE-2021-44228", DateAdded: "2021-12-10", DueDate: "2021-12-24", Ransomware: "Known"}}

func TestMarkExploited(t *testing.T) {
	now := time.Date(2026, 10, 4, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name      string
		deps      []model.Dependency
		lock      []model.Advisory
		err       error
		loads     int
		marked    []string // advisory ids carrying a mark, deps then lock
		warnsWith string
	}{
		{"no advisory: the feed is not read", []model.Dependency{{DepName: "a"}}, nil, nil, 0, nil, ""},
		{"an alias matches", []model.Dependency{{DepName: "log4j", Advisories: []model.Advisory{{ID: "GHSA-jfh8-c2jp-5v3q", Aliases: []string{"CVE-2021-44228"}}}}}, nil, nil, 1, []string{"GHSA-jfh8-c2jp-5v3q"}, ""},
		{"not listed: no mark", []model.Dependency{{DepName: "b", Advisories: []model.Advisory{{ID: "GHSA-x", Aliases: []string{"CVE-2026-93748"}}}}}, nil, nil, 1, nil, ""},
		{"a withdrawal is no advisory to mark", []model.Dependency{{DepName: "c", Advisories: []model.Advisory{{ID: "CVE-2021-44228", Withdrawn: true}}}}, nil, nil, 1, nil, ""},
		{"a transitive package is marked too", []model.Dependency{{DepName: "d"}}, []model.Advisory{{ID: "CVE-2021-44228", Package: "log4j"}}, nil, 1, []string{"CVE-2021-44228"}, ""},
		{"an unreadable catalog is a warning", []model.Dependency{{DepName: "e", Advisories: []model.Advisory{{ID: "CVE-2021-44228"}}}}, nil, errors.New("503"), 1, nil, "without the KEV priority"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cat := &cannedCatalog{Cat: log4shell, Err: tc.err}
			transitive := map[string][]model.Advisory{}
			if tc.lock != nil {
				transitive["maven|pom.lock"] = tc.lock
			}
			warns := markExploited(t.Context(), cat, now, tc.deps, transitive)
			if cat.Loads != tc.loads {
				t.Errorf("catalog read %d times, want %d", cat.Loads, tc.loads)
			}
			var marked []string
			for _, d := range tc.deps {
				for _, a := range d.Advisories {
					if a.Exploited != nil {
						marked = append(marked, a.ID)
					}
				}
			}
			for _, a := range transitive["maven|pom.lock"] {
				if a.Exploited != nil {
					marked = append(marked, a.ID)
				}
			}
			if !slices.Equal(marked, tc.marked) {
				t.Errorf("marked %v, want %v", marked, tc.marked)
			}
			if got := len(warns) > 0 && strings.Contains(warns[0].Msg, tc.warnsWith); (tc.warnsWith != "") != got {
				t.Errorf("warnings %+v", warns)
			}
		})
	}
	if warns := markExploited(t.Context(), nil, now, []model.Dependency{{Advisories: []model.Advisory{{ID: "CVE-2021-44228"}}}}, nil); warns != nil {
		t.Errorf("no catalog configured: %v", warns)
	}
}

// End to end: the same vulnerable dependency, its fix a major one day old,
// under a configuration whose vulnerabilityAlerts keep a three-day soak.
// Listed in KEV, the fix opens now, first, labelled security:kev; not
// listed, the soak holds it and the routine update leads.
func TestAnExploitedFixOpensFirstWithoutTheSoak(t *testing.T) {
	for _, tc := range []struct {
		name    string
		catalog kev.Catalog
		kev     bool
	}{
		{"listed in KEV", kev.Catalog{"CVE-2026-0001": {CVE: "CVE-2026-0001", DateAdded: "2026-08-01", DueDate: "2026-08-22"}}, true},
		{"not listed", kev.Catalog{"CVE-1999-0001": {CVE: "CVE-1999-0001"}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			os.WriteFile(root+"/composer.json", []byte(`{"name":"acme/site","require":{"aaa/routine":"1.0.0","zzz/vuln":"2.0.0"}}`), 0o644)
			os.WriteFile(root+"/renovate.json", []byte(`{"extends": ["local>devops/renovate-runner"], "osvVulnerabilityAlerts": true,
				"vulnerabilityAlerts": {"enabled": true, "labels": ["security"], "schedule": ["at any time"], "minimumReleaseAge": "3 days"}}`), 0o644)
			at := time.Date(2026, 8, 2, 12, 0, 0, 0, time.UTC)
			opts := treeOptions(t, root, "development/moselwal/site", at)
			opts.Datasources["packagist"] = cannedDS{name: "packagist", scheme: "composer", releases: map[string][]string{
				"aaa/routine": {"1.0.0", "1.0.1"}, "zzz/vuln": {"2.0.0", "3.0.0"},
			}}
			opts.Advisories = &askedAdvisories{answers: map[string][]osv.Advisory{
				"zzz/vuln": {{ID: "GHSA-test-kev0-0001", Aliases: []string{"CVE-2026-0001"}, Fixed: "3.0.0"}},
			}}
			opts.Exploited = &cannedCatalog{Cat: tc.catalog}
			plan, err := whatif(context.Background(), opts)
			if err != nil {
				t.Fatal(err)
			}
			var fix *model.Branch
			at0 := -1
			for i := range plan.Branches {
				if strings.Contains(plan.Branches[i].Name, "zzz") {
					fix, at0 = &plan.Branches[i], i
				}
			}
			if fix == nil {
				t.Fatalf("no fix branch: %+v", plan.Branches)
			}
			if held := fix.SuppressedBy != ""; held == tc.kev {
				t.Errorf("fix held by %q; kev %t", fix.SuppressedBy, tc.kev)
			}
			if !tc.kev && fix.SuppressedBy != model.BlockMinimumReleaseAge {
				t.Errorf("without KEV the soak should hold it, held by %q", fix.SuppressedBy)
			}
			if got := slices.Contains(fix.Labels, kevLabel); got != tc.kev {
				t.Errorf("labels %v", fix.Labels)
			}
			if first := at0 == 0; first != tc.kev {
				t.Errorf("fix at position %d of %d; kev %t", at0, len(plan.Branches), tc.kev)
			}
		})
	}
}

// A major security fix is never merged on its own, even when
// vulnerabilityAlerts.automerge is true and the CVE is in KEV; a minor one
// keeps the configured automerge. Decided 2026-10-04 (I-055, I-237).
// vulnerabilityAlerts.automergeMajor: true lets the major keep it too
// (2026-12-10); false, or a major fix with automerge off, arms nothing.
func TestAMajorSecurityFixIsNeverAutomerged(t *testing.T) {
	inKEV := kev.Catalog{"CVE-2026-0001": {CVE: "CVE-2026-0001"}}
	for _, tc := range []struct {
		name      string
		fixed     string
		catalog   kev.Catalog
		va        string
		automerge bool
	}{
		{"major, in KEV", "3.0.0", inKEV, `"automerge": true`, false},
		{"major, not in KEV", "3.0.0", kev.Catalog{}, `"automerge": true`, false},
		{"minor, in KEV", "2.1.0", inKEV, `"automerge": true`, true},
		{"minor, not in KEV", "2.1.0", kev.Catalog{}, `"automerge": true`, true},
		{"major, in KEV, automergeMajor", "3.0.0", inKEV, `"automerge": true, "automergeMajor": true`, true},
		{"major, not in KEV, automergeMajor", "3.0.0", kev.Catalog{}, `"automerge": true, "automergeMajor": true`, true},
		{"major, automergeMajor false", "3.0.0", kev.Catalog{}, `"automerge": true, "automergeMajor": false`, false},
		{"major, automergeMajor without automerge", "3.0.0", kev.Catalog{}, `"automerge": false, "automergeMajor": true`, false},
		{"minor, automergeMajor", "2.1.0", kev.Catalog{}, `"automerge": true, "automergeMajor": true`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			os.WriteFile(root+"/composer.json", []byte(`{"name":"acme/site","require":{"zzz/vuln":"2.0.0"}}`), 0o644)
			os.WriteFile(root+"/renovate.json", []byte(`{"extends": ["local>devops/renovate-runner"], "osvVulnerabilityAlerts": true,
				"vulnerabilityAlerts": {"enabled": true, `+tc.va+`, "schedule": ["at any time"], "minimumReleaseAge": null}}`), 0o644)
			at := time.Date(2026, 8, 2, 12, 0, 0, 0, time.UTC)
			opts := treeOptions(t, root, "development/moselwal/site", at)
			opts.Datasources["packagist"] = cannedDS{name: "packagist", scheme: "composer", releases: map[string][]string{
				"zzz/vuln": {"2.0.0", tc.fixed},
			}}
			opts.Advisories = &askedAdvisories{answers: map[string][]osv.Advisory{
				"zzz/vuln": {{ID: "GHSA-test-kev0-0001", Aliases: []string{"CVE-2026-0001"}, Fixed: tc.fixed}},
			}}
			opts.Exploited = &cannedCatalog{Cat: tc.catalog}
			plan, err := whatif(context.Background(), opts)
			if err != nil {
				t.Fatal(err)
			}
			var fix *model.Branch
			for i := range plan.Branches {
				if strings.Contains(plan.Branches[i].Name, "zzz") {
					fix = &plan.Branches[i]
				}
			}
			if fix == nil {
				t.Fatalf("no fix branch: %+v", plan.Branches)
			}
			if fix.SuppressedBy != "" {
				t.Fatalf("fix held by %q", fix.SuppressedBy)
			}
			if fix.Automerge != tc.automerge {
				t.Errorf("automerge %t, want %t", fix.Automerge, tc.automerge)
			}
		})
	}
}

// Both security paths - the vulnerabilityAlerts overlay and the bump that
// moves a transitive package - read automergeMajor from the
// vulnerabilityAlerts object, and the evidence names the key either way.
func TestHoldMajorSecurityFixReadsAutomergeMajor(t *testing.T) {
	for _, tc := range []struct {
		name      string
		overlay   func(map[string]any) map[string]any
		va        map[string]any
		typ       model.UpdateType
		automerge bool
		note      string
	}{
		{"overlay, default", func(c map[string]any) map[string]any { return planner.OverlayKey(c, "vulnerabilityAlerts") },
			map[string]any{"automerge": true}, model.UpdateMajor, false, "not armed"},
		{"overlay, automergeMajor", func(c map[string]any) map[string]any { return planner.OverlayKey(c, "vulnerabilityAlerts") },
			map[string]any{"automerge": true, "automergeMajor": true}, model.UpdateMajor, true, "armed: vulnerabilityAlerts.automergeMajor"},
		{"transitive, default", transitiveSecurityOverlay,
			map[string]any{"automerge": true}, model.UpdateMajor, false, "not armed"},
		{"transitive, automergeMajor", transitiveSecurityOverlay,
			map[string]any{"automerge": true, "automergeMajor": true}, model.UpdateMajor, true, "armed: vulnerabilityAlerts.automergeMajor"},
		{"minor is left alone", transitiveSecurityOverlay,
			map[string]any{"automerge": true}, model.UpdateMinor, true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := tc.overlay(map[string]any{"automerge": false, "vulnerabilityAlerts": tc.va})
			u := model.Update{Type: tc.typ}
			holdMajorSecurityFix(cfg, &u)
			if got, _ := cfg["automerge"].(bool); got != tc.automerge {
				t.Errorf("automerge %t, want %t", got, tc.automerge)
			}
			if tc.note == "" {
				if len(u.Evidence) != 0 {
					t.Errorf("evidence %+v on an update the rule does not touch", u.Evidence)
				}
				return
			}
			if len(u.Evidence) != 1 || !strings.HasPrefix(u.Evidence[0].Note, tc.note) {
				t.Errorf("evidence %+v, want a note starting %q", u.Evidence, tc.note)
			}
		})
	}
}

// vulnerabilityAlerts.automergeMajorDelay holds the merge of an automerging
// major security fix for that long after its request opens, KEV included;
// a minor or patch fix keeps merging at once, and a delay that is not an
// age arms nothing. Owner decision 2026-12-20 (I-055): majors wait two
// hours, everything else as before.
func TestAMajorSecurityFixWaitsForItsMergeDelay(t *testing.T) {
	inKEV := kev.Catalog{"CVE-2026-0001": {CVE: "CVE-2026-0001"}}
	const withDelay = `"automerge": true, "automergeMajor": true, "automergeMajorDelay": "2 hours"`
	for _, tc := range []struct {
		name      string
		fixed     string
		catalog   kev.Catalog
		va        string
		automerge bool
		delay     string
	}{
		{"major", "3.0.0", kev.Catalog{}, withDelay, true, "2 hours"},
		{"major, in KEV", "3.0.0", inKEV, withDelay, true, "2 hours"},
		{"minor", "2.1.0", kev.Catalog{}, withDelay, true, ""},
		{"patch, in KEV", "2.0.1", inKEV, withDelay, true, ""},
		{"major, no delay set", "3.0.0", kev.Catalog{}, `"automerge": true, "automergeMajor": true`, true, ""},
		{"major, delay 0", "3.0.0", kev.Catalog{}, `"automerge": true, "automergeMajor": true, "automergeMajorDelay": "0"`, true, ""},
		{"major, delay without automergeMajor", "3.0.0", kev.Catalog{}, `"automerge": true, "automergeMajorDelay": "2 hours"`, false, ""},
		{"major, delay that is not an age", "3.0.0", kev.Catalog{}, `"automerge": true, "automergeMajor": true, "automergeMajorDelay": "soon"`, false, ""},
		{"major, delay that is a number", "3.0.0", kev.Catalog{}, `"automerge": true, "automergeMajor": true, "automergeMajorDelay": 2`, false, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			os.WriteFile(root+"/composer.json", []byte(`{"name":"acme/site","require":{"zzz/vuln":"2.0.0"}}`), 0o644)
			os.WriteFile(root+"/renovate.json", []byte(`{"extends": ["local>devops/renovate-runner"], "osvVulnerabilityAlerts": true,
				"vulnerabilityAlerts": {"enabled": true, `+tc.va+`, "schedule": ["at any time"], "minimumReleaseAge": null}}`), 0o644)
			at := time.Date(2026, 8, 2, 12, 0, 0, 0, time.UTC)
			opts := treeOptions(t, root, "development/moselwal/site", at)
			opts.Datasources["packagist"] = cannedDS{name: "packagist", scheme: "composer", releases: map[string][]string{
				"zzz/vuln": {"2.0.0", tc.fixed},
			}}
			opts.Advisories = &askedAdvisories{answers: map[string][]osv.Advisory{
				"zzz/vuln": {{ID: "GHSA-test-kev0-0001", Aliases: []string{"CVE-2026-0001"}, Fixed: tc.fixed}},
			}}
			opts.Exploited = &cannedCatalog{Cat: tc.catalog}
			plan, err := whatif(context.Background(), opts)
			if err != nil {
				t.Fatal(err)
			}
			var fix *model.Branch
			for i := range plan.Branches {
				if strings.Contains(plan.Branches[i].Name, "zzz") {
					fix = &plan.Branches[i]
				}
			}
			if fix == nil {
				t.Fatalf("no fix branch: %+v", plan.Branches)
			}
			if fix.SuppressedBy != "" {
				t.Fatalf("fix held by %q; the delay holds the merge, never the request", fix.SuppressedBy)
			}
			if fix.Automerge != tc.automerge || fix.MergeDelay != tc.delay {
				t.Errorf("automerge %t, delay %q; want %t, %q", fix.Automerge, fix.MergeDelay, tc.automerge, tc.delay)
			}
		})
	}
}

// The evidence names the delay where one applies and the reason where a
// delay nobody can read kept the fix unarmed.
func TestHoldMajorSecurityFixNamesTheDelay(t *testing.T) {
	for _, tc := range []struct {
		name      string
		delay     any
		automerge bool
		note      string
	}{
		{"two hours", "2 hours", true, "no sooner than 2 hours after its merge request opens"},
		{"not an age", "soon", false, "not armed: vulnerabilityAlerts.automergeMajorDelay does not parse"},
		{"not a string", 2.0, false, "not armed: vulnerabilityAlerts.automergeMajorDelay is 2"},
		{"null", nil, true, "armed: vulnerabilityAlerts.automergeMajor lets a major security fix merge on a green pipeline"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := planner.OverlayKey(map[string]any{"automerge": false, "vulnerabilityAlerts": map[string]any{
				"automerge": true, "automergeMajor": true, "automergeMajorDelay": tc.delay}}, "vulnerabilityAlerts")
			u := model.Update{Type: model.UpdateMajor, SecurityFix: true}
			holdMajorSecurityFix(cfg, &u)
			if got, _ := cfg["automerge"].(bool); got != tc.automerge {
				t.Errorf("automerge %t, want %t", got, tc.automerge)
			}
			if len(u.Evidence) != 1 || !strings.Contains(u.Evidence[0].Note, tc.note) {
				t.Errorf("evidence %+v, want a note containing %q", u.Evidence, tc.note)
			}
			want := ""
			if tc.automerge && tc.delay != nil {
				want = "2 hours"
			}
			if got := majorSecurityMergeDelay(cfg, u); got != want {
				t.Errorf("delay %q, want %q", got, want)
			}
		})
	}
}
