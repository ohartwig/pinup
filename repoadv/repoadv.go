// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

// Package repoadv reads the security advisories a GitHub repository
// publishes about itself (GET /repos/{owner}/{repo}/security-advisories)
// and answers which of them name a Helm chart, at which versions, and from
// which version on it is fixed.
//
// It exists because neither OSV nor GitHub's global advisory database has a
// Helm ecosystem: a chart vendor's advisory never reaches them. Measured on
// 2026-12-10: grafana-community/helm-charts published GHSA-jmcf-mrh6-hp33
// (loki, < 22.0.0) and GHSA-w924-56xw-8jfv (grafana, < 15.0.0) as
// repository advisories, absent from /advisories. Each names the chart as a
// package of ecosystem "helm" whose name is where the chart is served - the
// HTTP repository's host and path, or the OCI reference without its scheme
// - followed by the chart's name, once per form:
//
//	ghcr.io/grafana-community/helm-charts/loki
//	grafana-community.github.io/helm-charts/loki
//
// A dependency matches when one of those names equals its own in the same
// normalised form, never by a looser comparison: a chart is not the
// application it installs, and an advisory for one is not about the other.
//
// # Layer
//
// repoadv is L2 beside osv and packagistadv: it imports httpx and
// versioning (L1) and nothing from lookup, planner or datasource/*.
package repoadv

import (
	"cmp"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/ohartwig/pinup/httpx"
	"github.com/ohartwig/pinup/versioning"
)

// DefaultBase is GitHub's REST API. A test overrides it via Client.Base.
const DefaultBase = "https://api.github.com"

// pageSize is the most GitHub serves per page; maxPages bounds one
// repository's listing. A chart repository publishes a handful of
// advisories a year - a thousand is not a repository this reads.
const (
	pageSize = 100
	maxPages = 10
)

// Vulnerability is one package an advisory names, with its ranges as
// GitHub writes them: Range "< 22.0.0" or ">= 1.0.0, < 1.2.3", Patched
// "22.0.0" (a comma-separated list where there are several).
type Vulnerability struct {
	Ecosystem string
	Package   string
	Range     string
	Patched   string
}

// Advisory is one published repository security advisory.
type Advisory struct {
	// ID is the GHSA id.
	ID string
	// CVE is the CVE id, "" while the advisory has none.
	CVE       string
	Summary   string
	Severity  string
	URL       string
	Published time.Time
	// Repository is "owner/repo", the repository that published it.
	Repository      string
	Vulnerabilities []Vulnerability
}

// Aliases are the advisory's other ids: its CVE where it has one.
func (a Advisory) Aliases() []string {
	if a.CVE == "" {
		return nil
	}
	return []string{a.CVE}
}

// Client reads repository advisories. Each repository is read at most once
// per Client - one run - however many dependencies name it, and a failure is
// remembered as the answer, so a repository that cannot be read costs one
// request, not one per dependency.
type Client struct {
	// HTTP fetches; the api.github.com host rule (GITHUB_COM_TOKEN) is its
	// credential. Without one the API is read anonymously, sixty requests
	// an hour.
	HTTP *httpx.Client
	// Base is the API root. "" means DefaultBase.
	Base string

	mu    sync.Mutex
	repos map[string]func() ([]Advisory, error)
	// limited is GitHub's answer once its rate limit is exhausted: every
	// later repository of the run gets it without asking.
	limited error
}

// ForRepository answers the published advisories of repo ("owner/repo").
func (c *Client) ForRepository(ctx context.Context, repo string) ([]Advisory, error) {
	owner, name, ok := strings.Cut(repo, "/")
	if !ok || owner == "" || name == "" || strings.Contains(name, "/") {
		return nil, fmt.Errorf("github advisories: %q is not owner/repo", repo)
	}
	key := strings.ToLower(repo)
	c.mu.Lock()
	if c.repos == nil {
		c.repos = map[string]func() ([]Advisory, error){}
	}
	fn, ok := c.repos[key]
	if !ok {
		fn = sync.OnceValues(func() ([]Advisory, error) { return c.read(ctx, owner, name) })
		c.repos[key] = fn
	}
	c.mu.Unlock()
	return fn()
}

// wireAdvisory is one advisory as GitHub writes it.
type wireAdvisory struct {
	GHSAID          string `json:"ghsa_id"`
	CVEID           string `json:"cve_id"`
	HTMLURL         string `json:"html_url"`
	Summary         string `json:"summary"`
	Severity        string `json:"severity"`
	State           string `json:"state"`
	PublishedAt     string `json:"published_at"`
	WithdrawnAt     string `json:"withdrawn_at"`
	Vulnerabilities []struct {
		Package struct {
			Ecosystem string `json:"ecosystem"`
			Name      string `json:"name"`
		} `json:"package"`
		VulnerableVersionRange string `json:"vulnerable_version_range"`
		PatchedVersions        string `json:"patched_versions"`
	} `json:"vulnerabilities"`
}

func (c *Client) read(ctx context.Context, owner, repo string) ([]Advisory, error) {
	c.mu.Lock()
	limited := c.limited
	c.mu.Unlock()
	if limited != nil {
		return nil, limited
	}
	q := url.Values{"state": {"published"}, "per_page": {fmt.Sprint(pageSize)}}
	next := fmt.Sprintf("%s/repos/%s/%s/security-advisories?%s", strings.TrimRight(cmp.Or(c.Base, DefaultBase), "/"), url.PathEscape(owner), url.PathEscape(repo), q.Encode())
	var out []Advisory
	for page := 0; next != ""; page++ {
		if page == maxPages {
			return out, fmt.Errorf("github advisories: %s/%s: more than %d pages, read the first %d", owner, repo, maxPages, len(out))
		}
		resp, err := c.HTTP.Get(ctx, next, httpx.ReqOptions{Accept: "application/vnd.github+json"})
		if err != nil {
			err = describe(owner, repo, err)
			if errors.Is(err, errRateLimited) {
				c.mu.Lock()
				c.limited = err
				c.mu.Unlock()
			}
			return nil, err
		}
		var items []wireAdvisory
		if err := json.Unmarshal(resp.Body, &items); err != nil {
			return nil, fmt.Errorf("github advisories: %s/%s: decode: %w", owner, repo, err)
		}
		for _, w := range items {
			// The listing asks for published ones; a withdrawn advisory
			// keeps its state, so it is dropped here.
			if w.State != "published" || w.WithdrawnAt != "" || w.GHSAID == "" {
				continue
			}
			a := Advisory{ID: w.GHSAID, CVE: w.CVEID, Summary: w.Summary, Severity: strings.ToUpper(w.Severity), URL: w.HTMLURL, Repository: owner + "/" + repo}
			if t, err := time.Parse(time.RFC3339, w.PublishedAt); err == nil {
				a.Published = t.UTC()
			}
			for _, v := range w.Vulnerabilities {
				a.Vulnerabilities = append(a.Vulnerabilities, Vulnerability{Ecosystem: v.Package.Ecosystem, Package: v.Package.Name, Range: v.VulnerableVersionRange, Patched: v.PatchedVersions})
			}
			out = append(out, a)
		}
		next = nextLink(resp.Header)
	}
	return out, nil
}

// errRateLimited marks GitHub's rate limit: the run stops asking.
var errRateLimited = errors.New("GitHub rate limit exhausted")

// describe names what went wrong in the words a reader acts on: a
// repository that is not there or not readable, and the rate limit, which
// GitHub signals as a 403 with X-RateLimit-Remaining: 0 or as a 429.
func describe(owner, repo string, err error) error {
	if se, ok := errors.AsType[*httpx.StatusError](err); ok {
		switch {
		case se.StatusCode == http.StatusNotFound:
			return fmt.Errorf("github advisories: 404 for %s/%s - the repository does not exist or the token cannot read it", owner, repo)
		case se.StatusCode == http.StatusTooManyRequests,
			se.StatusCode == http.StatusForbidden && se.Header.Get("X-RateLimit-Remaining") == "0":
			return fmt.Errorf("github advisories: %s/%s: %w (%d)%s; GITHUB_COM_TOKEN raises it", owner, repo, errRateLimited, se.StatusCode, resetNote(se.Header))
		}
	}
	return fmt.Errorf("github advisories: %s/%s: %w", owner, repo, err)
}

// resetNote renders X-RateLimit-Reset as a time, when present.
func resetNote(h http.Header) string {
	var epoch int64
	if _, err := fmt.Sscanf(h.Get("X-RateLimit-Reset"), "%d", &epoch); err != nil || epoch <= 0 {
		return ""
	}
	return ", resets at " + time.Unix(epoch, 0).UTC().Format(time.RFC3339)
}

// nextLink is the rel="next" target of an RFC 8288 Link header. GitHub
// pages this listing by cursor; the link carries it.
func nextLink(h http.Header) string {
	for part := range strings.SplitSeq(h.Get("Link"), ",") {
		target, params, ok := strings.Cut(part, ";")
		if !ok {
			continue
		}
		target = strings.TrimSpace(target)
		if !strings.HasPrefix(target, "<") || !strings.HasSuffix(target, ">") {
			continue
		}
		for p := range strings.SplitSeq(params, ";") {
			if p = strings.TrimSpace(p); p == `rel="next"` || p == "rel=next" {
				return target[1 : len(target)-1]
			}
		}
	}
	return ""
}

// Repository reduces a URL on github.com to "owner/repo": the repository
// itself, a path below it (".../tree/main/charts/x", ".../deploy/helm"), or
// its clone URL. Any other host, and a URL that names no repository, is "".
func Repository(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	if h := strings.ToLower(u.Hostname()); h != "github.com" && h != "www.github.com" {
		return ""
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return ""
	}
	return parts[0] + "/" + strings.TrimSuffix(parts[1], ".git")
}

// Normalize is the form package names are compared in: no scheme (https://,
// http://, oci://), no trailing slash, lower case.
func Normalize(name string) string {
	name = strings.TrimSpace(name)
	if _, rest, ok := strings.Cut(name, "://"); ok {
		name = rest
	}
	return strings.ToLower(strings.TrimRight(name, "/"))
}

// ChartName is the name a chart is published under: the repository it is
// served from, in Normalize's form, and the chart. A chart repository
// "https://grafana-community.github.io/helm-charts/" and chart "loki" are
// "grafana-community.github.io/helm-charts/loki"; "oci://ghcr.io/x/charts"
// and "loki" are "ghcr.io/x/charts/loki".
func ChartName(repository, chart string) string {
	return Normalize(repository) + "/" + strings.ToLower(strings.Trim(chart, "/"))
}

// Names reports whether vulnerability v is about the package name, which is
// in Normalize's form. Only a helm package counts - or one GitHub filed
// under "other" or no ecosystem, as an advisory written before it knew
// Helm would be.
func (v Vulnerability) Names(name string) bool {
	switch strings.ToLower(v.Ecosystem) {
	case "helm", "other", "":
	default:
		return false
	}
	return name != "" && Normalize(v.Package) == name
}

// Affects reports whether version is inside the vulnerable range. A range
// it cannot read is an error, never a match or a miss: "< 22.0.0",
// ">= 1.0.0, < 1.2.3", "= 1.2.3", "<= 1.2.3", "> 1.0.0"; a bare version
// means "=". An empty range affects every version, as GitHub reads it.
func (v Vulnerability) Affects(version string, s versioning.Versioning) (bool, error) {
	if strings.TrimSpace(v.Range) == "" {
		return true, nil
	}
	for part := range strings.SplitSeq(v.Range, ",") {
		part = strings.TrimSpace(part)
		op := "="
		for _, o := range []string{">=", "<=", ">", "<", "="} {
			if rest, ok := strings.CutPrefix(part, o); ok {
				op, part = o, strings.TrimSpace(rest)
				break
			}
		}
		if !s.IsVersion(part) {
			return false, fmt.Errorf("vulnerable range %q: %q is not a %s version", v.Range, part, s.Name())
		}
		c := s.Compare(version, part)
		in := false
		switch op {
		case ">=":
			in = c >= 0
		case "<=":
			in = c <= 0
		case ">":
			in = c > 0
		case "<":
			in = c < 0
		default:
			in = s.Equal(version, part)
		}
		if !in {
			return false, nil
		}
	}
	return true, nil
}

// Fixed is the lowest version above version the advisory names as patched
// and its range no longer covers - the planner then takes the lowest release
// at or above it. Without a patched version it is the lowest of releases
// above version the range no longer covers (stable ones only, unless version
// is a prerelease). "" means no fix is known yet.
func (v Vulnerability) Fixed(version string, s versioning.Versioning, releases []string) string {
	pick := func(cands []string, stableOnly bool) string {
		var best string
		for _, c := range cands {
			c = strings.TrimSpace(c)
			if !s.IsVersion(c) || s.Compare(c, version) <= 0 || (stableOnly && !s.IsStable(c)) {
				continue
			}
			if in, err := v.Affects(c, s); err != nil || in {
				continue
			}
			if best == "" || s.Compare(c, best) < 0 {
				best = c
			}
		}
		return best
	}
	if v.Patched != "" {
		if f := pick(strings.Split(v.Patched, ","), false); f != "" {
			return f
		}
	}
	return pick(releases, s.IsStable(version))
}
