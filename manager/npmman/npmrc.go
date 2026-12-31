// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package npmman

import (
	"net/url"
	"strings"
)

// ScopeRegistries maps an npm scope ("@tenant-a") to the registry an
// .npmrc sends its packages to, without a trailing slash.
//
// npm, pnpm and yarn 1 install a scoped package from the registry its
// scope's `@scope:registry=` line names; pinup looking the same package up
// at registry.npmjs.org asks a registry that has never heard of it. Measured
// 2026-12-31: two repositories whose Build/.npmrc points @-scoped packages
// at a GitLab project's npm endpoint got a 404 for every one of them.
type ScopeRegistries map[string]string

// For is the registry the scope of pkg names, if any: "@scope/name" is
// looked up under "@scope"; an unscoped name never matches.
func (s ScopeRegistries) For(pkg string) (string, bool) {
	scope, _, ok := strings.Cut(pkg, "/")
	if !ok || !strings.HasPrefix(scope, "@") {
		return "", false
	}
	reg, ok := s[scope]
	return reg, ok
}

// ReadNpmrcRegistries reads the `@scope:registry=<url>` lines of an
// .npmrc. A later line for the same scope wins, as in npm's own reading.
//
// Only what is needed to address the lookup is taken, and only what is
// safe to take:
//
//   - a value that interpolates the environment (`${...}`) is skipped:
//     pinup does not have the project's environment, and guessing a URL is
//     worse than looking in the default place;
//   - a URL that is not http(s) with a host, or that carries userinfo, is
//     skipped - a credential never leaves the file through this path;
//   - the default `registry=` line is not read: it would move every
//     unscoped lookup, which is a change this reader is not meant to make;
//   - nothing else is read, the `//host/:_authToken` lines least of all.
//     Whether a request carries a token stays the host rules' decision.
//
// Comments start a line with # or ;, or follow an unquoted value; a value
// in quotes is unquoted.
func ReadNpmrcRegistries(npmrc []byte) ScopeRegistries {
	out := ScopeRegistries{}
	for line := range strings.Lines(string(npmrc)) {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' || line[0] == ';' {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		scope, ok := strings.CutSuffix(strings.TrimSpace(key), ":registry")
		if !ok || !validScope(scope) {
			continue
		}
		reg, ok := registryValue(value)
		if !ok {
			continue
		}
		out[scope] = reg
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// validScope is "@" and a name without a separator in it.
func validScope(scope string) bool {
	if len(scope) < 2 || scope[0] != '@' {
		return false
	}
	return !strings.ContainsAny(scope[1:], "/@: \t\"'")
}

// registryValue unquotes value, or cuts an unquoted one at a comment, and
// returns it as a registry base URL when it is one pinup may address.
func registryValue(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if n := len(value); n >= 2 && (value[0] == '"' || value[0] == '\'') && value[n-1] == value[0] {
		value = value[1 : n-1]
	} else if i := strings.IndexAny(value, "#;"); i >= 0 {
		value = value[:i]
	}
	value = strings.TrimSpace(value)
	if value == "" || strings.Contains(value, "${") {
		return "", false
	}
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" || u.User != nil {
		return "", false
	}
	return strings.TrimRight(value, "/"), true
}
