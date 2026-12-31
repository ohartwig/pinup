// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"github.com/ohartwig/pinup/manager/npmman"
	"github.com/ohartwig/pinup/model"
)

// npmrcRegistries is the scope registries of the .npmrc governing an npm
// manifest - the one in its directory or the nearest ancestor's, the same
// file readReleaseAgeFloor reads its release ages from. Another manager's
// manifest has none.
func npmrcRegistries(root, manifest, manager string) npmman.ScopeRegistries {
	if manager != "npm" {
		return nil
	}
	if _, raw, ok := nearest(root, manifest, ".npmrc"); ok {
		return npmman.ReadNpmrcRegistries(raw)
	}
	return nil
}

// scopeRegistry points a scoped npm dependency at the registry its
// project's .npmrc names for its scope, where nothing else has named one:
// the package manager installs it from there, so that is where its
// releases are. Measured 2026-12-31: two repositories whose Build/.npmrc
// sends one scope to a GitLab project's npm endpoint had every lookup of
// that scope 404 at registry.npmjs.org.
//
// It runs before the rules, so the configuration keeps the last word: a
// manager's registryUrls is already on the dependency and left alone, a
// packageRules registryUrls replaces this one, and overrideDatasource
// clears it. The URL is the repository's own, as a registryUrls in its
// renovate.json would be; whether a request to it carries a token stays
// the host rules' decision, and no token is read from the .npmrc.
func scopeRegistry(regs npmman.ScopeRegistries, d model.Dependency) model.Dependency {
	if len(regs) == 0 || d.Datasource != "npm" || d.SkipReason != "" || len(d.RegistryURLs) > 0 {
		return d
	}
	name := d.PackageName
	if name == "" {
		name = d.DepName
	}
	if reg, ok := regs.For(name); ok {
		d.RegistryURLs = []string{reg}
	}
	return d
}
