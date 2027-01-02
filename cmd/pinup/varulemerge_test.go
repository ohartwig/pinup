// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/osv"
)

// End to end, the devops/rpm-packages php86 case: a rule groups a set of
// dependencies, turns automerge off, and turns the security automerge off
// with vulnerabilityAlerts: {automerge: false}. The rule's object merges
// into the one the configuration set, so the security fix keeps the
// labels, the schedule ("at any time") and the absent soak from there, and
// travels as every security fix does - its own vulnerability branch,
// titled [SECURITY], not the group's - only unarmed. Through 0.79.2 the
// rule's object replaced the configuration's: the fix lost the security
// label, fell back to the routine schedule and soak, and was held.
func TestARuleVulnerabilityAlertsKeepsTheInheritedKeys(t *testing.T) {
	for _, tc := range []struct {
		name      string
		va        string
		automerge bool
		grouped   bool // the rule names a group inside vulnerabilityAlerts
	}{
		{"automerge off", `{"automerge": false}`, false, false},
		{"group only", `{"groupName": "vuln group", "groupSlug": "vuln-group"}`, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			os.WriteFile(root+"/composer.json", []byte(`{"name":"acme/site","require":{"zzz/vuln":"2.0.0"}}`), 0o644)
			// 2026-08-02 is a Sunday: the routine schedule and soak hold
			// every update that does not take vulnerabilityAlerts'.
			os.WriteFile(root+"/renovate.json", []byte(`{"extends": ["local>devops/renovate-runner"], "osvVulnerabilityAlerts": true,
				"schedule": ["on monday"], "minimumReleaseAge": "3 days",
				"vulnerabilityAlerts": {"enabled": true, "labels": ["pinup", "security"], "schedule": ["at any time"], "minimumReleaseAge": null, "automerge": true},
				"packageRules": [{"matchPackageNames": ["zzz/vuln"], "groupName": "vuln extensions", "groupSlug": "vuln-extensions",
					"automerge": false, "vulnerabilityAlerts": `+tc.va+`}]}`), 0o644)
			at := time.Date(2026, 8, 2, 12, 0, 0, 0, time.UTC)
			opts := treeOptions(t, root, "development/moselwal/site", at)
			opts.Datasources["packagist"] = cannedDS{name: "packagist", scheme: "composer", releases: map[string][]string{
				"zzz/vuln": {"2.0.0", "2.1.0"},
			}}
			opts.Advisories = &askedAdvisories{answers: map[string][]osv.Advisory{
				"zzz/vuln": {{ID: "GHSA-test-vamr-0001", Aliases: []string{"CVE-2026-0002"}, Fixed: "2.1.0"}},
			}}
			plan, err := whatif(context.Background(), opts)
			if err != nil {
				t.Fatal(err)
			}
			security := map[string]bool{}
			for _, u := range plan.Updates {
				if u.SecurityFix {
					security[u.Key()] = true
				}
			}
			var fix *model.Branch
			for i := range plan.Branches {
				if slices.ContainsFunc(plan.Branches[i].UpdateKeys, func(k string) bool { return security[k] }) {
					fix = &plan.Branches[i]
				}
			}
			if fix == nil {
				t.Fatalf("no security fix branch: %+v", plan.Branches)
			}
			if fix.SuppressedBy != "" {
				t.Errorf("fix held by %q, want the inherited schedule and no soak", fix.SuppressedBy)
			}
			for _, l := range []string{"pinup", "security"} {
				if !slices.Contains(fix.Labels, l) {
					t.Errorf("labels %v, want %q inherited", fix.Labels, l)
				}
			}
			if fix.Automerge != tc.automerge {
				t.Errorf("automerge %t, want %t", fix.Automerge, tc.automerge)
			}
			if inGroup := strings.Contains(fix.Name, "vuln-group"); inGroup != tc.grouped {
				t.Errorf("branch %q: in the vulnerabilityAlerts group %t, want %t", fix.Name, inGroup, tc.grouped)
			}
			if strings.Contains(fix.Name, "vuln-extensions") {
				t.Errorf("branch %q: the fix joined the rule's routine group; vulnerabilityAlerts' groupName null takes it out", fix.Name)
			}
			// Titles are lower-cased: the suffix reads "[security]".
			if !strings.HasSuffix(fix.Title, " [security]") {
				t.Errorf("title %q, want the inherited [SECURITY] suffix", fix.Title)
			}
		})
	}
}
