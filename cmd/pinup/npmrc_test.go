// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ohartwig/pinup/lookup"
	"github.com/ohartwig/pinup/model"
)

// registryDS answers every npm package and records the registry each one
// was asked at, "" for the datasource's default.
type registryDS struct {
	mu    sync.Mutex
	asked map[string]string
}

func (d *registryDS) Name() string              { return "npm" }
func (d *registryDS) DefaultVersioning() string { return "npm" }
func (d *registryDS) Releases(_ context.Context, ref lookup.Ref) (*model.ReleaseSet, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	reg := ""
	if len(ref.RegistryURLs) > 0 {
		reg = ref.RegistryURLs[0]
	}
	d.asked[ref.PackageName] = reg
	return &model.ReleaseSet{Releases: []model.Release{{Version: "1.0.0", Timestamp: day("2026-01-01")}}}, nil
}

// Two repositories on 2026-12-31: Build/package.json depends on a package
// of the project's own scope, and Build/.npmrc names the GitLab project
// registry that scope installs from. pinup asked registry.npmjs.org and got
// a 404 for it. The scope's line now decides where its packages are looked
// up - from the manifest's directory or the nearest ancestor - and nothing
// else moves: an unscoped package and another scope stay at the default,
// a rule's registryUrls still wins, and the token line is never a registry.
func TestAnNpmrcScopeRegistryIsWhereItsPackagesAreLookedUp(t *testing.T) {
	const project = "https://git.example/api/v4/projects/743/packages/npm"
	const rule = "https://rule.example/npm/"
	npmrc := "@tenant-a:registry=" + project + "/\n//git.example/api/v4/projects/743/packages/npm/:_authToken=${CI_JOB_TOKEN}\n"
	manifest := `{"name":"consent","dependencies":{"@tenant-a/consent-core":"1.0.0","@tenant-a/pinned-elsewhere":"1.0.0","@tenant-b/other":"1.0.0","left-pad":"1.0.0"}}`
	cfg := `{"extends": ["local>devops/renovate-runner"], "packageRules": [{"matchDatasources": ["npm"], "matchPackageNames": ["@tenant-a/pinned-elsewhere"], "registryUrls": ["` + rule + `"]}]}`
	moved := map[string]string{"@tenant-a/consent-core": project, "@tenant-a/pinned-elsewhere": rule, "@tenant-b/other": "", "left-pad": ""}
	unmoved := map[string]string{"@tenant-a/consent-core": "", "@tenant-a/pinned-elsewhere": rule, "@tenant-b/other": "", "left-pad": ""}
	for _, tc := range []struct {
		name     string
		manifest string
		files    map[string]string
		want     map[string]string
	}{
		{"Build/.npmrc beside Build/package.json", "Build/package.json", map[string]string{"Build/.npmrc": npmrc}, moved},
		{"the root's .npmrc, the manifest at the root", "package.json", map[string]string{".npmrc": npmrc}, moved},
		{"the root's .npmrc, the manifest below it", "Build/package.json", map[string]string{".npmrc": npmrc}, moved},
		{"the nearest .npmrc, not the root's", "Build/package.json", map[string]string{".npmrc": "@tenant-a:registry=https://root.example/npm/\n", "Build/.npmrc": npmrc}, moved},
		{"no .npmrc", "Build/package.json", nil, unmoved},
		{"an .npmrc without scopes", "Build/package.json", map[string]string{"Build/.npmrc": "registry=https://mirror.example/npm/\nmin-release-age=1\n"}, unmoved},
		{"an interpolated registry", "Build/package.json", map[string]string{"Build/.npmrc": "@tenant-a:registry=${NPM_REGISTRY}\n"}, unmoved},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			write := func(name, body string) {
				if err := os.MkdirAll(filepath.Dir(filepath.Join(root, name)), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			write(tc.manifest, manifest)
			for name, body := range tc.files {
				write(name, body)
			}
			write("renovate.json", cfg)
			ds := &registryDS{asked: map[string]string{}}
			opts := treeOptions(t, root, "development/consent", time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC))
			opts.Datasources["npm"] = ds
			plan, err := whatif(context.Background(), opts)
			if err != nil {
				t.Fatal(err)
			}
			if !maps.Equal(ds.asked, tc.want) {
				t.Errorf("asked at %v, want %v", ds.asked, tc.want)
			}
			for _, d := range plan.Deps {
				if d.DepName == "@tenant-a/consent-core" && tc.want[d.DepName] != "" && (len(d.RegistryURLs) != 1 || d.RegistryURLs[0] != project) {
					t.Errorf("the plan records %s at %v, want %s", d.DepName, d.RegistryURLs, project)
				}
			}
		})
	}
}

// What scopeRegistry leaves alone: a dependency a manager's registryUrls
// already addressed, a skipped one, one another datasource looks up.
func TestAScopeRegistryDoesNotOverrideWhatIsAlreadyDecided(t *testing.T) {
	regs := map[string]string{"@tenant-a": "https://a.example/npm"}
	for _, tc := range []struct {
		name string
		dep  model.Dependency
		want []string
	}{
		{"scoped", model.Dependency{DepName: "@tenant-a/x", Datasource: "npm"}, []string{"https://a.example/npm"}},
		{"scoped by its package name", model.Dependency{DepName: "x", PackageName: "@tenant-a/x", Datasource: "npm"}, []string{"https://a.example/npm"}},
		{"a manager's registryUrls", model.Dependency{DepName: "@tenant-a/x", Datasource: "npm", RegistryURLs: []string{"https://manager.example/"}}, []string{"https://manager.example/"}},
		{"skipped", model.Dependency{DepName: "@tenant-a/x", Datasource: "npm", SkipReason: "unversioned"}, nil},
		{"another datasource", model.Dependency{DepName: "@tenant-a/x", Datasource: "node-version"}, nil},
		{"unscoped", model.Dependency{DepName: "left-pad", Datasource: "npm"}, nil},
	} {
		got := scopeRegistry(regs, tc.dep).RegistryURLs
		if len(got) != len(tc.want) || (len(got) == 1 && got[0] != tc.want[0]) {
			t.Errorf("%s: %v, want %v", tc.name, got, tc.want)
		}
	}
}
