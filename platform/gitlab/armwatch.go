// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package gitlab

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"strings"

	"github.com/ohartwig/pinup/publish"
)

// This file is publish.ArmWatcher: what the arm watch reads and does
// without a clone. Every call is one documented REST v4 endpoint.

// OpenLabelled walks GET /merge_requests?scope=all&state=opened&labels=label,
// every page: the open requests of every project the token can see that
// carry the label.
func (p *Platform) OpenLabelled(ctx context.Context, label string) ([]publish.MergeRequest, error) {
	q := url.Values{"scope": {"all"}, "state": {"opened"}, "labels": {label}}
	items, err := p.pages[mrJSON](ctx, p.base+"/api/v4/merge_requests", q, "(merge requests labelled "+label+")")
	if err != nil {
		return nil, err
	}
	out := make([]publish.MergeRequest, 0, len(items))
	for _, m := range items {
		mr := toPublish(m)
		if project, _, ok := strings.CutLast(m.References.Full, "!"); ok {
			mr.Project = project
		}
		out = append(out, mr)
	}
	return out, nil
}

// HeadPipeline reads the request itself; the list endpoints do not carry
// head_pipeline.
func (p *Platform) HeadPipeline(ctx context.Context, project string, iid int) (string, string, error) {
	st, err := p.RebaseState(ctx, project, iid)
	return st.PipelineStatus, st.PipelineSHA, err
}

// RebaseState reads GET /merge_requests/:iid once: head_pipeline and
// diff_refs.base_sha, the base commit the request's diff was taken
// against. Neither is in the list endpoints.
func (p *Platform) RebaseState(ctx context.Context, project string, iid int) (publish.RebaseState, error) {
	resp, err := p.do(ctx, http.MethodGet, p.mrURL(project, iid), nil)
	if err != nil {
		return publish.RebaseState{}, err
	}
	if err := classify(resp, project); err != nil {
		return publish.RebaseState{}, err
	}
	var doc struct {
		HeadPipeline *struct {
			Status string `json:"status"`
			SHA    string `json:"sha"`
		} `json:"head_pipeline"`
		DiffRefs *struct {
			BaseSHA string `json:"base_sha"`
		} `json:"diff_refs"`
	}
	if err := json.Unmarshal(resp.body, &doc); err != nil {
		return publish.RebaseState{}, fmt.Errorf("gitlab: decode %q !%d: %w", project, iid, err)
	}
	var st publish.RebaseState
	if doc.HeadPipeline != nil {
		st.PipelineStatus, st.PipelineSHA = doc.HeadPipeline.Status, doc.HeadPipeline.SHA
	}
	if doc.DiffRefs != nil {
		st.BaseSHA = doc.DiffRefs.BaseSHA
	}
	return st, nil
}

// CommitAuthors walks GET /merge_requests/:iid/commits.
func (p *Platform) CommitAuthors(ctx context.Context, project string, iid int) ([]string, error) {
	type commit struct {
		AuthorEmail string `json:"author_email"`
	}
	items, err := p.pages[commit](ctx, p.mrURL(project, iid)+"/commits", url.Values{}, project)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(items))
	for _, c := range items {
		out = append(out, c.AuthorEmail)
	}
	return out, nil
}

// Self reads GET /user, then the account's signing keys from
// GET /user/gpg_keys and GET /user/keys: three calls, once per pass. The
// keys' ids are what a commit's signature names (gpg_key_id, key.id).
func (p *Platform) Self(ctx context.Context) (publish.Identity, error) {
	resp, err := p.do(ctx, http.MethodGet, p.base+"/api/v4/user", nil)
	if err != nil {
		return publish.Identity{}, err
	}
	if err := classifyToken(resp, "read its own user"); err != nil {
		return publish.Identity{}, err
	}
	var user struct {
		ID       int    `json:"id"`
		Username string `json:"username"`
	}
	if err := json.Unmarshal(resp.body, &user); err != nil || user.ID == 0 {
		return publish.Identity{}, fmt.Errorf("gitlab: decode /user: %v", err)
	}
	type key struct {
		ID int `json:"id"`
	}
	gpg, err := p.pages[key](ctx, p.base+"/api/v4/user/gpg_keys", url.Values{}, "(the token's GPG keys)")
	if err != nil {
		return publish.Identity{}, err
	}
	ssh, err := p.pages[key](ctx, p.base+"/api/v4/user/keys", url.Values{}, "(the token's SSH keys)")
	if err != nil {
		return publish.Identity{}, err
	}
	out := publish.Identity{UserID: user.ID, Username: user.Username}
	for _, k := range gpg {
		out.GPGKeyIDs = append(out.GPGKeyIDs, k.ID)
	}
	for _, k := range ssh {
		out.SSHKeyIDs = append(out.SSHKeyIDs, k.ID)
	}
	return out, nil
}

// CommitSignatures walks GET /merge_requests/:iid/commits and reads
// GET /repository/commits/:sha/signature for each: one call for the list
// and one per commit. A 404 on the signature is GitLab's "no signature".
//
// The answer as measured on devops/koh-gitops!17870 and
// devops/rpm-packages!889 (2027-01-01), the bot's GPG key:
//
//	{"signature_type":"PGP","verification_status":"verified","gpg_key_id":17,...}
//
// An SSH signature names its key as {"key":{"id":...}} instead.
func (p *Platform) CommitSignatures(ctx context.Context, project string, iid int) ([]publish.CommitSignature, error) {
	type commit struct {
		ID string `json:"id"`
	}
	items, err := p.pages[commit](ctx, p.mrURL(project, iid)+"/commits", url.Values{}, project)
	if err != nil {
		return nil, err
	}
	out := make([]publish.CommitSignature, 0, len(items))
	for _, c := range items {
		if c.ID == "" {
			return nil, fmt.Errorf("gitlab: %q !%d lists a commit without an id", project, iid)
		}
		u := fmt.Sprintf("%s/api/v4/projects/%s/repository/commits/%s/signature", p.base, url.PathEscape(project), url.PathEscape(c.ID))
		resp, err := p.do(ctx, http.MethodGet, u, nil)
		if err != nil {
			return nil, err
		}
		if resp.status == http.StatusNotFound {
			out = append(out, publish.CommitSignature{SHA: c.ID, Status: "unsigned"})
			continue
		}
		if err := classify(resp, project); err != nil {
			return nil, err
		}
		var sig struct {
			Type     string `json:"signature_type"`
			Status   string `json:"verification_status"`
			GPGKeyID int    `json:"gpg_key_id"`
			Key      *struct {
				ID int `json:"id"`
			} `json:"key"`
		}
		if err := json.Unmarshal(resp.body, &sig); err != nil {
			return nil, fmt.Errorf("gitlab: decode signature for %s@%q: %w", c.ID, project, err)
		}
		s := publish.CommitSignature{SHA: c.ID, Type: sig.Type, Status: sig.Status}
		switch {
		case sig.Type == "PGP":
			s.KeyID = sig.GPGKeyID
		case sig.Type == "SSH" && sig.Key != nil:
			s.KeyID = sig.Key.ID
		}
		out = append(out, s)
	}
	return out, nil
}

// AutomergeCanceledBy reads the request's system notes. GitLab writes
// "canceled the automatic merge" as the user who canceled it; "aborted the
// automatic merge because ..." is GitLab's own doing on a push and is not a
// person's answer. The token's own user is pinup, whose cancellation
// follows a rule that stopped allowing automerge and takes the marker away
// with it.
func (p *Platform) AutomergeCanceledBy(ctx context.Context, project string, iid int) ([]string, error) {
	self, err := p.selfUserID(ctx)
	if err != nil {
		return nil, err
	}
	type note struct {
		Body   string `json:"body"`
		System bool   `json:"system"`
		Author struct {
			ID       int    `json:"id"`
			Username string `json:"username"`
		} `json:"author"`
	}
	q := url.Values{"sort": {"desc"}, "order_by": {"created_at"}}
	items, err := p.pages[note](ctx, p.mrURL(project, iid)+"/notes", q, project)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, n := range items {
		body := strings.ToLower(strings.TrimSpace(n.Body))
		if !n.System || n.Author.ID == self {
			continue
		}
		if strings.HasPrefix(body, "canceled the automatic merge") || strings.HasPrefix(body, "cancelled the automatic merge") {
			out = append(out, n.Author.Username)
		}
	}
	return out, nil
}

// ArmAutomerge is trySetAutomerge for one request named by project and iid.
func (p *Platform) ArmAutomerge(ctx context.Context, project string, iid int, sha string, direct bool) (publish.MergeRequest, error) {
	m, ok, why, err := p.trySetAutomerge(ctx, project, iid, sha, direct)
	if err != nil {
		return publish.MergeRequest{}, err
	}
	if !ok {
		return publish.MergeRequest{IID: iid, Project: project, State: "opened", AutomergeRefused: why}, nil
	}
	out := toPublish(m)
	out.Project = project
	return out, nil
}

// MergeNow is mergeNow for one request, asked only when GitLab's own
// detailed_merge_status says "mergeable": the merge endpoint without
// auto_merge merges or refuses, it never arms.
func (p *Platform) MergeNow(ctx context.Context, project string, iid int, sha string) (publish.MergeRequest, error) {
	resp, err := p.do(ctx, http.MethodGet, p.mrURL(project, iid), nil)
	if err != nil {
		return publish.MergeRequest{}, err
	}
	if err := classify(resp, project); err != nil {
		return publish.MergeRequest{}, err
	}
	var cur mrJSON
	if err := json.Unmarshal(resp.body, &cur); err != nil {
		return publish.MergeRequest{}, fmt.Errorf("gitlab: decode %q !%d: %w", project, iid, err)
	}
	notYet := publish.MergeRequest{IID: iid, Project: project, State: cur.State, SHA: cur.SHA}
	if cur.State != "opened" || cur.DetailedMergeStatus != "mergeable" || (sha != "" && cur.SHA != sha) {
		return notYet, nil
	}
	m, ok, why, err := p.mergeNow(ctx, project, iid, sha)
	if err != nil {
		return publish.MergeRequest{}, err
	}
	if !ok {
		notYet.AutomergeRefused = why
		return notYet, nil
	}
	out := toPublish(m)
	out.Project = project
	return out, nil
}

// CancelAutomerge reads who armed the request (merge_user) and takes the
// arm back only when that is the token's own user.
func (p *Platform) CancelAutomerge(ctx context.Context, project string, iid int) (publish.MergeRequest, error) {
	u := p.mrURL(project, iid)
	resp, err := p.do(ctx, http.MethodGet, u, nil)
	if err != nil {
		return publish.MergeRequest{}, err
	}
	if err := classify(resp, project); err != nil {
		return publish.MergeRequest{}, err
	}
	var cur struct {
		mrJSON
		MergeUser *struct {
			ID       int    `json:"id"`
			Username string `json:"username"`
		} `json:"merge_user"`
	}
	if err := json.Unmarshal(resp.body, &cur); err != nil {
		return publish.MergeRequest{}, fmt.Errorf("gitlab: decode %q !%d: %w", project, iid, err)
	}
	out := toPublish(cur.mrJSON)
	out.Project = project
	if !cur.Automerge {
		return out, nil
	}
	self, err := p.selfUserID(ctx)
	if err != nil {
		return publish.MergeRequest{}, err
	}
	if cur.MergeUser != nil && cur.MergeUser.ID != self {
		out.AutomergeRefused = "armed by " + cur.MergeUser.Username + "; left to them"
		return out, nil
	}
	armed, err := p.cancelAutomerge(ctx, u, project, iid)
	if err != nil {
		return publish.MergeRequest{}, err
	}
	if armed {
		return publish.MergeRequest{}, fmt.Errorf("gitlab: %q !%d accepted the automerge cancellation but is still armed", project, iid)
	}
	out.Automerge = false
	return out, nil
}

func (p *Platform) mrURL(project string, iid int) string {
	return fmt.Sprintf("%s/api/v4/projects/%s/merge_requests/%d", p.base, url.PathEscape(project), iid)
}

// pages walks every page of a list endpoint, following X-Next-Page until
// GitLab stops sending one, and decodes each page as a list of T.
func (p *Platform) pages[T any](ctx context.Context, base string, query url.Values, what string) ([]T, error) {
	q := maps.Clone(query)
	if q == nil {
		q = url.Values{}
	}
	if q.Get("per_page") == "" {
		q.Set("per_page", "100")
	}
	var out []T
	page := "1"
	for page != "" {
		q.Set("page", page)
		resp, err := p.do(ctx, http.MethodGet, base+"?"+q.Encode(), nil)
		if err != nil {
			return nil, err
		}
		if err := classify(resp, what); err != nil {
			return nil, err
		}
		var items []T
		if err := json.Unmarshal(resp.body, &items); err != nil {
			return nil, fmt.Errorf("gitlab: decode %s: %w", what, err)
		}
		out = append(out, items...)
		page = resp.header.Get("X-Next-Page")
	}
	return out, nil
}
