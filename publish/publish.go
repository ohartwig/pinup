// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

// Package publish declares what a platform must do for a plan's branches:
// find the merge request that already exists for a branch, open one, bring
// one up to date, and set or clear its automerge.
//
// Layer 2. It knows the shapes and nothing about GitLab; platform/* fills
// them in and wire hands them over. A platform that cannot do something
// returns an error the runner records as a warning against that branch -
// one project's 403 is a warning naming that project, never a failed run
// for the rest.
package publish

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// DescriptionDiff says where a description the platform shows parts from
// the one that was sent: both lengths, the byte offset of the first
// difference and a short quoted window of each side from there. Leading
// and trailing whitespace are ignored, as in the comparison itself.
func DescriptionDiff(shown, sent string) string {
	shown, sent = strings.TrimSpace(shown), strings.TrimSpace(sent)
	i := 0
	for i < len(shown) && i < len(sent) && shown[i] == sent[i] {
		i++
	}
	for i > 0 && !utf8.RuneStart(sent[min(i, len(sent)-1)]) {
		i--
	}
	window := func(s string) string {
		if i >= len(s) {
			return `""`
		}
		end := min(i+48, len(s))
		for end < len(s) && !utf8.RuneStart(s[end]) {
			end++
		}
		return fmt.Sprintf("%q", s[i:end])
	}
	return fmt.Sprintf("shown %d bytes, sent %d, first difference at byte %d: shown %s, sent %s", len(shown), len(sent), i, window(shown), window(sent))
}

// Project identifies a repository on the platform.
type Project struct {
	// Path is the full path, "devops/images/ci-tools".
	Path string
	// DefaultBranch is where merge requests target.
	DefaultBranch string
	// MergeRequestsDisabled says the project has merge requests switched
	// off: nothing the run would open can be opened, and GitLab answers
	// every merge-request call with 403.
	MergeRequestsDisabled bool
	// EmptyRepository says the repository has no commit yet: nothing to
	// read, nothing to branch from.
	EmptyRepository bool
}

// MergeRequest is what the platform knows about one open or closed
// request for a branch.
type MergeRequest struct {
	IID          int
	State        string // "opened", "merged", "closed"
	SourceBranch string
	TargetBranch string
	Title        string
	Description  string
	Labels       []string
	// SHA is the head of the source branch as the platform sees it.
	SHA       string
	WebURL    string
	Automerge bool
	// AutomergeRefused says why the platform would not arm automerge for
	// a request that asked for it - the bot may not merge in this
	// project - so the run can report it beside the request it did open.
	AutomergeRefused string
	// DescriptionNotApplied is set when the platform accepted a new
	// description and still shows another one. It is reported, not
	// failed: the description is text for people, and a failed update
	// left the branch without its automerge, so a mismatch in prose held
	// a green request open (devops/wolfi-packages !567, !580, !584,
	// 2026-09-30). It names where the two texts part, for the next look.
	DescriptionNotApplied string
	// PipelineBusy: the platform says the head's pipeline is still queued
	// or running. Conflict: the branch no longer merges into its target.
	// Both false when the platform does not say.
	PipelineBusy bool
	Conflict     bool
	// Draft: the request is marked as a draft and will not merge.
	Draft     bool
	CreatedAt time.Time
	UpdatedAt time.Time
	// AuthorID and AuthorUsername name the account that opened the
	// request, as the platform records it - not a commit's author email,
	// which anyone who pushes can write. Zero and empty when the platform
	// did not say.
	AuthorID       int
	AuthorUsername string
	// Project is the request's project path. Set by the estate-wide
	// listing (ArmWatcher.OpenLabelled), where requests of many projects
	// come back together; empty where the caller named the project.
	Project string
}

// Request is what a branch wants its merge request to look like.
type Request struct {
	SourceBranch string
	TargetBranch string
	Title        string
	Description  string
	Labels       []string
	// Automerge asks the platform to merge when the pipeline succeeds -
	// GitLab's merge-when-pipeline-succeeds. Cleared when false.
	Automerge bool
	// AutomergeDirect allows the platform to merge a request outright when
	// it would not arm automerge and says the request is mergeable now -
	// every check already passed, so there is nothing left to wait for.
	// Without it such a request stays open until a later run.
	//
	// It only ever applies where Automerge is set: it changes how an
	// automerge is carried out, never whether one happens.
	AutomergeDirect bool
	// RemoveSourceBranch is set on the request so a merge cleans up.
	RemoveSourceBranch bool
	// HeadSHA is the head this run pushed, when it pushed. Automerge is
	// armed for exactly that commit. The platform's own record of the head
	// can lag a push by seconds, and arming the old head gets the
	// automerge aborted the moment the platform catches up - "aborted the
	// automatic merge because the source branch was updated", every hour
	// on devops/gitops-repo!2878 (2026-09-24), whose base moved each run.
	HeadSHA string
}

// ErrAlreadyOpen is wrapped by CreateMergeRequest when the platform
// refuses because an open request for the source branch exists already -
// GitLab's 409 "Another open merge request already exists for this source
// branch", GitHub's 422 "A pull request already exists". A concurrent run
// opened it; the caller adopts it rather than failing.
var ErrAlreadyOpen = errors.New("an open merge request for the source branch exists already")

// Platform is the merge-request side of a run.
type Platform interface {
	Name() string

	// Project resolves a path to the project and its default branch.
	Project(ctx context.Context, path string) (Project, error)

	// FindMergeRequest returns the open merge request for a source branch,
	// or ok=false when there is none. Closed and merged requests are not
	// returned here: a branch whose request was closed by a person is a
	// branch nobody wants reopened, which the caller decides with History.
	FindMergeRequest(ctx context.Context, p Project, sourceBranch string) (mr MergeRequest, ok bool, err error)

	// History lists every merge request there ever was for a source
	// branch, newest first, so a closed one can be respected.
	History(ctx context.Context, p Project, sourceBranch string) ([]MergeRequest, error)

	// CreateMergeRequest opens one. When the platform refuses because an
	// open request for the source branch exists already, the error wraps
	// ErrAlreadyOpen.
	CreateMergeRequest(ctx context.Context, p Project, r Request) (MergeRequest, error)

	// BranchHead reports the commit the platform's API shows at the head
	// of branch, or ok=false while it shows no such branch - how a run
	// waits for a branch it has just pushed before it asks for a request.
	// An empty sha with ok=true means the platform cannot say.
	BranchHead(ctx context.Context, p Project, branch string) (sha string, ok bool, err error)

	// UpdateMergeRequest brings an existing one in line with r: title,
	// description, labels, automerge. It changes nothing that already
	// matches, and reports what it changed.
	UpdateMergeRequest(ctx context.Context, p Project, iid int, r Request) (MergeRequest, []string, error)

	// CloseMergeRequest closes one, retitled - what a run does with a
	// request whose update no longer exists: the value it carried is on
	// the base by another road, or the rule that asked for it is gone.
	CloseMergeRequest(ctx context.Context, p Project, iid int, title string) error

	// CommitVerification reports how the platform judged a commit's
	// signature: "verified", "unverified", or the platform's own word.
	CommitVerification(ctx context.Context, p Project, sha string) (string, error)

	// ReadFile returns a file from a project at ref (empty means the
	// default branch) - how local> presets are fetched.
	ReadFile(ctx context.Context, project, path, ref string) ([]byte, error)

	// ReadArtifact returns one file out of the artifacts of the newest
	// successful job named job on ref (empty means the default branch) -
	// how an artifact manifest is read (artifactManifests). A platform
	// that serves artifacts only as archives returns an error naming it.
	ReadArtifact(ctx context.Context, project, ref, job, path string) ([]byte, error)

	// ListProjects returns the paths of every project the token can see
	// that is not archived, sorted. Autodiscovery filters this list.
	ListProjects(ctx context.Context) ([]string, error)

	// OpenMergeRequests lists every open merge request of a project whose
	// source branch starts with prefix - the other tool's side of the
	// shadow comparison.
	OpenMergeRequests(ctx context.Context, p Project, prefix string) ([]MergeRequest, error)
	// MergedMergeRequests lists the merge requests of a project whose source
	// branch starts with prefix and that were merged at or after since: a
	// branch the other tool opened and had merged is a match the open list
	// no longer shows.
	MergedMergeRequests(ctx context.Context, p Project, prefix string, since time.Time) ([]MergeRequest, error)

	// UpsertIssue finds the open issue of a project with exactly this
	// title and brings its description and labels in line, or opens it.
	// It reports the issue and whether anything changed. The rolling-major
	// notice is one such issue: a report that stays, updated per run.
	UpsertIssue(ctx context.Context, p Project, title, description string, labels []string) (Issue, bool, error)
	// ReadIssue finds the open issue with exactly this title and returns
	// it with its description - what the dashboard's ticked boxes are read
	// from before a run plans.
	ReadIssue(ctx context.Context, p Project, title string) (Issue, string, bool, error)
}

// ArmWatcher is what the arm watch needs from a platform beyond Platform:
// the open requests of the whole estate under one label, and per request
// the facts arming automerge depends on - read one at a time, so a request
// ruled out by the first costs no further call. GitLab implements it.
//
// The watch exists because GitLab cannot arm automerge before the head has
// a pipeline, and a pipeline can come minutes after the push - longer than
// a run can wait for it (runner.ArmWatch).
type ArmWatcher interface {
	// OpenLabelled lists every open merge request the token can see that
	// carries label, across projects, with Project set on each.
	OpenLabelled(ctx context.Context, label string) ([]MergeRequest, error)
	// HeadPipeline reports the request's head pipeline: its status and the
	// commit it ran for, both empty when there is none yet.
	HeadPipeline(ctx context.Context, project string, iid int) (status, sha string, err error)
	// Self reads the account behind the token: its user and the signing
	// keys registered to it. The arm watch reads it once per pass and
	// acts only on requests that account opened and signed.
	Self(ctx context.Context) (Identity, error)
	// CommitAuthors lists the author email of every commit on the request.
	CommitAuthors(ctx context.Context, project string, iid int) ([]string, error)
	// CommitSignatures reports the platform's verdict on the signature of
	// every commit on the request, one entry per commit; an unsigned
	// commit is Status "unsigned".
	CommitSignatures(ctx context.Context, project string, iid int) ([]CommitSignature, error)
	// AutomergeCanceledBy names the users other than the token's own who
	// canceled the automatic merge of the request - a person's answer.
	AutomergeCanceledBy(ctx context.Context, project string, iid int) ([]string, error)
	// ArmAutomerge arms automerge on the request bound to sha, or with
	// direct merges a request the platform calls mergeable now. It
	// reports the request afterwards: Automerge or State "merged" when it
	// took, AutomergeRefused when the platform said no for good, neither
	// for "not yet".
	ArmAutomerge(ctx context.Context, project string, iid int, sha string, direct bool) (MergeRequest, error)
	// MergeNow merges the request bound to sha when the platform calls it
	// mergeable at this moment, and never arms anything: the merge of a
	// request whose automerge waits for a window, which an arm could carry
	// past the window's end. It reports the request afterwards: State
	// "merged" when it took, AutomergeRefused when the platform said no
	// for good, neither for "not yet".
	MergeNow(ctx context.Context, project string, iid int, sha string) (MergeRequest, error)
	// CancelAutomerge takes back an arm the token's own user set and
	// reports the request afterwards. An arm somebody else set is theirs:
	// it stays, Automerge stays true and AutomergeRefused names who.
	CancelAutomerge(ctx context.Context, project string, iid int) (MergeRequest, error)
}

// RebaseReader is what a run needs beyond Platform to rebuild a failed
// security request whose base moved: the request's head pipeline and the
// base its diff was taken against, and - as the arm watch reads them - the
// bot's own identity and every commit's signature, so only a request the
// bot opened and alone committed to is rebuilt. GitLab implements it.
type RebaseReader interface {
	// RebaseState reads the request's head pipeline and diff base.
	RebaseState(ctx context.Context, project string, iid int) (RebaseState, error)
	// Self reads the account behind the token and its signing keys.
	Self(ctx context.Context) (Identity, error)
	// CommitSignatures reports the platform's verdict on the signature of
	// every commit on the request.
	CommitSignatures(ctx context.Context, project string, iid int) ([]CommitSignature, error)
}

// RebaseState is a request's head pipeline and the base of its diff.
type RebaseState struct {
	// PipelineStatus and PipelineSHA are the head pipeline's status
	// ("failed", "running", ...) and the commit it ran for; both empty
	// when the request has no pipeline.
	PipelineStatus, PipelineSHA string
	// BaseSHA is the commit of the target branch the request's diff was
	// taken against (GitLab's diff_refs.base_sha); empty when the
	// platform did not say.
	BaseSHA string
}

// Identity is the account behind the platform token - the bot - as the
// arm watch tells its requests from anyone else's. UserID zero is an
// identity the platform did not give, and trusts nothing.
type Identity struct {
	UserID   int
	Username string
	// GPGKeyIDs and SSHKeyIDs are the platform's own ids of the signing
	// keys registered to the account. A key belongs to one account only,
	// so a verified signature by one of them is the account's.
	GPGKeyIDs []int
	SSHKeyIDs []int
}

// CommitSignature is the platform's verdict on one commit's signature.
type CommitSignature struct {
	SHA string
	// Type is the signature's kind as the platform names it: "PGP",
	// "SSH" or "X509"; empty for an unsigned commit.
	Type string
	// Status is the platform's verification_status: "verified" only when
	// the key belongs to an account whose verified email is the commit's
	// committer email; "unsigned" when there is no signature at all.
	Status string
	// KeyID is the platform's id of the GPG or SSH key that made the
	// signature; zero when it did not say.
	KeyID int
}

// Issue is an issue on the platform, as much of it as pinup reads back.
type Issue struct {
	IID   int
	Title string
	URL   string
	State string
}
