// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ohartwig/pinup/datasource/apkds"
	"github.com/ohartwig/pinup/datasource/dockerds"
	"github.com/ohartwig/pinup/httpx"
	"github.com/ohartwig/pinup/osv"
	"github.com/ohartwig/pinup/plugin"
	"github.com/ohartwig/pinup/sandbox"
	"github.com/ohartwig/pinup/wire"
)

// platformEnv is what the process learns about its GitLab instance from the
// environment. It is read once, in main, and handed down; nothing below cmd
// reads os.Getenv.
//
// Two token forms are accepted because the two ways pinup runs differ:
//
//   - PINUP_GITLAB_TOKEN (or GITLAB_TOKEN): a personal or project access
//     token, sent as PRIVATE-TOKEN. This is the runner's credential.
//   - CI_JOB_TOKEN: the job's own token, sent as JOB-TOKEN. This is what a
//     pipeline job has without anyone provisioning anything, and it can read
//     tags of any project that allowlists the caller - which is the trigger
//     contract with yasrt.
//
// The instance comes from PINUP_GITLAB_URL, else CI_SERVER_URL. Without
// either, a dependency that names no registry is skipped with that reason.
type platformEnv struct {
	// Kind is the platform: "gitlab" (the default) or "github".
	// PINUP_PLATFORM names it; without that, a GitHub token with no GitLab
	// instance in the environment means GitHub.
	Kind  string
	URL   string
	Host  string
	Token string
	// Header is the header that carries Token: PRIVATE-TOKEN or JOB-TOKEN
	// on GitLab; empty on GitHub, where it is a bearer token.
	Header string
	// GitHubToken is GITHUB_COM_TOKEN - the name the Renovate runner uses;
	// the same variable serves pinup, bound to api.github.com and nothing
	// else. Without it github lookups run anonymously against the
	// 60-an-hour limit, which the estate's handful of GitHub dependencies
	// fits.
	GitHubToken string
	// RegistryHost is the estate's container registry - PINUP_REGISTRY_HOST,
	// else CI_REGISTRY - the one registry the platform credential may be
	// exchanged for a pull token at.
	RegistryHost string
}

func platformFromEnv(getenv func(string) string) (platformEnv, error) {
	var p platformEnv
	kind := strings.ToLower(getenv("PINUP_PLATFORM"))
	ghTok := firstSet(getenv, "PINUP_GITHUB_TOKEN", "GITHUB_TOKEN")
	if kind == "" && ghTok != "" && firstSet(getenv, "PINUP_GITLAB_URL", "CI_SERVER_URL", "PINUP_GITLAB_TOKEN", "GITLAB_TOKEN") == "" {
		kind = "github"
	}
	switch kind {
	case "", "gitlab":
		p.Kind = "gitlab"
	case "github":
		return githubFromEnv(getenv, ghTok)
	default:
		return p, fmt.Errorf("PINUP_PLATFORM=%q: the platforms are gitlab and github", kind)
	}
	p.URL = strings.TrimRight(firstSet(getenv, "PINUP_GITLAB_URL", "CI_SERVER_URL"), "/")
	if u, err := url.Parse(p.URL); err == nil {
		p.Host = u.Host
	}
	if tok := firstSet(getenv, "PINUP_GITLAB_TOKEN", "GITLAB_TOKEN"); tok != "" {
		p.Token, p.Header = tok, "PRIVATE-TOKEN"
	} else if tok := getenv("CI_JOB_TOKEN"); tok != "" {
		p.Token, p.Header = tok, "JOB-TOKEN"
	}
	p.GitHubToken = getenv("GITHUB_COM_TOKEN")
	p.RegistryHost = firstSet(getenv, "PINUP_REGISTRY_HOST", "CI_REGISTRY")
	if strings.Contains(p.RegistryHost, "://") {
		if u, err := url.Parse(p.RegistryHost); err == nil {
			p.RegistryHost = u.Host
		}
	}
	// A token with no host to bind it to would never be sent, and every
	// private project would answer 404 "does not exist or the token cannot
	// read it" - true, and useless. Refuse the configuration instead.
	if p.Token != "" && p.Host == "" {
		return p, fmt.Errorf("a GitLab token is set but no instance to send it to: set PINUP_GITLAB_URL (or CI_SERVER_URL)")
	}
	return p, nil
}

// githubFromEnv reads the GitHub shape: PINUP_GITHUB_URL (else github.com)
// is the web host git clones from and the platform derives its API base
// from; the token is a bearer token, and it also serves the github-*
// datasources when GITHUB_COM_TOKEN names none of its own.
func githubFromEnv(getenv func(string) string, token string) (platformEnv, error) {
	p := platformEnv{Kind: "github"}
	p.URL = strings.TrimRight(firstSet(getenv, "PINUP_GITHUB_URL", "GITHUB_SERVER_URL"), "/")
	if p.URL == "" {
		p.URL = "https://github.com"
	}
	u, err := url.Parse(p.URL)
	if err != nil || u.Host == "" {
		return p, fmt.Errorf("PINUP_GITHUB_URL %q is not a URL", p.URL)
	}
	p.Host = u.Host
	p.Token = token
	if p.Token == "" {
		return p, fmt.Errorf("PINUP_PLATFORM=github needs PINUP_GITHUB_TOKEN (or GITHUB_TOKEN)")
	}
	p.GitHubToken = getenv("GITHUB_COM_TOKEN")
	if p.GitHubToken == "" && strings.EqualFold(p.Host, "github.com") {
		p.GitHubToken = p.Token
	}
	p.RegistryHost = firstSet(getenv, "PINUP_REGISTRY_HOST")
	return p, nil
}

// gitLabURL is the GitLab instance the run knows, or empty on another
// platform - what the gitlab-* datasources and the release-notes fetcher
// default to.
func (p platformEnv) gitLabURL() string {
	if p.Kind == "gitlab" {
		return p.URL
	}
	return ""
}

func firstSet(getenv func(string) string, names ...string) string {
	for _, n := range names {
		if v := getenv(n); v != "" {
			return v
		}
	}
	return ""
}

// datasourceOptions binds the environment's GitLab identity to the docker
// datasource's token realm as well: the estate's registry authenticates at
// https://<instance>/jwt/auth with the same token, as basic auth. A job
// token uses the fixed username GitLab documents for it. The credential
// is bound three ways: the registry asking must be the estate's own
// (PINUP_REGISTRY_HOST, else CI_REGISTRY), the realm must be the instance
// over TLS, and the scope is the one a lookup needs (the datasource sees
// to that). Without a registry host no registry credential exists.
//
// PINUP_APK_VIEWS adds apk datasources served natively, a JSON object by
// the name the configuration uses: {"custom.koh-apk": {"mirrors": [...],
// "arches": ["x86_64", "aarch64"]}}. They join wire.DefaultApkViews; a
// name already there is replaced, so an installation with a mirror of
// Wolfi lists it under custom.wolfi with the public repository.
//
// PINUP_WITHDRAWN_IMAGES is the HTTPS URL of the installation's list of
// withdrawn image versions (withdrawn-images.json). The docker datasource
// hides those tags and the run moves a dependency still on one like a
// security fix. A list on the instance's package registry is read with the
// platform token: its path is one instancePaths allows.
//
// PINUP_WITHDRAWN_IMAGES_SCOPE names, comma-separated, the registries or
// registry paths that list speaks for even where it names no image
// ("registry.example.org/devops/images"): an empty list - nothing withdrawn
// - names no host, and without a scope the advisory coverage would count
// every image there as covered by nothing.
func datasourceOptions(p platformEnv, getenv func(string) string) (wire.DatasourceOptions, error) {
	o := wire.DatasourceOptions{GitLabURL: p.gitLabURL()}
	views, err := apkViews(getenv)
	if err != nil {
		return o, err
	}
	o.ApkViews = views
	if u := strings.TrimSpace(getenv("PINUP_WITHDRAWN_IMAGES")); u != "" {
		if !strings.HasPrefix(u, "https://") {
			return o, fmt.Errorf("PINUP_WITHDRAWN_IMAGES: %q is not an https URL", u)
		}
		o.WithdrawnImages = u
		for s := range strings.SplitSeq(getenv("PINUP_WITHDRAWN_IMAGES_SCOPE"), ",") {
			if s = strings.TrimSpace(s); s != "" {
				o.WithdrawnImagesScope = append(o.WithdrawnImagesScope, s)
			}
		}
		keys, mode, err := withdrawnImagesSignature(getenv)
		if err != nil {
			return o, err
		}
		o.WithdrawnImagesKeys, o.WithdrawnImagesSignature = keys, mode
	}
	if p.Kind != "gitlab" || p.Host == "" || p.Token == "" || p.RegistryHost == "" {
		return o, nil
	}
	user := "oauth2"
	if p.Header == "JOB-TOKEN" {
		user = "gitlab-ci-token"
	}
	o.RegistryCredentials = func(registryHost string, realm *url.URL) (string, string, bool) {
		if !strings.EqualFold(registryHost, p.RegistryHost) || !strings.EqualFold(realm.Host, p.Host) || realm.Scheme != "https" {
			return "", "", false
		}
		return user, p.Token, true
	}
	return o, nil
}

// apkViews reads PINUP_APK_VIEWS over the default views.
func apkViews(getenv func(string) string) (map[string]apkds.View, error) {
	views := wire.DefaultApkViews()
	raw := getenv("PINUP_APK_VIEWS")
	if raw == "" {
		return views, nil
	}
	var extra map[string]struct {
		Mirrors []string `json:"mirrors"`
		Arches  []string `json:"arches"`
	}
	if err := json.Unmarshal([]byte(raw), &extra); err != nil {
		return nil, fmt.Errorf("PINUP_APK_VIEWS: %w", err)
	}
	for name, v := range extra {
		if !strings.HasPrefix(name, "custom.") || len(v.Mirrors) == 0 {
			return nil, fmt.Errorf("PINUP_APK_VIEWS: %s needs a custom. name and at least one mirror", name)
		}
		arches := v.Arches
		if len(arches) == 0 {
			arches = []string{"x86_64", "aarch64"}
		}
		views[name] = apkds.View{Mirrors: v.Mirrors, Arches: arches}
	}
	return views, nil
}

// instancePaths are the API paths the platform token may reach through
// the datasources' client: a project's releases, tags, files and
// packages, a group's composer registry, the token's own endpoints. A
// URL a repository configuration names on the instance - a custom
// datasource, a registryUrls entry - is requested anonymously unless it
// is one of these; the bot's api scope reads CI variables, and a
// Developer on any scanned repository must not be able to make it
// (decision record dependency-bot-credential-scope, review S4).
// Every wildcard is [^/]+, one path segment: `.+` spans `/`, which let
// `projects/1/releases/../../groups/5/variables` satisfy a pattern written
// for a project's releases. httpx refuses dot segments outright now, and
// this is the second lock on the same door - a segment wildcard cannot
// walk out of the path it was written for whatever the instance does with
// the bytes. The file path keeps `.+` deliberately: a repository file path
// contains slashes, and the `/raw` suffix bounds it.
const instancePaths = `^/api/v4/(projects/[^/]+/(releases|repository/tags|repository/files/.+/raw|packages)(/|$)|group/[^/]+/-/packages/composer|user$|personal_access_tokens/self)`

// privateFeed is the installation's own advisory feed,
// PINUP_PRIVATE_ADVISORIES: comma-separated https URLs of an OSV export
// (.zip) or document (.json), or file:// directories of OSV records. Read
// through client, so a feed on the instance's package registry is read with
// the platform token. Nil when the variable is unset.
func privateFeed(getenv func(string) string, client *httpx.Client) (*osv.PrivateFeed, error) {
	raw := strings.TrimSpace(getenv("PINUP_PRIVATE_ADVISORIES"))
	if raw == "" {
		return nil, nil
	}
	f := &osv.PrivateFeed{HTTP: client}
	for s := range strings.SplitSeq(raw, ",") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		if !strings.HasPrefix(s, "https://") && !strings.HasPrefix(s, "file://") {
			return nil, fmt.Errorf("PINUP_PRIVATE_ADVISORIES: %q is neither an https URL nor a file:// directory", s)
		}
		f.Sources = append(f.Sources, s)
	}
	return f, nil
}

// privateHosts names the hosts a dial may reach on a private, loopback or
// link-local address (httpx.Guard): the instance and the registry the
// environment names - an installation on a private range keeps working -
// plus PINUP_PRIVATE_HOSTS, comma-separated, for a self-hosted registry or
// mirror on one; "*" switches the guard off. Every other host that
// resolves to such an address is refused: a configuration's registryUrls,
// customDatasources and advisory feeds are URLs a repository writes, and a
// metadata endpoint or a neighbour on the runner's bridge is where they
// must not point (AUD-007).
func privateHosts(getenv func(string) string) []string {
	var hosts []string
	for _, v := range []string{firstSet(getenv, "PINUP_GITLAB_URL", "CI_SERVER_URL"), firstSet(getenv, "PINUP_GITHUB_URL", "GITHUB_SERVER_URL"), firstSet(getenv, "PINUP_REGISTRY_HOST", "CI_REGISTRY")} {
		if v == "" {
			continue
		}
		if strings.Contains(v, "://") {
			if u, err := url.Parse(v); err == nil && u.Host != "" {
				v = u.Host
			}
		}
		hosts = append(hosts, v)
	}
	for h := range strings.SplitSeq(getenv("PINUP_PRIVATE_HOSTS"), ",") {
		if h = strings.TrimSpace(h); h != "" {
			hosts = append(hosts, h)
		}
	}
	return hosts
}

// withdrawnImagesSignature reads PINUP_WITHDRAWN_IMAGES_PUBKEY - the PEM of
// the key the list is signed with, or env://NAME for the variable that
// holds it (COSIGN_PUBLIC_KEY, say) - and PINUP_WITHDRAWN_IMAGES_SIGNATURE:
// warn (the default once a key is set: the list is used, the doubt
// recorded), require (an unverifiable list is refused), off. Without a
// key nothing is verified; require without a key is a configuration error
// rather than a silent pass.
//
// A key rotation is the second variable, PINUP_WITHDRAWN_IMAGES_PUBKEY_NEXT,
// in the same two forms, or several PEM blocks in either value: the list
// counts as signed when any of the keys verifies it, so the verifier takes
// the next key before the signer switches to it. An env:// reference in
// the NEXT slot that names an empty or unset variable means no next key,
// not an error: emptying the slot is how a rotation ends.
func withdrawnImagesSignature(getenv func(string) string) ([]*ecdsa.PublicKey, dockerds.SignatureMode, error) {
	mode := dockerds.SignatureMode(strings.ToLower(strings.TrimSpace(getenv("PINUP_WITHDRAWN_IMAGES_SIGNATURE"))))
	switch mode {
	case "", dockerds.SignatureWarn, dockerds.SignatureRequire, dockerds.SignatureOff:
	default:
		return nil, "", fmt.Errorf("PINUP_WITHDRAWN_IMAGES_SIGNATURE: %q is none of warn, require, off", mode)
	}
	var keys []*ecdsa.PublicKey
	for _, slot := range []struct {
		name     string
		optional bool
	}{{"PINUP_WITHDRAWN_IMAGES_PUBKEY", false}, {"PINUP_WITHDRAWN_IMAGES_PUBKEY_NEXT", true}} {
		pemText := getenv(slot.name)
		if ref, ok := strings.CutPrefix(strings.TrimSpace(pemText), "env://"); ok {
			pemText = getenv(ref)
			if strings.TrimSpace(pemText) == "" && !slot.optional {
				return nil, "", fmt.Errorf("%s: env://%s names a variable that is not set", slot.name, ref)
			}
		}
		if strings.TrimSpace(pemText) == "" {
			continue
		}
		parsed, err := dockerds.ParsePublicKeys(pemText)
		if err != nil {
			return nil, "", fmt.Errorf("%s: %w", slot.name, err)
		}
		keys = append(keys, parsed...)
	}
	if len(keys) == 0 {
		if mode == dockerds.SignatureRequire {
			return nil, "", fmt.Errorf("PINUP_WITHDRAWN_IMAGES_SIGNATURE=require needs PINUP_WITHDRAWN_IMAGES_PUBKEY")
		}
		return nil, dockerds.SignatureOff, nil
	}
	if mode == "" {
		mode = dockerds.SignatureWarn
	}
	return keys, mode, nil
}

// httpClient builds the one HTTP client every datasource shares. The token
// is bound to the instance's host and nothing else: httpx sends a host rule's
// credential only to that host, and drops it - Authorization and the rule's
// own header alike - on a cross-host redirect.
func httpClient(p platformEnv) *httpx.Client {
	var rules []httpx.HostRule
	// On GitHub the platform token is the api.github.com rule below (or,
	// on an enterprise host, none: the github-* datasources are bound to
	// github.com); the instance rule is GitLab's shape.
	if p.Kind == "gitlab" && p.Host != "" && p.Token != "" {
		rules = append(rules, httpx.HostRule{
			MatchHost: p.Host, Token: p.Token, HeaderName: p.Header,
			PathPattern: instancePaths,
		})
	}
	if p.GitHubToken != "" {
		rules = append(rules, httpx.HostRule{MatchHost: "api.github.com", Token: p.GitHubToken})
	}
	return httpx.New(httpx.Options{
		HostRules:  rules,
		MaxRetries: 3,
		UserAgent:  "pinup/" + version,
		Now:        time.Now,
		Sleep:      time.Sleep,
	})
}

// taskRunner builds the exec task runner from the job's environment:
// PINUP_PLUGIN_ENV names the variables a task may see besides the
// baseline (a registry credential for first-party packages, say),
// PINUP_EXECUTION_TIMEOUT is minutes per task - Renovate's unit; the
// estate's runner sets 45 for its largest composer repository.
// PINUP_TASK_NETRC is a .netrc a task's toolchain fetches first-party
// modules with (`machine <host> login <user> password <read-only token>`),
// written into the task's scratch HOME and never seen as a variable.
// iso is taskIsolation's, made once per process; repo names the repository
// the tasks work on, and so the caches they get. A nil iso runs tasks
// unisolated.
func taskRunner(getenv func(string) string, iso *isolation, repo string, slots chan struct{}) *plugin.Runner {
	r := &plugin.Runner{Now: time.Now, Netrc: getenv("PINUP_TASK_NETRC"), Slots: slots}
	if iso != nil {
		r.Isolate = iso.forRepo(repo)
	}
	for _, name := range strings.Split(getenv("PINUP_PLUGIN_ENV"), ",") {
		if name = strings.TrimSpace(name); name != "" {
			r.PassEnv = append(r.PassEnv, name)
		}
	}
	if v := getenv("PINUP_EXECUTION_TIMEOUT"); v != "" {
		if minutes, err := strconv.Atoi(v); err == nil && minutes > 0 {
			r.Timeout = time.Duration(minutes) * time.Minute
		}
	}
	return r
}

// taskIsolation decides how tasks run. By default in the sandbox (package
// sandbox), which the process checks once, before its first task: a check
// that fails refuses every task with its reason, and the branches that
// needed one are held with it. PINUP_TASK_ISOLATION=off runs tasks
// unisolated - by name, and said on errw - and never because isolation
// happened not to be available: off Linux, under a seccomp profile that
// refuses user namespaces, on a kernel that strips them of capabilities
// (Ubuntu 24.04's apparmor_restrict_unprivileged_userns), tasks are refused.
//
// state are pinup's own files - the lookup cache, whose first-seen records
// decide minimumReleaseAge, and the consumer index the fast lane reads - so
// that a task cannot rewrite what pinup decides by next.
func taskIsolation(getenv func(string) string, errw io.Writer, state ...string) *isolation {
	if getenv("PINUP_TASK_ISOLATION") == "off" {
		fmt.Fprintln(errw, "warning: PINUP_TASK_ISOLATION=off: tasks run unisolated, under the job's uid, with everything it owns in reach")
		return nil
	}
	self, err := os.Executable()
	if err != nil {
		return &isolation{checked: func() error { return fmt.Errorf("task isolation: %w", err) }}
	}
	sb := &sandbox.Sandbox{Self: self, Hide: taskHide(getenv, state), Caches: taskCaches}
	return &isolation{sb: sb, checked: sync.OnceValue(sb.Check)}
}

// isolation is the process's sandbox and the verdict of its one check.
type isolation struct {
	sb      *sandbox.Sandbox
	checked func() error
}

// forRepo is how the tasks of one repository run: in the sandbox, with that
// repository's caches.
func (iso *isolation) forRepo(repo string) func(*exec.Cmd, []string) (func(), error) {
	return func(cmd *exec.Cmd, keep []string) (func(), error) {
		if err := iso.checked(); err != nil {
			return func() {}, fmt.Errorf("task isolation does not hold here, so no task runs: %w (PINUP_TASK_ISOLATION=off runs tasks unisolated)", err)
		}
		sb := *iso.sb
		sb.Repo = repo
		return sb.Wrap(cmd, keep)
	}
}

// taskCaches are the variables that name a package manager's cache. A task
// handed one of them gets its repository's own directory there: composer's
// metadata, npm's packuments and Go's private modules are all trusted as
// found, so a cache shared between repositories is a way to poison the next
// one's lock refresh.
var taskCaches = []string{
	"COMPOSER_HOME", "COMPOSER_CACHE_DIR",
	"npm_config_cache", "NPM_CONFIG_CACHE", "YARN_CACHE_FOLDER",
	"GOPATH", "GOMODCACHE", "GOCACHE",
	"XDG_CACHE_HOME",
}

// taskHide is what a task must not see. The temporary directory first: the
// other repositories' checkouts live there, and so, in the estate's runner,
// does the imported key. Then the job's HOME, the key's directory and the
// agent sockets wherever they are, and pinup's state files.
func taskHide(getenv func(string) string, state []string) []string {
	hide := []string{os.TempDir()}
	for _, name := range []string{"HOME", "GNUPGHOME", "SSH_AUTH_SOCK", "XDG_RUNTIME_DIR"} {
		if v := getenv(name); v != "" {
			hide = append(hide, v)
		}
	}
	hide = append(hide, fmt.Sprintf("/run/user/%d", os.Getuid()))
	for _, p := range state {
		if abs, err := filepath.Abs(p); p != "" && err == nil {
			hide = append(hide, abs)
		}
	}
	return hide
}

// allowedCommands reads PINUP_ALLOWED_COMMANDS, a JSON array of anchored
// patterns the runner - never a repository - decides on. nil means the
// configuration file's own allowedCommands apply.
func allowedCommands(getenv func(string) string) ([]string, error) {
	v := getenv("PINUP_ALLOWED_COMMANDS")
	if v == "" {
		return nil, nil
	}
	var out []string
	if err := json.Unmarshal([]byte(v), &out); err != nil {
		return nil, fmt.Errorf("PINUP_ALLOWED_COMMANDS: %w", err)
	}
	return out, nil
}

// repositoryConcurrency is how many repositories a partition works on at
// once: PINUP_REPOSITORY_CONCURRENCY, default 4. The Renovate runner ran
// eight; four keeps a two-core job image from thrashing on clones while
// still hiding most of the network wait.
func repositoryConcurrency(getenv func(string) string) int {
	if v := getenv("PINUP_REPOSITORY_CONCURRENCY"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return 4
}

// taskSlots bounds how many tasks - lock refreshes, postUpgradeTasks -
// run at once in this process, whatever PINUP_REPOSITORY_CONCURRENCY lets
// run side by side: PINUP_TASK_CONCURRENCY, default 2. Repositories are
// mostly network wait and cost little; a task resolves a dependency graph
// and costs a gigabyte. Two keep a job inside its memory limit (3 GB on
// the runner fleet's az1a pool) with room for the scan around them.
func taskSlots(getenv func(string) string) chan struct{} {
	n := 2
	if v := getenv("PINUP_TASK_CONCURRENCY"); v != "" {
		if m, err := strconv.Atoi(v); err == nil && m > 0 {
			n = m
		}
	}
	return make(chan struct{}, n)
}

// defaultDashboardTitle names the dashboard issue when the configuration
// does not: a name of its own, so that it lived beside Renovate's
// "Dependency Dashboard" through the cutover.
const defaultDashboardTitle = "pinup Dashboard"

// dashboardTitle is the dashboard issue's title: PINUP_DASHBOARD_TITLE,
// the operator's override, wins over the configuration's
// dependencyDashboardTitle (configured, resolved per repository), and
// the default stands where neither says anything.
func dashboardTitle(getenv func(string) string, configured string) string {
	if v := getenv("PINUP_DASHBOARD_TITLE"); v != "" {
		return v
	}
	if configured != "" {
		return configured
	}
	return defaultDashboardTitle
}
