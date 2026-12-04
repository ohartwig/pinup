// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/ohartwig/pinup/config/preset"
	"github.com/ohartwig/pinup/datasource/dockerds"
)

func envOf(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestPlatformFromEnv(t *testing.T) {
	p, err := platformFromEnv(envOf(map[string]string{
		"CI_SERVER_URL": "https://git.example.org/", "CI_JOB_TOKEN": "job",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if p.URL != "https://git.example.org" || p.Host != "git.example.org" || p.Header != "JOB-TOKEN" || p.Token != "job" {
		t.Errorf("job token: %+v", p)
	}

	p, err = platformFromEnv(envOf(map[string]string{
		"PINUP_GITLAB_URL": "https://git.example.org", "PINUP_GITLAB_TOKEN": "pat", "CI_JOB_TOKEN": "job",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if p.Header != "PRIVATE-TOKEN" || p.Token != "pat" {
		t.Errorf("a personal token wins over the job token: %+v", p)
	}

	if _, err := platformFromEnv(envOf(map[string]string{"GITLAB_TOKEN": "pat"})); err == nil {
		t.Error("a token with no instance must be refused, not silently unsent")
	}
	if p, err := platformFromEnv(envOf(nil)); err != nil || p.Token != "" {
		t.Errorf("no environment at all is fine (anonymous): %+v %v", p, err)
	}

	// GITHUB_COM_TOKEN needs no instance and binds to api.github.com only.
	p, err = platformFromEnv(envOf(map[string]string{"GITHUB_COM_TOKEN": "ghp_x"}))
	if err != nil || p.GitHubToken != "ghp_x" {
		t.Errorf("github token: %+v %v", p, err)
	}
	if c := httpClient(p); c == nil {
		t.Error("no client")
	}

	// GitHub: named, or implied by a GitHub token with no GitLab instance.
	p, err = platformFromEnv(envOf(map[string]string{"PINUP_GITHUB_TOKEN": "ghp_y"}))
	if err != nil || p.Kind != "github" || p.URL != "https://github.com" || p.Host != "github.com" || p.Token != "ghp_y" || p.Header != "" {
		t.Errorf("github implied: %+v %v", p, err)
	}
	if p.GitHubToken != "ghp_y" {
		t.Error("on github.com the platform token serves the github-* datasources too")
	}
	p, err = platformFromEnv(envOf(map[string]string{"PINUP_PLATFORM": "github", "PINUP_GITHUB_URL": "https://github.example/", "GITHUB_TOKEN": "ghp_z", "GITHUB_COM_TOKEN": "ghp_com"}))
	if err != nil || p.Kind != "github" || p.URL != "https://github.example" || p.Host != "github.example" || p.Token != "ghp_z" || p.GitHubToken != "ghp_com" {
		t.Errorf("github enterprise: %+v %v", p, err)
	}
	if _, err := platformFromEnv(envOf(map[string]string{"PINUP_PLATFORM": "github"})); err == nil {
		t.Error("github without a token must be refused")
	}
	if _, err := platformFromEnv(envOf(map[string]string{"PINUP_PLATFORM": "bitbucket"})); err == nil {
		t.Error("an unknown platform must be refused")
	}
	// A GitLab instance in the environment keeps GitLab the default even
	// beside a GitHub token (the estate's runner carries GITHUB_COM_TOKEN
	// for the github-* datasources).
	p, err = platformFromEnv(envOf(map[string]string{"CI_SERVER_URL": "https://git.example.org", "CI_JOB_TOKEN": "job", "GITHUB_TOKEN": "ghp_q"}))
	if err != nil || p.Kind != "gitlab" {
		t.Errorf("gitlab stays the default: %+v %v", p, err)
	}
}

func TestAskpassAnswersGitHubAsAccessToken(t *testing.T) {
	t.Setenv("PINUP_GITLAB_URL", "")
	t.Setenv("CI_SERVER_URL", "")
	t.Setenv("PINUP_GITLAB_TOKEN", "")
	t.Setenv("GITLAB_TOKEN", "")
	t.Setenv("CI_JOB_TOKEN", "")
	t.Setenv("PINUP_PLATFORM", "github")
	t.Setenv("PINUP_GITHUB_TOKEN", "ghp_x")
	var out strings.Builder
	if err := cmdAskpass([]string{"Username for 'https://github.com':"}, &out, io.Discard); err != nil || strings.TrimSpace(out.String()) != "x-access-token" {
		t.Errorf("username: %q %v", out.String(), err)
	}
	out.Reset()
	if err := cmdAskpass([]string{"Password for 'https://x-access-token@github.com':"}, &out, io.Discard); err != nil || strings.TrimSpace(out.String()) != "ghp_x" {
		t.Errorf("password: %q %v", out.String(), err)
	}
	out.Reset()
	if err := cmdAskpass([]string{"Password for 'https://x-access-token@gitlab.com':"}, &out, io.Discard); err == nil || out.Len() != 0 {
		t.Errorf("another host answered: %q %v", out.String(), err)
	}
}

func TestGitIdentityFromEnv(t *testing.T) {
	if _, _, err := gitIdentityFromEnv(envOf(map[string]string{"PINUP_GIT_NAME": "x"})); err == nil {
		t.Error("a missing email must be refused")
	}
	if _, _, err := gitIdentityFromEnv(envOf(map[string]string{"PINUP_GIT_NAME": "x", "PINUP_GIT_EMAIL": "x@y"})); err == nil {
		t.Error("an unset signing format must be refused, not read as unsigned")
	}
	_, s, err := gitIdentityFromEnv(envOf(map[string]string{"PINUP_GIT_NAME": "x", "PINUP_GIT_EMAIL": "x@y", "PINUP_SIGNING_FORMAT": "none"}))
	if err != nil || s.Format != "" {
		t.Errorf("explicit none: %+v %v", s, err)
	}
	if _, _, err := gitIdentityFromEnv(envOf(map[string]string{"PINUP_GIT_NAME": "x", "PINUP_GIT_EMAIL": "x@y", "PINUP_SIGNING_FORMAT": "ssh", "PINUP_SIGNING_KEY": "k"})); err == nil {
		t.Error("ssh without allowed signers must be refused")
	}
	_, s, err = gitIdentityFromEnv(envOf(map[string]string{"PINUP_GIT_NAME": "x", "PINUP_GIT_EMAIL": "x@y", "PINUP_SIGNING_FORMAT": "openpgp", "PINUP_SIGNING_KEY": "ABCD"}))
	if err != nil || s.Format != "openpgp" || s.Key != "ABCD" {
		t.Errorf("openpgp: %+v %v", s, err)
	}
}

func TestAskpassAnswersFromTheEnvironment(t *testing.T) {
	t.Setenv("PINUP_GITLAB_URL", "https://git.example.org")
	t.Setenv("PINUP_GITLAB_TOKEN", "glpat-x")
	var out strings.Builder
	if err := cmdAskpass([]string{"Username for 'https://git.example.org':"}, &out, io.Discard); err != nil || strings.TrimSpace(out.String()) != "oauth2" {
		t.Errorf("username: %q %v", out.String(), err)
	}
	out.Reset()
	if err := cmdAskpass([]string{"Password for 'https://oauth2@git.example.org':"}, &out, io.Discard); err != nil || strings.TrimSpace(out.String()) != "glpat-x" {
		t.Errorf("password: %q %v", out.String(), err)
	}
	// The group's GITLAB_TOKEN is in every CI job's environment now; the
	// job-token fallback is only reached without it.
	t.Setenv("PINUP_GITLAB_TOKEN", "")
	t.Setenv("GITLAB_TOKEN", "")
	t.Setenv("CI_JOB_TOKEN", "job")
	out.Reset()
	cmdAskpass([]string{"Username for 'https://git.example.org':"}, &out, io.Discard)
	if strings.TrimSpace(out.String()) != "gitlab-ci-token" {
		t.Errorf("job token username: %q", out.String())
	}
	// A prompt for any other host gets nothing: the token is the
	// instance's, whatever led git elsewhere.
	for _, prompt := range []string{"Password for 'https://oauth2@evil.example.net':", "Password for 'https://git.example.org.evil.net':", "Password:"} {
		out.Reset()
		if err := cmdAskpass([]string{prompt}, &out, io.Discard); err == nil || out.Len() != 0 {
			t.Errorf("%q answered: %q %v", prompt, out.String(), err)
		}
	}
}

// The instance rule reaches what the datasources call and nothing a
// repository configuration could aim it at.
func TestInstancePathsAdmitTheDatasourcesAndNothingElse(t *testing.T) {
	re := regexp.MustCompile(instancePaths)
	for _, p := range []string{
		// As the datasources build them: url.PathEscape(project), so a
		// project path is ONE segment on the wire. The pattern is matched
		// against EscapedPath for exactly this reason - the decoded form
		// has slashes in it and cannot be told from traversal.
		"/api/v4/projects/devops%2Fci-cd-components%2Flint-tools/releases",
		"/api/v4/projects/devops%2Fimages%2Fpinup/repository/tags",
		"/api/v4/projects/devops%2Frenovate-runner/repository/files/default.json/raw",
		"/api/v4/projects/790/packages/npm/@koh/x",
		"/api/v4/projects/1/packages",
		"/api/v4/group/1210/-/packages/composer/packages.json",
		"/api/v4/user",
		"/api/v4/personal_access_tokens/self",
	} {
		if !re.MatchString(p) {
			t.Errorf("%s must carry the token", p)
		}
	}
	// What this pattern does NOT decide: a dot segment appended AFTER an
	// admitted prefix (`.../releases/../../groups/5/variables`). The
	// suffix is deliberately open - a package path continues past
	// `packages`, a composer path past `composer` - so the pattern cannot
	// tell traversal from a legitimate tail. httpx.pathAllowed refuses any
	// path carrying a dot segment before this pattern is ever consulted;
	// the cases live there, in TestPathAllowedRefusesDotSegments...
	for _, p := range []string{
		"/api/v4/groups/1210/variables",
		"/api/v4/projects/826/variables",
		"/api/v4/projects/826/variables/PINUP_GITLAB_TOKEN",
		"/api/v4/users",
		"/api/v4/projects",
		"/api/v4/projects/826/members",
		"/api/v4/projects/826/pipelines",
		"/devops/images/pinup/-/raw/main/Containerfile",
		// Traversal THROUGH a wildcard: `.+` spanned `/`, so a path that
		// walked out and came back to an admitted suffix satisfied the
		// pattern. `[^/]+` is one segment and refuses it.
		"/api/v4/projects/1/../../groups/5/variables/releases",
		"/api/v4/group/1/../../projects/9/variables/-/packages/composer",
	} {
		if re.MatchString(p) {
			t.Errorf("%s must not carry the token", p)
		}
	}
}

// The rotation's targets: bare keys under --scope, keys with a scope of
// their own, and the shapes that are refused.
func TestParseTargets(t *testing.T) {
	got, err := parseTargets("PINUP_GITLAB_TOKEN, projects/826:PINUP_GITLAB_TOKEN,GITLAB_TOKEN", "groups/1210")
	if err != nil || len(got) != 3 || got[0].Scope != "groups/1210" || got[1].Scope != "projects/826" || got[1].Key != "PINUP_GITLAB_TOKEN" || got[2].Key != "GITLAB_TOKEN" {
		t.Errorf("got %+v %v", got, err)
	}
	for _, bad := range []string{"", "A", "users/1:A"} {
		if _, err := parseTargets(bad, ""); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
	var out, errw strings.Builder
	t.Setenv("PINUP_GITLAB_URL", "https://git.example.org")
	t.Setenv("PINUP_GITLAB_TOKEN", "glpat-x")
	t.Setenv("PINUP_READ_TOKEN", "")
	if err := cmdToken([]string{"rotate", "--variables", "projects/827:A", "--also", "PINUP_READ_TOKEN=projects/827:B"}, &out, &errw); err == nil || !strings.Contains(err.Error(), "not set in this environment") {
		t.Errorf("an --also token that is not in the environment: %v", err)
	}
}

// PINUP_APK_VIEWS adds native apk views over the public Wolfi default and
// may replace it; a malformed value or a view without a mirror is an
// error, not a silently empty index.
func TestApkViewsFromEnv(t *testing.T) {
	env := func(v string) func(string) string { return func(string) string { return v } }
	views, err := apkViews(env(""))
	if err != nil || len(views) != 1 || len(views["custom.wolfi"].Mirrors) != 1 {
		t.Fatalf("default views = %v, %v", views, err)
	}
	views, err = apkViews(env(`{"custom.corp-apk": {"mirrors": ["https://pkgs.example.test"]}, "custom.wolfi": {"mirrors": ["https://packages.wolfi.dev/os", "https://mirror.example.test"], "arches": ["x86_64"]}}`))
	if err != nil {
		t.Fatal(err)
	}
	if v := views["custom.corp-apk"]; len(v.Mirrors) != 1 || len(v.Arches) != 2 {
		t.Errorf("corp-apk = %+v; arches should default to both", v)
	}
	if v := views["custom.wolfi"]; len(v.Mirrors) != 2 || len(v.Arches) != 1 {
		t.Errorf("wolfi = %+v; the default view should be replaced", v)
	}
	for _, bad := range []string{`{"corp-apk": {"mirrors": ["x"]}}`, `{"custom.x": {}}`, `not json`} {
		if _, err := apkViews(env(bad)); err == nil {
			t.Errorf("%s: accepted", bad)
		}
	}
}

// PINUP_WITHDRAWN_IMAGES names the list of withdrawn image versions; it
// must be https - the platform token may ride on it - and unset means none.
func TestWithdrawnImagesFromEnv(t *testing.T) {
	env := func(v string) func(string) string {
		return func(k string) string {
			if k == "PINUP_WITHDRAWN_IMAGES" {
				return v
			}
			return ""
		}
	}
	const u = "https://git.example.test/api/v4/projects/708/packages/generic/withdrawn-images/1/withdrawn-images.json"
	o, err := datasourceOptions(platformEnv{}, env(u))
	if err != nil || o.WithdrawnImages != u {
		t.Errorf("options = %q, %v", o.WithdrawnImages, err)
	}
	if o, err := datasourceOptions(platformEnv{}, env("")); err != nil || o.WithdrawnImages != "" {
		t.Errorf("unset = %q, %v", o.WithdrawnImages, err)
	}
	if _, err := datasourceOptions(platformEnv{}, env("http://git.example.test/list.json")); err == nil {
		t.Error("a plain http list was accepted")
	}
}

// PINUP_WITHDRAWN_IMAGES_SCOPE names the registries or paths the list
// speaks for, comma-separated with blanks dropped; it means nothing
// without a list.
func TestWithdrawnImagesScopeFromEnv(t *testing.T) {
	env := func(list, scope string) func(string) string {
		return func(k string) string {
			switch k {
			case "PINUP_WITHDRAWN_IMAGES":
				return list
			case "PINUP_WITHDRAWN_IMAGES_SCOPE":
				return scope
			}
			return ""
		}
	}
	const u = "https://git.example.test/withdrawn-images.json"
	o, err := datasourceOptions(platformEnv{}, env(u, " registry.example.test/devops/images, ,registry.example.test/development "))
	if err != nil || !slices.Equal(o.WithdrawnImagesScope, []string{"registry.example.test/devops/images", "registry.example.test/development"}) {
		t.Errorf("scope = %q, %v", o.WithdrawnImagesScope, err)
	}
	if o, _ := datasourceOptions(platformEnv{}, env("", "registry.example.test")); o.WithdrawnImagesScope != nil {
		t.Errorf("a scope without a list = %q", o.WithdrawnImagesScope)
	}
}

// The allowlist a postUpgradeTasks command must match is the RUNNER's.
// resolveConfig resolves the repository's layer whenever the repository
// carries a configuration file, so reading allowedCommands back out of the
// resolved document handed a repository the list that polices it. Two
// locks: config.GlobalOnly strips the key from a repository's layer, and
// resolveConfig returns the runner's list separately.
func TestAllowedCommandsComeFromTheRunnerNotTheRepository(t *testing.T) {
	dir := t.TempDir()
	runner := filepath.Join(dir, "runner.json")
	if err := os.WriteFile(runner, []byte(`{"allowedCommands":["^composer update [^;&|]+$"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	repo := filepath.Join(dir, "repo")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	// The repository tries to authorise itself.
	if err := os.WriteFile(filepath.Join(repo, "renovate.json"), []byte(`{"allowedCommands":[".*"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, resolved, _, runnerAllowed, err := resolveConfig(repo, runner, "", "", preset.Builtin())
	if err != nil {
		t.Fatal(err)
	}
	if len(runnerAllowed) != 1 || runnerAllowed[0] != "^composer update [^;&|]+$" {
		t.Errorf("the runner's list is %q", runnerAllowed)
	}
	if got := stringList(resolved.Raw["allowedCommands"]); len(got) != 0 {
		t.Errorf("the repository's allowedCommands survived into the resolved document: %q", got)
	}
}

// The guard admits the instance and the registry whatever they resolve
// to, and the hosts PINUP_PRIVATE_HOSTS names; a URL is reduced to its
// host, and the list is empty without any of them.
func TestPrivateHostsFromEnv(t *testing.T) {
	env := map[string]string{
		"CI_SERVER_URL":       "https://git.example.org",
		"CI_REGISTRY":         "registry.example.org:5000",
		"PINUP_PRIVATE_HOSTS": " mirror.internal, apk.internal ,",
	}
	got := privateHosts(func(k string) string { return env[k] })
	want := []string{"git.example.org", "registry.example.org:5000", "mirror.internal", "apk.internal"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("privateHosts = %v, want %v", got, want)
	}
	if got := privateHosts(func(string) string { return "" }); len(got) != 0 {
		t.Errorf("nothing set: %v", got)
	}
}

// The key comes as PEM or as env://NAME; warn is the default once a key is
// set, require without a key is an error, and without a key nothing is
// verified.
func TestWithdrawnImagesSignatureFromEnv(t *testing.T) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, _ := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	pemKey := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
	priv384, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der384, _ := x509.MarshalPKIXPublicKey(&priv384.PublicKey)
	pemNext := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der384}))
	for name, tc := range map[string]struct {
		env      map[string]string
		wantKeys int
		wantMode dockerds.SignatureMode
		wantErr  string
	}{
		"nothing":      {map[string]string{}, 0, dockerds.SignatureOff, ""},
		"pem, default": {map[string]string{"PINUP_WITHDRAWN_IMAGES_PUBKEY": pemKey}, 1, dockerds.SignatureWarn, ""},
		// Rotation: the next key beside the current one, as its own slot or
		// as a second PEM block in the same value.
		"next slot":            {map[string]string{"PINUP_WITHDRAWN_IMAGES_PUBKEY": pemKey, "PINUP_WITHDRAWN_IMAGES_PUBKEY_NEXT": pemNext, "PINUP_WITHDRAWN_IMAGES_SIGNATURE": "require"}, 2, dockerds.SignatureRequire, ""},
		"next slot, env":       {map[string]string{"PINUP_WITHDRAWN_IMAGES_PUBKEY": "env://K", "K": pemKey, "PINUP_WITHDRAWN_IMAGES_PUBKEY_NEXT": "env://K_NEXT", "K_NEXT": pemNext}, 2, dockerds.SignatureWarn, ""},
		"next slot, env empty": {map[string]string{"PINUP_WITHDRAWN_IMAGES_PUBKEY": pemKey, "PINUP_WITHDRAWN_IMAGES_PUBKEY_NEXT": "env://K_NEXT", "K_NEXT": ""}, 1, dockerds.SignatureWarn, ""},
		"next slot, env unset": {map[string]string{"PINUP_WITHDRAWN_IMAGES_PUBKEY": pemKey, "PINUP_WITHDRAWN_IMAGES_PUBKEY_NEXT": "env://K_NEXT"}, 1, dockerds.SignatureWarn, ""},
		"next slot, bad":       {map[string]string{"PINUP_WITHDRAWN_IMAGES_PUBKEY": pemKey, "PINUP_WITHDRAWN_IMAGES_PUBKEY_NEXT": "garbage"}, 0, "", "PINUP_WITHDRAWN_IMAGES_PUBKEY_NEXT"},
		"two blocks":           {map[string]string{"PINUP_WITHDRAWN_IMAGES_PUBKEY": pemKey + pemNext}, 2, dockerds.SignatureWarn, ""},
		"next only":            {map[string]string{"PINUP_WITHDRAWN_IMAGES_PUBKEY_NEXT": pemNext, "PINUP_WITHDRAWN_IMAGES_SIGNATURE": "require"}, 1, dockerds.SignatureRequire, ""},
		"env reference":        {map[string]string{"PINUP_WITHDRAWN_IMAGES_PUBKEY": "env://COSIGN_PUBLIC_KEY", "COSIGN_PUBLIC_KEY": pemKey, "PINUP_WITHDRAWN_IMAGES_SIGNATURE": "require"}, 1, dockerds.SignatureRequire, ""},
		"env unset":            {map[string]string{"PINUP_WITHDRAWN_IMAGES_PUBKEY": "env://NOPE"}, 0, "", "not set"},
		"require, no key":      {map[string]string{"PINUP_WITHDRAWN_IMAGES_SIGNATURE": "require"}, 0, "", "needs PINUP_WITHDRAWN_IMAGES_PUBKEY"},
		"bad mode":             {map[string]string{"PINUP_WITHDRAWN_IMAGES_SIGNATURE": "maybe"}, 0, "", "none of"},
		"bad key":              {map[string]string{"PINUP_WITHDRAWN_IMAGES_PUBKEY": "garbage"}, 0, "", "PINUP_WITHDRAWN_IMAGES_PUBKEY"},
		"off with key":         {map[string]string{"PINUP_WITHDRAWN_IMAGES_PUBKEY": pemKey, "PINUP_WITHDRAWN_IMAGES_SIGNATURE": "off"}, 1, dockerds.SignatureOff, ""},
	} {
		keys, mode, err := withdrawnImagesSignature(func(k string) string { return tc.env[k] })
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Errorf("%s: err = %v, want %q", name, err, tc.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		if len(keys) != tc.wantKeys || mode != tc.wantMode {
			t.Errorf("%s: keys=%d mode=%q, want keys=%d mode=%q", name, len(keys), mode, tc.wantKeys, tc.wantMode)
		}
	}
}
