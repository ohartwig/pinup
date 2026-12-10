// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"testing"

	"github.com/ohartwig/pinup/model"
)

// A security lock refresh names the packages it is for, each advisory with
// its own fix: "security fix" alone says nothing about a lock of 260.
func TestASecurityLockRefreshNamesItsPackages(t *testing.T) {
	u := model.Update{Type: model.UpdateLockFileMaintenance, SecurityFix: true, Dep: model.Dependency{Advisories: []model.Advisory{
		{ID: "GHSA-a", Package: "guzzlehttp/psr7", Installed: "2.6.0", Fixed: "2.6.3"},
		{ID: "GHSA-b", Package: "guzzlehttp/psr7", Installed: "2.6.0"},
		{ID: "CVE-2026-1", Package: "symfony/http-kernel", Installed: "7.3.1", Fixed: "7.3.2"},
	}}}
	want := "security fix: `guzzlehttp/psr7` 2.6.0 (GHSA-a fixed in 2.6.3, GHSA-b); `symfony/http-kernel` 7.3.1 (CVE-2026-1 fixed in 7.3.2)"
	if got := noteLinks(u); got != want {
		t.Errorf("noteLinks =\n%q\nwant\n%q", got, want)
	}
}

// A chart vendor's repository advisory is in no database a reader would
// look its id up in: the merge request links it, with its severity and fix.
// An OSV finding keeps the plain note.
func TestASecurityFixLinksARepositoryAdvisory(t *testing.T) {
	u := model.Update{Type: model.UpdateMajor, SecurityFix: true, Dep: model.Dependency{Advisories: []model.Advisory{
		{ID: "GHSA-jmcf-mrh6-hp33", Severity: "MEDIUM", Fixed: "22.0.0", URL: "https://github.com/grafana-community/helm-charts/security/advisories/GHSA-jmcf-mrh6-hp33"},
	}}}
	want := "security fix: [GHSA-jmcf-mrh6-hp33](https://github.com/grafana-community/helm-charts/security/advisories/GHSA-jmcf-mrh6-hp33) (MEDIUM) fixed in 22.0.0"
	if got := noteLinks(u); got != want {
		t.Errorf("noteLinks =\n%q\nwant\n%q", got, want)
	}
	u.Dep.Advisories = []model.Advisory{{ID: "GHSA-osv", Fixed: "1.0.1"}}
	if got := noteLinks(u); got != "security fix" {
		t.Errorf("an OSV finding: noteLinks = %q", got)
	}
}
