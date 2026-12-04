// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

// Package dockerds implements the docker datasource against the Docker
// Registry HTTP API V2 and its token authentication extension. Both are
// public specifications (distribution/distribution and
// distribution/distribution/blob/main/docs/spec/auth/token.md); nothing here
// is derived from Renovate's implementation.
//
// The package name is a registry image reference - "alpine",
// "ghcr.io/oras-project/oras", "registry.ole-hartwig.eu/devops/ci-mirrors/alpine"
// - and Parse works out which host serves it and what the repository path is
// on that host. Docker Hub is the special case: an image with no host segment,
// or an explicit "docker.io", resolves to registry-1.docker.io, and a
// single-segment name gets the implicit "library/" namespace.
//
// # Why this package does not use httpx
//
// httpx.Client is built for static, per-host credentials attached before the
// first request. The registry protocol here is the opposite: every request
// may need a bearer token that is minted per (registry, repository) scope by
// a THIRD host (the "realm") named in a 401 challenge, cached for the life of
// the datasource, and never valid for a different repository. httpx has no
// hook for "attach this header, computed after inspecting the previous
// response, to this one request" - Client.Get takes no headers beyond the
// fixed ReqOptions. Rather than bend httpx to a shape it was not designed for,
// this package takes an http.RoundTripper directly (so tests can still use
// fake/harness) and does its own minimal, context-aware GET.
//
// # Withdrawn image versions
//
// An installation may publish the image versions it has withdrawn - a
// fixable vulnerability the newest tag of the series no longer carries
// (koh gitlab-housekeeping withdrawn-images.json, 2026-09-29):
//
//	{"version":1,"withdrawn":[{"image":"registry.ole-hartwig.eu/devops/images/crowdsec",
//	  "version":"2.8.6","digest":"sha256:...","ids":["CVE-2026-32286"],
//	  "replacement":"2.8.9","reason":"...","date":"2026-09-29T00:00:00Z","source":"auto"}]}
//
// WithWithdrawals names that list. A withdrawn tag leaves the releases and
// is reported in ReleaseSet.Withdrawn, from where the run moves a
// dependency still on it the way it moves one off an apk version withdrawn
// by its repository. The list is plain HTTPS through the shared client, so
// a list on the instance is read with the platform token's host rule.
package dockerds

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	_ "crypto/sha512" // registers SHA-384 and SHA-512 for crypto.Hash
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"

	"github.com/ohartwig/pinup/httpx"
	"github.com/ohartwig/pinup/lookup"
	"github.com/ohartwig/pinup/model"
)

// Name is the datasource name dependencies and rules refer to.
const Name = "docker"

// dockerHubRegistry is where an image with no explicit registry host lives.
// "docker.io" itself is never dialled directly - it is the human-facing
// alias, registry-1.docker.io is the API host it resolves to.
const dockerHubRegistry = "https://registry-1.docker.io"

// manifestAccept lists every manifest media type Digest is willing to accept,
// broadest (multi-arch index) first, in the order the registry HTTP API V2
// spec recommends offering them.
const manifestAccept = "application/vnd.oci.image.index.v1+json, " +
	"application/vnd.docker.distribution.manifest.list.v2+json, " +
	"application/vnd.oci.image.manifest.v1+json, " +
	"application/vnd.docker.distribution.manifest.v2+json"

// pageSize is the number of tags requested per page. The registry may return
// fewer (or paginate internally regardless), which is exactly what the tests
// exercise.
const pageSize = 1000

// Credentials resolves HTTP basic auth for a token realm. It is called
// with the registry that issued the challenge and the realm it named, so
// the caller can bind the credential to its own registry: a registry a
// repository configuration names can otherwise name the instance's realm
// with a scope of its choosing and receive a token for it (review S5,
// 2026-09-13). A false ok means "ask anonymously", which is the normal
// case for Docker Hub and ghcr.io.
type Credentials func(registryHost string, realm *url.URL) (user, pass string, ok bool)

// The registry host is the bare host of the registry URL the lookup used
// ("registry.example.org"), the realm is the URL the challenge named.

// tokenKey is the cache identity for a bearer token: a token minted for one
// repository's scope must never be replayed against another, so the cache is
// keyed on both, not on the registry alone.
type tokenKey struct {
	registry   string
	repository string
}

// Datasource implements lookup.Datasource against the Docker Registry HTTP
// API V2.
type Datasource struct {
	hc          *http.Client
	credentials Credentials

	mu     sync.Mutex
	tokens map[tokenKey]string

	// The withdrawal list, when one is named: fetched once per process,
	// under its own lock so a slow list never holds up the token cache.
	listMu     sync.Mutex
	listClient *httpx.Client
	listURL    string
	listRead   bool
	listByImg  map[string][]model.Withdrawal
	listErr    error
	// listKeys verify the detached signature published beside the list
	// (<url>.sig, a cosign sign-blob signature: base64 of an ECDSA
	// signature over the file's digest, SHA-256 for a P-256 key, SHA-384
	// for P-384); any one of them verifying is enough, so a key rotation
	// can carry the current and the next key at once. listSig says what a
	// missing or failed signature means. No key means the list is taken on
	// trust.
	listKeys []*ecdsa.PublicKey
	listSig  SignatureMode
	listWarn string
	// listHosts are the registries the list names images on: the
	// installation's own. Its list speaks for every image there, withdrawn
	// or not, and for none elsewhere.
	listHosts map[string]bool
	// listScope are the registries, or registry paths, the installation
	// declares its list speaks for, whether it names an image there or not
	// (WithWithdrawalScope). An empty list - nothing withdrawn - names no
	// host, and without a scope it would speak for no image at all.
	listScope []string
}

// WithWithdrawals makes Releases leave out the tags the list at url
// withdraws and report them in ReleaseSet.Withdrawn. The list is fetched
// once, through client; a 404 means nothing is withdrawn, any other
// failure is ReleaseSet.WithdrawnErr - a warning, never a failed lookup.
func (d *Datasource) WithWithdrawals(client *httpx.Client, url string) *Datasource {
	d.listClient, d.listURL = client, url
	return d
}

// SignatureMode says what a withdrawal list without a verifiable
// signature means to the run.
type SignatureMode string

const (
	// SignatureOff takes the list on trust: no signature is fetched.
	SignatureOff SignatureMode = "off"
	// SignatureWarn uses the list and records the doubt as
	// ReleaseSet.WithdrawnWarn: the run says so and plans with it.
	SignatureWarn SignatureMode = "warn"
	// SignatureRequire refuses the list: ReleaseSet.WithdrawnErr, nothing
	// withdrawn, the run plans as it did before there was a list.
	SignatureRequire SignatureMode = "require"
)

// WithWithdrawalSignature makes the list's detached signature (<url>.sig,
// as build-provenance's sign-artifact publishes it) count: verified with
// key, a signature that is missing or does not verify means what mode
// says. The list drives the security fast path - its own branch, no age,
// no schedule, automerge - so who may publish it is the trust question;
// the signature answers it with the installation's signing key rather
// than with whoever may write the package (AUD-007).
//
// Several keys are a rotation: the signature counts when any of them
// verifies it, so the verifier can accept the next key before the signer
// moves to it, and the signer flips in one step. nil keys are skipped.
func (d *Datasource) WithWithdrawalSignature(keys []*ecdsa.PublicKey, mode SignatureMode) *Datasource {
	d.listKeys = nil
	for _, k := range keys {
		if k != nil {
			d.listKeys = append(d.listKeys, k)
		}
	}
	d.listSig = mode
	return d
}

// ParsePublicKeys reads one or more PEM-encoded ECDSA public keys from
// one text, one after the other, the way a rotation carries the current
// and the next key in a single variable. Text outside the PEM blocks is
// ignored; no block at all, or any block that is not an ECDSA public key,
// is an error.
func ParsePublicKeys(pemText string) ([]*ecdsa.PublicKey, error) {
	var keys []*ecdsa.PublicKey
	rest := []byte(strings.TrimSpace(pemText))
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		key, err := publicKeyFromBlock(block)
		if err != nil {
			return nil, fmt.Errorf("key %d: %w", len(keys)+1, err)
		}
		keys = append(keys, key)
	}
	if len(keys) == 0 {
		return nil, errors.New("not a PEM block")
	}
	return keys, nil
}

// ParsePublicKey reads a PEM-encoded ECDSA public key, the form cosign
// writes and the signing templates publish as COSIGN_PUBLIC_KEY.
func ParsePublicKey(pemText string) (*ecdsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(strings.TrimSpace(pemText)))
	if block == nil {
		return nil, errors.New("not a PEM block")
	}
	return publicKeyFromBlock(block)
}

func publicKeyFromBlock(block *pem.Block) (*ecdsa.PublicKey, error) {
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	key, ok := pub.(*ecdsa.PublicKey)
	if !ok {
		return nil, fmt.Errorf("%T is not an ECDSA public key", pub)
	}
	return key, nil
}

// verifySignature checks a cosign sign-blob signature (base64 of the
// ASN.1 ECDSA signature over the body's digest) against the keys; one
// key verifying is enough.
//
// The digest follows the key's curve, as cosign and AWS KMS pick it: a
// P-256 key signs SHA-256, a P-384 key SHA-384 (KMS offers ECC_NIST_P384
// only with ECDSA_SHA_384), a P-521 key SHA-512. Until 2026-12 this was
// SHA-256 for every key, which no P-384 signature can satisfy: ECDSA
// truncates a short digest rather than rejecting it, so the mismatch shows
// as "does not verify", never as an error.
func verifySignature(keys []*ecdsa.PublicKey, body, sig []byte) error {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
	if err != nil {
		return fmt.Errorf("signature is not base64: %w", err)
	}
	for _, key := range keys {
		h, err := hashForCurve(key.Curve)
		if err != nil {
			continue
		}
		hh := h.New()
		hh.Write(body)
		if ecdsa.VerifyASN1(key, hh.Sum(nil), raw) {
			return nil
		}
	}
	if len(keys) == 1 {
		return errors.New("signature does not verify against the configured public key")
	}
	return fmt.Errorf("signature does not verify against any of the %d configured public keys", len(keys))
}

// hashForCurve is the digest an ECDSA key of that curve signs: the one
// cosign's signer and verifier and AWS KMS use for it.
func hashForCurve(c elliptic.Curve) (crypto.Hash, error) {
	switch c {
	case elliptic.P256():
		return crypto.SHA256, nil
	case elliptic.P384():
		return crypto.SHA384, nil
	case elliptic.P521():
		return crypto.SHA512, nil
	}
	return 0, fmt.Errorf("unsupported curve %v", c.Params().Name)
}

// checkListSignature fetches and verifies the list's signature once the
// list itself is read; it returns the error a refusal means, and records
// a warning instead when the mode says so.
func (d *Datasource) checkListSignature(ctx context.Context, body []byte) error {
	if len(d.listKeys) == 0 || d.listSig == "" || d.listSig == SignatureOff {
		return nil
	}
	sigURL := d.listURL + ".sig"
	var problem error
	resp, err := d.listClient.Get(ctx, sigURL, httpx.ReqOptions{})
	switch {
	case err != nil:
		problem = fmt.Errorf("signature %s: %w", sigURL, err)
	default:
		if err := verifySignature(d.listKeys, body, resp.Body); err != nil {
			problem = fmt.Errorf("signature %s: %w", sigURL, err)
		}
	}
	if problem == nil {
		return nil
	}
	if d.listSig == SignatureRequire {
		return problem
	}
	d.listWarn = fmt.Sprintf("withdrawn images list %s: %v", d.listURL, problem)
	return nil
}

// WithWithdrawalScope declares the registries, or registry paths
// ("registry.example.org" or "registry.example.org/group/images"), the
// withdrawal list speaks for besides the hosts it names images on. Every
// image there carries the list as its withdrawal list, even while the list
// withdraws nothing - an empty list is still the installation's word that
// none of its images is withdrawn. An image outside the scope and on no
// host the list names keeps none.
func (d *Datasource) WithWithdrawalScope(scope []string) *Datasource {
	for _, s := range scope {
		s = strings.Trim(strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(s), "https://"), "http://"), "/")
		if s != "" {
			d.listScope = append(d.listScope, s)
		}
	}
	return d
}

// withdrawnImages is withdrawn-images.json as an installation publishes it.
type withdrawnImages struct {
	Version   int `json:"version"`
	Withdrawn []struct {
		model.Withdrawal `json:",inline"`
		Image            string `json:"image"`
	} `json:"withdrawn"`
}

// imageKey is a registry image without scheme or tag: the form the list
// names an image in.
func imageKey(registry, repository string) string {
	host := strings.TrimPrefix(strings.TrimPrefix(registry, "https://"), "http://")
	return strings.TrimRight(host, "/") + "/" + strings.Trim(repository, "/")
}

func (d *Datasource) withdrawals(ctx context.Context) (map[string][]model.Withdrawal, error) {
	d.listMu.Lock()
	defer d.listMu.Unlock()
	if d.listRead {
		return d.listByImg, d.listErr
	}
	d.listRead = true
	d.listByImg = map[string][]model.Withdrawal{}
	resp, err := d.listClient.Get(ctx, d.listURL, httpx.ReqOptions{})
	if se, ok := errors.AsType[*httpx.StatusError](err); ok && se.StatusCode == http.StatusNotFound {
		return d.listByImg, nil
	}
	if err != nil {
		d.listErr = fmt.Errorf("withdrawn images list %s: %w", d.listURL, err)
		return nil, d.listErr
	}
	if err := d.checkListSignature(ctx, resp.Body); err != nil {
		d.listErr = fmt.Errorf("withdrawn images list %s: %w", d.listURL, err)
		return nil, d.listErr
	}
	var list withdrawnImages
	if err := json.Unmarshal(resp.Body, &list); err != nil {
		d.listErr = fmt.Errorf("withdrawn images list %s: %w", d.listURL, err)
		return nil, d.listErr
	}
	if list.Version != 1 {
		d.listErr = fmt.Errorf("withdrawn images list %s: version %d, this pinup reads 1", d.listURL, list.Version)
		return nil, d.listErr
	}
	for _, e := range list.Withdrawn {
		if e.Image == "" || e.Version == "" {
			continue
		}
		key := strings.TrimSuffix(imageKey(e.Image, ""), "/")
		d.listByImg[key] = append(d.listByImg[key], e.Withdrawal)
		if host, _, ok := strings.Cut(key, "/"); ok {
			if d.listHosts == nil {
				d.listHosts = map[string]bool{}
			}
			d.listHosts[host] = true
		}
	}
	return d.listByImg, nil
}

// speaksFor reports whether the list speaks for an image: it names images
// on the image's host, or the image lies in the declared scope.
func (d *Datasource) speaksFor(registry, repository string) bool {
	d.listMu.Lock()
	defer d.listMu.Unlock()
	key := imageKey(registry, repository)
	host, _, _ := strings.Cut(key, "/")
	if d.listHosts[host] {
		return true
	}
	for _, s := range d.listScope {
		if key == s || strings.HasPrefix(key, s+"/") {
			return true
		}
	}
	return false
}

// New returns a Datasource that dials the registry (and any token realm)
// through transport. A nil transport means http.DefaultTransport; credentials
// may be nil, meaning every realm is asked anonymously.
func New(transport http.RoundTripper, credentials Credentials) *Datasource {
	if transport == nil {
		transport = http.DefaultTransport
	}
	return &Datasource{
		hc:          &http.Client{Transport: transport},
		credentials: credentials,
		tokens:      make(map[tokenKey]string),
	}
}

func (d *Datasource) Name() string { return Name }

// DefaultVersioning is "docker": tags do not follow semver, and the estate's
// versioning/docker scheme (leading numbers plus a reverse-ordered
// compatibility suffix) is what every image tag in the fixtures actually
// needs.
func (d *Datasource) DefaultVersioning() string { return "docker" }

// Parse splits an image reference into the registry that serves it and the
// repository path on that registry. It has no knowledge of a Ref's
// RegistryURLs override - that is applied by the caller, on top of this.
//
// The rule, in the order it is applied:
//
//  1. No "/" at all ("alpine"): Docker Hub, with the implicit "library/"
//     namespace official images live under.
//  2. The first segment looks like a host - it contains "." or ":", or is
//     exactly "localhost" - so it names a registry. "docker.io" is folded to
//     the real API host; every other host is used as given.
//  3. Otherwise the whole name is a Docker Hub repository that already
//     carries its own namespace ("binwiederhier/ntfy"): no host segment to
//     strip, no "library/" to add.
func Parse(name string) (registry, repository string) {
	first, rest, hasSlash := strings.Cut(name, "/")
	if !hasSlash {
		return dockerHubRegistry, "library/" + name
	}
	if looksLikeHost(first) {
		if strings.EqualFold(first, "docker.io") {
			return dockerHubRegistry, rest
		}
		return "https://" + first, rest
	}
	return dockerHubRegistry, name
}

func looksLikeHost(segment string) bool {
	return strings.ContainsAny(segment, ".:") || segment == "localhost"
}

// resolve applies a Ref's registry override, if any, on top of Parse.
func resolve(ref lookup.Ref) (registry, repository string) {
	registry, repository = Parse(ref.PackageName)
	if len(ref.RegistryURLs) > 0 && ref.RegistryURLs[0] != "" {
		registry = ref.RegistryURLs[0]
	}
	return strings.TrimRight(registry, "/"), repository
}

// Releases lists every tag a repository currently has. The registry API
// carries no timestamp for a tag, so every Release's Timestamp is left zero -
// inventing one would misrepresent what is actually known, and the planner
// already has a defined fallback (TimeUnknown) for exactly this case.
func (d *Datasource) Releases(ctx context.Context, ref lookup.Ref) (*model.ReleaseSet, error) {
	registry, repository := resolve(ref)

	tags, err := d.listTags(ctx, registry, repository)
	if err != nil {
		return nil, err
	}

	rs := &model.ReleaseSet{
		PackageName: ref.PackageName,
		Datasource:  Name,
		RegistryURL: registry,
	}
	seen := make(map[string]bool, len(tags))
	for _, t := range tags {
		if seen[t] {
			continue
		}
		seen[t] = true
		rs.Releases = append(rs.Releases, model.Release{Version: t})
	}
	if d.listURL == "" {
		return rs, nil
	}
	list, err := d.withdrawals(ctx)
	if err != nil {
		rs.WithdrawnErr = err.Error()
		return rs, nil
	}
	if d.speaksFor(registry, repository) {
		rs.WithdrawalList = d.listURL
	}
	rs.WithdrawnWarn = d.listWarn
	if ws := list[imageKey(registry, repository)]; len(ws) > 0 {
		gone := make(map[string]bool, len(ws))
		for _, w := range ws {
			gone[w.Version] = true
		}
		rs.Withdrawn = ws
		rs.Releases = slices.DeleteFunc(rs.Releases, func(r model.Release) bool { return gone[r.Version] })
	}
	return rs, nil
}

// Digest fetches the content digest of one tag. It is deliberately not
// called from Releases: a manifest request per tag would turn one lookup
// into hundreds against a repository with a long tag history. Callers ask
// for the digest of the one tag they are about to pin.
func (d *Datasource) Digest(ctx context.Context, ref lookup.Ref, tag string) (string, error) {
	registry, repository := resolve(ref)
	u := registry + "/v2/" + repository + "/manifests/" + url.PathEscape(tag)

	resp, err := d.authenticatedGet(ctx, registry, repository, u, manifestAccept)
	if err != nil {
		return "", err
	}
	if digest := resp.header.Get("Docker-Content-Digest"); digest != "" {
		return digest, nil
	}
	// Some registries omit the header on certain proxies; the content itself
	// is still addressable by its own hash.
	sum := sha256.Sum256(resp.body)
	return "sha256:" + hex.EncodeToString(sum[:]), nil
}

// Manifest returns a tag's manifest as the registry serves it - what an
// analyzer reads a chart's layers from. Not called from Releases, for the
// same reason Digest is not.
func (d *Datasource) Manifest(ctx context.Context, ref lookup.Ref, tag string) ([]byte, error) {
	registry, repository := resolve(ref)
	u := registry + "/v2/" + repository + "/manifests/" + url.PathEscape(tag)
	resp, err := d.authenticatedGet(ctx, registry, repository, u, manifestAccept)
	if err != nil {
		return nil, err
	}
	return resp.body, nil
}

// Blob returns a blob by digest, up to limit bytes; a registry that
// redirects blobs to object storage is followed, and the bearer token
// stays behind on the way (net/http drops Authorization across hosts).
func (d *Datasource) Blob(ctx context.Context, ref lookup.Ref, digest string, limit int64) ([]byte, error) {
	registry, repository := resolve(ref)
	u := registry + "/v2/" + repository + "/blobs/" + url.PathEscape(digest)
	key := tokenKey{registry: registry, repository: repository}
	resp, err := d.doGetLimit(ctx, u, "", d.tokenFor(key), limit)
	if err != nil {
		return nil, err
	}
	if resp.status == http.StatusUnauthorized {
		token, aerr := d.authenticate(ctx, registry, repository, resp.header)
		if aerr != nil {
			return nil, fmt.Errorf("docker: %s: %w", repository, aerr)
		}
		d.setToken(key, token)
		if resp, err = d.doGetLimit(ctx, u, "", token, limit); err != nil {
			return nil, err
		}
	}
	if resp.status != http.StatusOK {
		return nil, fmt.Errorf("docker: %s blob %s: status %d", repository, digest, resp.status)
	}
	return resp.body, nil
}

// listTags walks every page of the tags list, following Link: rel="next" per
// RFC 5988 until the registry stops sending one.
func (d *Datasource) listTags(ctx context.Context, registry, repository string) ([]string, error) {
	next := fmt.Sprintf("%s/v2/%s/tags/list?n=%d", registry, repository, pageSize)

	var tags []string
	for next != "" {
		resp, err := d.authenticatedGet(ctx, registry, repository, next, "application/json")
		if err != nil {
			return nil, err
		}

		var page struct {
			Tags []string `json:"tags"`
		}
		if err := json.Unmarshal(resp.body, &page); err != nil {
			return nil, fmt.Errorf("docker: %s: decode tags/list response: %w", repository, err)
		}
		tags = append(tags, page.Tags...)

		next, err = nextPage(resp.header, registry)
		if err != nil {
			return nil, fmt.Errorf("docker: %s: %w", repository, err)
		}
	}
	return tags, nil
}

// nextPage extracts the rel="next" URL from a Link header (RFC 5988),
// resolving it against registry when the server sent a relative path - which
// real registries do, since the header describes a path on themselves.
func nextPage(header http.Header, registry string) (string, error) {
	link := header.Get("Link")
	if link == "" {
		return "", nil
	}
	target, params, found := strings.Cut(link, ";")
	if !found || !strings.Contains(params, `rel="next"`) {
		return "", nil
	}
	target = strings.TrimSpace(target)
	target = strings.TrimPrefix(target, "<")
	target = strings.TrimSuffix(target, ">")

	ref, err := url.Parse(target)
	if err != nil {
		return "", fmt.Errorf("bad Link header %q: %w", link, err)
	}
	base, err := url.Parse(registry)
	if err != nil {
		return "", fmt.Errorf("bad registry URL %q: %w", registry, err)
	}
	return base.ResolveReference(ref).String(), nil
}

// httpResponse is the trimmed-down shape this package needs from an
// http.Response: the body already read into memory (the underlying
// connection is released as soon as doGet returns) and the headers callers
// need (Link, Docker-Content-Digest, WWW-Authenticate).
type httpResponse struct {
	status int
	body   []byte
	header http.Header
}

// authenticatedGet performs a GET, handling the bearer-token challenge
// transparently: it attaches whatever token is cached for (registry,
// repository), and on a 401 - whether because none was cached yet or because
// a cached one turned out to be stale or wrongly scoped - it authenticates
// fresh and retries exactly once. A second 401 is reported rather than
// looped on.
func (d *Datasource) authenticatedGet(ctx context.Context, registry, repository, rawURL, accept string) (*httpResponse, error) {
	key := tokenKey{registry: registry, repository: repository}

	resp, err := d.doGet(ctx, rawURL, accept, d.tokenFor(key))
	if err != nil {
		return nil, err
	}
	if resp.status == http.StatusUnauthorized {
		token, aerr := d.authenticate(ctx, registry, repository, resp.header)
		if aerr != nil {
			return nil, fmt.Errorf("docker: %s: %w", repository, aerr)
		}
		d.setToken(key, token)

		resp, err = d.doGet(ctx, rawURL, accept, token)
		if err != nil {
			return nil, err
		}
	}
	return classify(resp, registry, repository)
}

// classify turns a final (post-retry) response into either the response
// itself or the error a caller should see. It is the one place all four
// registry error shapes the spec calls out are given a message.
func classify(resp *httpResponse, registry, repository string) (*httpResponse, error) {
	switch {
	case resp.status >= 200 && resp.status < 300:
		return resp, nil
	case resp.status == http.StatusNotFound:
		// Registries do not distinguish "does not exist" from "you may not
		// pull this" - both are a 404, and the message must say both, or a
		// reader takes it as proof of absence when it might be a
		// credentials problem.
		return nil, fmt.Errorf(
			"docker: repository %q not found at %s - it does not exist, or the credentials cannot pull it",
			repository, registry)
	case resp.status == http.StatusTooManyRequests || bytes.Contains(resp.body, []byte("TOOMANYREQUESTS")):
		return nil, fmt.Errorf("docker: %s: rate limited by %s", repository, registry)
	case resp.status == http.StatusUnauthorized:
		return nil, fmt.Errorf("docker: %s: authentication to %s failed even after obtaining a token", repository, registry)
	default:
		return nil, fmt.Errorf("docker: %s: unexpected status %d from %s", repository, resp.status, registry)
	}
}

// tokenFor returns the cached token for key, or "" if none is cached yet -
// "" is a valid argument to doGet, meaning "ask anonymously".
func (d *Datasource) tokenFor(key tokenKey) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.tokens[key]
}

func (d *Datasource) setToken(key tokenKey, token string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.tokens[key] = token
}

// doGet performs one GET, attaching Authorization only when token is
// non-empty, and reads the body fully before returning so the connection can
// go back to the pool.
func (d *Datasource) doGet(ctx context.Context, rawURL, accept, token string) (*httpResponse, error) {
	return d.doGetLimit(ctx, rawURL, accept, token, 4<<20)
}

// doGetLimit is doGet with the body bound to limit bytes.
func (d *Datasource) doGetLimit(ctx context.Context, rawURL, accept, token string, limit int64) (*httpResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("docker: build request: %w", err)
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := d.hc.Do(req)
	if err != nil {
		// The stdlib error text names addresses and protocols, never our
		// headers, so it is safe to wrap directly - no token to leak here.
		return nil, fmt.Errorf("docker: request to %s failed: %w", req.URL.Host, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, limit))
	if err != nil {
		return nil, fmt.Errorf("docker: read response from %s: %w", req.URL.Host, err)
	}
	return &httpResponse{status: resp.StatusCode, body: body, header: resp.Header.Clone()}, nil
}

// authenticate runs the token dance for one 401: parse the WWW-Authenticate
// challenge, ask the realm it names for a token scoped to repository, and
// return it. The token is never logged or wrapped into an error message.
func (d *Datasource) authenticate(ctx context.Context, registry, repository string, header http.Header) (string, error) {
	challenge := header.Get("WWW-Authenticate")
	realm, service, scope, err := parseChallenge(challenge)
	if err != nil {
		return "", err
	}
	// The scope is what a lookup needs and nothing the registry asks for:
	// pull on the repository being fetched. A challenge naming another
	// repository or push is answered with that scope anyway, and the
	// credential below is withheld for it.
	wantScope := "repository:" + repository + ":pull"
	foreignScope := scope != "" && scope != wantScope
	scope = wantScope

	u, err := url.Parse(realm)
	if err != nil {
		return "", fmt.Errorf("bad realm %q: %w", realm, err)
	}
	q := u.Query()
	if service != "" {
		q.Set("service", service)
	}
	q.Set("scope", scope)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return "", fmt.Errorf("build token request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	// Basic auth on the realm request only - never on the registry, only
	// over TLS, only for the scope a lookup needs, and only when the
	// caller's binding says this registry and realm are its own.
	registryHost := registry
	if ru, err := url.Parse(registry); err == nil && ru.Host != "" {
		registryHost = ru.Host
	}
	if d.credentials != nil && !foreignScope && u.Scheme == "https" {
		if user, pass, ok := d.credentials(registryHost, u); ok {
			req.SetBasicAuth(user, pass)
		}
	}

	resp, err := d.hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("token request to %s failed: %w", u.Host, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", fmt.Errorf("read token response from %s: %w", u.Host, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// The body is never included: a realm's error page can echo back
		// query parameters, and on a misconfigured server, worse.
		return "", fmt.Errorf("token request to %s failed with status %d", u.Host, resp.StatusCode)
	}

	var payload struct {
		Token       string `json:"token"`
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", fmt.Errorf("decode token response from %s: %w", u.Host, err)
	}
	token := payload.Token
	if token == "" {
		token = payload.AccessToken
	}
	if token == "" {
		return "", fmt.Errorf("token response from %s carried neither token nor access_token", u.Host)
	}
	return token, nil
}

// splitChallenge splits the challenge's parameters on the commas between
// them, not on a comma inside a quoted value: scope="repository:x:pull,push"
// is one parameter, and reading it as two would drop the push a caller
// must see.
func splitChallenge(s string) []string {
	var fields []string
	start, quoted := 0, false
	for i, r := range s {
		switch {
		case r == '"':
			quoted = !quoted
		case r == ',' && !quoted:
			fields = append(fields, s[start:i])
			start = i + 1
		}
	}
	return append(fields, s[start:])
}

// parseChallenge reads a "Bearer realm=\"...\",service=\"...\",scope=\"...\""
// WWW-Authenticate header per RFC 6750 / the distribution token spec.
// service and scope may be absent; realm may not.
func parseChallenge(header string) (realm, service, scope string, err error) {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", "", "", fmt.Errorf("unsupported WWW-Authenticate challenge: %q", header)
	}
	for _, field := range splitChallenge(header[len(prefix):]) {
		key, value, ok := strings.Cut(strings.TrimSpace(field), "=")
		if !ok {
			continue
		}
		value = strings.Trim(value, `"`)
		switch key {
		case "realm":
			realm = value
		case "service":
			service = value
		case "scope":
			scope = value
		}
	}
	if realm == "" {
		return "", "", "", fmt.Errorf("challenge names no realm: %q", header)
	}
	return realm, service, scope, nil
}
