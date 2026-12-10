// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package repoadv

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ohartwig/pinup/fake/harness"
	"github.com/ohartwig/pinup/httpx"
	"github.com/ohartwig/pinup/semverx"
	"github.com/ohartwig/pinup/versioning"
)

// gh speaks GET /repos/{owner}/{repo}/security-advisories: cursor pages of
// one advisory each, linked by rel="next" as GitHub links them, and the
// statuses GitHub answers a missing repository and an exhausted limit with.
type gh struct {
	mu       sync.Mutex
	repos    map[string][]map[string]any
	status   map[string]int
	header   map[string]http.Header
	requests []string
}

func (g *gh) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.requests = append(g.requests, r.URL.RequestURI())
	repo, ok := strings.CutPrefix(r.URL.Path, "/repos/")
	repo, ok2 := strings.CutSuffix(repo, "/security-advisories")
	if !ok || !ok2 || r.URL.Query().Get("state") != "published" {
		http.Error(w, "not this endpoint", http.StatusBadRequest)
		return
	}
	if code := g.status[repo]; code != 0 {
		for k, v := range g.header[repo] {
			w.Header()[k] = v
		}
		w.WriteHeader(code)
		return
	}
	list, ok := g.repos[repo]
	if !ok {
		http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
		return
	}
	at := 0
	fmt.Sscanf(r.URL.Query().Get("after"), "%d", &at)
	end := min(at+1, len(list))
	if end < len(list) {
		w.Header().Set("Link", fmt.Sprintf(`<https://api.github.com/repos/%s/security-advisories?state=published&per_page=100&after=%d>; rel="next"`, repo, end))
	}
	_ = json.MarshalWrite(w, list[at:end])
}

func fixture(t *testing.T) (*Client, *gh) {
	t.Helper()
	srv := &gh{repos: map[string][]map[string]any{}, status: map[string]int{}, header: map[string]http.Header{}}
	rt := harness.NewRefusingTransport(t)
	rt.Handle("api.github.com", srv)
	return &Client{HTTP: httpx.New(httpx.Options{Transport: rt, Now: func() time.Time { return time.Unix(0, 0) }, Sleep: func(time.Duration) {}})}, srv
}

// grafana is the shape of GHSA-jmcf-mrh6-hp33 as GitHub served it on
// 2026-12-10, both package-name forms included.
func grafana(id, chart, below string) map[string]any {
	return map[string]any{
		"ghsa_id": id, "cve_id": nil, "summary": chart + " chart issue", "severity": "medium", "state": "published",
		"html_url":     "https://github.com/grafana-community/helm-charts/security/advisories/" + id,
		"published_at": "2026-12-10T13:17:10Z", "withdrawn_at": nil,
		"vulnerabilities": []map[string]any{
			{"package": map[string]any{"ecosystem": "helm", "name": "ghcr.io/grafana-community/helm-charts/" + chart}, "vulnerable_version_range": "< " + below, "patched_versions": below},
			{"package": map[string]any{"ecosystem": "helm", "name": "grafana-community.github.io/helm-charts/" + chart}, "vulnerable_version_range": "< " + below, "patched_versions": below},
		},
	}
}

func TestForRepositoryPagesAndKeepsWhatItNeeds(t *testing.T) {
	c, srv := fixture(t)
	withdrawn := grafana("GHSA-wwww-wwww-wwww", "tempo", "2.0.0")
	withdrawn["withdrawn_at"] = "2026-12-11T00:00:00Z"
	srv.repos["grafana-community/helm-charts"] = []map[string]any{
		grafana("GHSA-jmcf-mrh6-hp33", "loki", "22.0.0"), withdrawn, grafana("GHSA-w924-56xw-8jfv", "grafana", "15.0.0"),
	}
	got, err := c.ForRepository(t.Context(), "grafana-community/helm-charts")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "GHSA-jmcf-mrh6-hp33" || got[1].ID != "GHSA-w924-56xw-8jfv" {
		t.Fatalf("advisories = %+v, want the two published ones across three pages", got)
	}
	a := got[0]
	if a.Severity != "MEDIUM" || a.URL == "" || a.Repository != "grafana-community/helm-charts" || a.Published.IsZero() || len(a.Vulnerabilities) != 2 || a.Vulnerabilities[1].Range != "< 22.0.0" {
		t.Errorf("advisory = %+v", a)
	}
	// A second dependency naming the same repository reads no page again.
	n := len(srv.requests)
	if _, err := c.ForRepository(t.Context(), "Grafana-Community/helm-charts"); err != nil || len(srv.requests) != n {
		t.Errorf("second read: err %v, %d requests after %d", err, len(srv.requests), n)
	}
}

func TestForRepositoryFailures(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		header http.Header
		want   string
		// stops says every later repository of the run is answered with
		// the same error, without a request.
		stops bool
	}{
		{name: "missing or unreadable", status: 0, want: "does not exist or the token cannot read it"},
		{name: "primary limit", status: http.StatusForbidden, header: http.Header{"X-Ratelimit-Remaining": {"0"}, "X-Ratelimit-Reset": {"1765400000"}}, want: "rate limit exhausted (403), resets at", stops: true},
		{name: "secondary limit", status: http.StatusTooManyRequests, want: "rate limit exhausted (429)", stops: true},
		{name: "plain forbidden is not the limit", status: http.StatusForbidden, want: "unexpected status 403"},
		{name: "server error", status: http.StatusBadGateway, want: "unexpected status 502"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, srv := fixture(t)
			if tc.status != 0 {
				srv.repos["a/b"] = nil
				srv.status["a/b"], srv.header["a/b"] = tc.status, tc.header
			}
			srv.repos["c/d"] = []map[string]any{grafana("GHSA-1", "x", "1.0.0")}
			_, err := c.ForRepository(t.Context(), "a/b")
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want it to say %q", err, tc.want)
			}
			n := len(srv.requests)
			_, err = c.ForRepository(t.Context(), "c/d")
			if stopped := err != nil && len(srv.requests) == n; stopped != tc.stops {
				t.Errorf("next repository: err %v, asked %v; want stopped %v", err, len(srv.requests) > n, tc.stops)
			}
		})
	}
	c, _ := fixture(t)
	if _, err := c.ForRepository(t.Context(), "just-a-name"); err == nil {
		t.Error("a repository that is not owner/repo was asked")
	}
}

func TestRepository(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"https://github.com/argoproj/argo-helm", "argoproj/argo-helm"},
		{"https://github.com/kubernetes/autoscaler/tree/master/cluster-autoscaler", "kubernetes/autoscaler"},
		{"https://github.com/yandex-cloud/k8s-csi-s3/deploy/helm", "yandex-cloud/k8s-csi-s3"},
		{"https://github.com/stakater/Reloader.git", "stakater/Reloader"},
		{"https://cert-manager.io", ""},
		{"https://github.com/argoproj", ""},
		{"https://gitlab.com/a/b", ""},
		{"git@github.com:a/b.git", ""},
	} {
		if got := Repository(tc.in); got != tc.want {
			t.Errorf("Repository(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNames(t *testing.T) {
	http := Vulnerability{Ecosystem: "helm", Package: "grafana-community.github.io/helm-charts/loki"}
	oci := Vulnerability{Ecosystem: "helm", Package: "ghcr.io/grafana-community/helm-charts/loki"}
	for _, tc := range []struct {
		name string
		v    Vulnerability
		dep  string
		want bool
	}{
		{"http index, https registry URL", http, ChartName("https://grafana-community.github.io/helm-charts", "loki"), true},
		{"http index, trailing slash", http, ChartName("https://grafana-community.github.io/helm-charts/", "loki"), true},
		{"oci registry URL", oci, ChartName("oci://ghcr.io/grafana-community/helm-charts", "loki"), true},
		{"oci reference as a package name", oci, Normalize("ghcr.io/grafana-community/helm-charts/loki"), true},
		{"oci:// reference as a package name", oci, Normalize("oci://ghcr.io/grafana-community/helm-charts/loki/"), true},
		{"another chart of the same repository", http, ChartName("https://grafana-community.github.io/helm-charts", "loki-stack"), false},
		{"the same chart from a mirror", http, ChartName("https://charts.example.org/mirror", "loki"), false},
		{"the HTTP form does not answer for the OCI one", http, ChartName("oci://ghcr.io/grafana-community/helm-charts", "loki"), false},
		{"another ecosystem", Vulnerability{Ecosystem: "npm", Package: http.Package}, ChartName("https://grafana-community.github.io/helm-charts", "loki"), false},
		{"no name", http, "", false},
	} {
		if got := tc.v.Names(tc.dep); got != tc.want {
			t.Errorf("%s: Names(%q) = %v, want %v", tc.name, tc.dep, got, tc.want)
		}
	}
}

// testScheme is strict semver over semverx. repoadv is L2 and may not
// import versioning/semver; what is under test is this package's reading of
// GitHub's ranges, which uses Compare and never Satisfies.
type testScheme struct{}

func (testScheme) Name() string               { return "test" }
func (testScheme) IsValid(v string) bool      { _, ok := semverx.Parse(v); return ok }
func (testScheme) IsVersion(v string) bool    { _, ok := semverx.Parse(v); return ok }
func (testScheme) IsStable(v string) bool     { p, ok := semverx.Parse(v); return ok && len(p.Pre) == 0 }
func (testScheme) Major(v string) (int, bool) { p, ok := semverx.Parse(v); return p.Major, ok }
func (testScheme) Minor(v string) (int, bool) { p, ok := semverx.Parse(v); return p.Minor, ok }
func (testScheme) Patch(v string) (int, bool) { p, ok := semverx.Parse(v); return p.Patch, ok }
func (testScheme) Compare(a, b string) int {
	pa, oka := semverx.Parse(a)
	pb, okb := semverx.Parse(b)
	if !oka || !okb {
		return 0
	}
	return semverx.CompareVersions(pa, pb)
}
func (t testScheme) Equal(a, b string) bool      { return t.Compare(a, b) == 0 }
func (testScheme) Satisfies(string, string) bool { panic("repoadv reads ranges itself") }
func (testScheme) NewValue(_, target string, _ versioning.RangeStrategy) (string, error) {
	return target, nil
}

func TestAffectsAndFixed(t *testing.T) {
	var s versioning.Versioning = testScheme{}
	for _, tc := range []struct {
		name              string
		rng, patched      string
		version           string
		releases          []string
		affected, wantErr bool
		fixed             string
	}{
		{name: "below the bound", rng: "< 22.0.0", patched: "22.0.0", version: "21.4.1", affected: true, fixed: "22.0.0"},
		{name: "at the patched version", rng: "< 22.0.0", patched: "22.0.0", version: "22.0.0"},
		{name: "a window", rng: ">= 1.0.0, < 1.2.3", patched: "1.2.3", version: "1.1.0", affected: true, fixed: "1.2.3"},
		{name: "below a window", rng: ">= 1.0.0, < 1.2.3", version: "0.9.0"},
		{name: "inclusive upper", rng: "<= 1.2.3", version: "1.2.3", affected: true},
		{name: "exact", rng: "= 3.1.0", patched: "3.1.1", version: "3.1.0", affected: true, fixed: "3.1.1"},
		{name: "bare version is exact", rng: "3.1.0", version: "3.1.1"},
		{name: "a v-prefixed chart version", rng: "< 1.21.4", patched: "1.21.4", version: "v1.21.3", affected: true, fixed: "1.21.4"},
		{name: "several patched versions, the one above", rng: "< 2.0.1", patched: "1.9.9, 2.0.1", version: "2.0.0", affected: true, fixed: "2.0.1"},
		{name: "no patched version, releases name it", rng: "< 5.0.0", version: "4.2.0", releases: []string{"4.2.0", "5.0.0-rc.1", "5.0.0", "5.1.0"}, affected: true, fixed: "5.0.0"},
		{name: "no patched version, no release", rng: "< 5.0.0", version: "4.2.0", releases: []string{"4.2.0"}, affected: true},
		{name: "an unreadable range", rng: "< soon", version: "1.0.0", wantErr: true},
	} {
		v := Vulnerability{Ecosystem: "helm", Range: tc.rng, Patched: tc.patched}
		got, err := v.Affects(tc.version, s)
		if (err != nil) != tc.wantErr || got != tc.affected {
			t.Errorf("%s: Affects = %v, %v; want %v, error %v", tc.name, got, err, tc.affected, tc.wantErr)
			continue
		}
		if !tc.affected {
			continue
		}
		if f := v.Fixed(tc.version, s, tc.releases); f != tc.fixed {
			t.Errorf("%s: Fixed = %q, want %q", tc.name, f, tc.fixed)
		}
	}
}
