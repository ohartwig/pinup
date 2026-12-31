// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package npmman

import (
	"maps"
	"testing"
)

// The Build/.npmrc of the two repositories that 404'd at registry.npmjs.org
// (2026-12-31), and the shapes npm accepts besides it. What must never come
// out: a token, an interpolated URL, a URL with userinfo, the default
// registry.
func TestAnNpmrcNamesItsScopeRegistries(t *testing.T) {
	for _, tc := range []struct {
		name, npmrc string
		want        ScopeRegistries
	}{
		{"the trigger case", "@tenant-a:registry=https://git.example/api/v4/projects/743/packages/npm/\n",
			ScopeRegistries{"@tenant-a": "https://git.example/api/v4/projects/743/packages/npm"}},
		{"beside a release age and a token", "@tenant-a:registry=https://git.example/npm/\n//git.example/npm/:_authToken=not-a-token\nmin-release-age=7\n",
			ScopeRegistries{"@tenant-a": "https://git.example/npm"}},
		{"whitespace, quotes, comments", "  # scopes\n; old: @old:registry=https://old.example/\n @tenant-a:registry = \"https://a.example/npm/\" \n@tenant-b:registry='https://b.example/npm'\n@tenant-c:registry=https://c.example/npm/ ; inline\n",
			ScopeRegistries{"@tenant-a": "https://a.example/npm", "@tenant-b": "https://b.example/npm", "@tenant-c": "https://c.example/npm"}},
		{"several, the later line wins", "@tenant-a:registry=https://one.example/\n@tenant-b:registry=https://b.example/\n@tenant-a:registry=https://two.example/\n",
			ScopeRegistries{"@tenant-a": "https://two.example", "@tenant-b": "https://b.example"}},
		{"plaintext is read, for advise to report", "@tenant-a:registry=http://a.example/npm/\n",
			ScopeRegistries{"@tenant-a": "http://a.example/npm"}},
		{"environment interpolation is skipped", "@tenant-a:registry=${NPM_REGISTRY}\n@tenant-b:registry=https://${HOST}/npm/\n", nil},
		{"userinfo is skipped", "@tenant-a:registry=https://user:pass@a.example/npm/\n", nil},
		{"not a URL", "@tenant-a:registry=git.example/npm\n@tenant-b:registry=file:///tmp/npm\n@tenant-c:registry=\n", nil},
		{"the default registry is not read", "registry=https://mirror.example/npm/\n", nil},
		{"auth lines are not registries", "//a.example/npm/:_authToken=secret\n_authToken=secret\n@tenant-a:_authToken=secret\n", nil},
		{"not a scope", "tenant-a:registry=https://a.example/\n@:registry=https://a.example/\n@a/b:registry=https://a.example/\n", nil},
		{"commented out", "# @tenant-a:registry=https://a.example/\n; @tenant-b:registry=https://b.example/\n", nil},
		{"empty", "", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := ReadNpmrcRegistries([]byte(tc.npmrc))
			if !maps.Equal(got, tc.want) {
				t.Errorf("got %v, want %v", got, tc.want)
			}
			for _, reg := range got {
				if reg == "" {
					t.Errorf("an empty registry in %v", got)
				}
			}
		})
	}
}

// Only a scoped package takes its scope's registry; an unscoped one, or
// one of another scope, keeps the default.
func TestAScopeRegistryAppliesToItsScopeAlone(t *testing.T) {
	regs := ScopeRegistries{"@tenant-a": "https://a.example/npm"}
	for _, tc := range []struct {
		pkg, want string
		ok        bool
	}{
		{"@tenant-a/consent-core", "https://a.example/npm", true},
		{"@tenant-b/consent-core", "", false},
		{"left-pad", "", false},
		{"@tenant-a", "", false},
	} {
		got, ok := regs.For(tc.pkg)
		if got != tc.want || ok != tc.ok {
			t.Errorf("For(%q) = %q, %t; want %q, %t", tc.pkg, got, ok, tc.want, tc.ok)
		}
	}
	if got, ok := ScopeRegistries(nil).For("@tenant-a/x"); ok || got != "" {
		t.Errorf("a nil map answered %q", got)
	}
}
