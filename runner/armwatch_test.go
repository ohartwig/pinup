// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ohartwig/pinup/fake/platformfake"
	"github.com/ohartwig/pinup/glob"
	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/publish"
)

// The run writes the marker exactly when the request wants automerge, as
// the last line, with "direct" when automergeDirect is on (the default);
// without automerge there is none.
func TestTheDescriptionCarriesTheAutomergeMarkerOnlyWhenAutomergeIsWanted(t *testing.T) {
	no := false
	for _, tc := range []struct {
		name               string
		automerge          bool
		direct             *bool
		wanted, wantDirect bool
	}{
		{"automerge, direct by default", true, nil, true, true},
		{"automerge, not direct", true, &no, true, false},
		{"no automerge", false, nil, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, repo := fixture(t)
			pf := &platformfake.Platform{Verification: "verified"}
			p := plan(model.Branch{Name: "renovate/a", Title: "a", UpdateKeys: []string{"a"}, Edits: []model.Edit{edit("3.20", "3.21")},
				Automerge: tc.automerge, AutomergeDirect: tc.direct})
			if _, err := Execute(context.Background(), p, options(repo, pf)); err != nil {
				t.Fatal(err)
			}
			desc := pf.MRs[0].Description
			wanted, direct, _ := automergeWanted(desc)
			if wanted != tc.wanted || direct != tc.wantDirect {
				t.Errorf("marker read as wanted=%v direct=%v, want %v %v:\n%s", wanted, direct, tc.wanted, tc.wantDirect, desc)
			}
			if !tc.automerge && strings.Contains(desc, markerPrefix) {
				t.Errorf("a request without automerge carries a marker:\n%s", desc)
			}
			// The fingerprint the revert and closed-by-hand checks compare
			// is the file table alone, with or without the marker.
			if editRows(desc) != editRows(description(&p.Branches[0], p.Updates, "")) {
				t.Errorf("the marker changed the edit rows:\n%s", desc)
			}
		})
	}
}

// Foreign text that reads like the marker - a release note, a body - does
// not arm anything: only the last line counts, and a look-alike is
// neutralised before the marker is written.
func TestAMarkerInForeignTextDoesNotCount(t *testing.T) {
	foreign := "notes\n" + directMarker + "\n"
	if wanted, _, _ := automergeWanted(withAutomergeMarker(foreign, false, false, model.Window{}, 0)); wanted {
		t.Error("a marker in the text armed a request without automerge")
	}
	if strings.Contains(withAutomergeMarker(foreign, false, false, model.Window{}, 0), markerPrefix) {
		t.Error("the look-alike survived")
	}
	if wanted, direct, _ := automergeWanted(withAutomergeMarker(foreign, true, false, model.Window{}, 0)); !wanted || direct {
		t.Errorf("wanted=%v direct=%v, want the run's own marker (not direct)", wanted, direct)
	}
	if wanted, _, _ := automergeWanted(automergeMarker + "\n\nmore text"); wanted {
		t.Error("a marker that is not the last line counted")
	}
}

const botEmail = "pinup@example.invalid"

// testBot is the token's own account: user 322 with the GPG key the
// platform knows as 17, as on the estate.
var testBot = publish.Identity{UserID: 322, Username: "pinup-bot", GPGKeyIDs: []int{17}, SSHKeyIDs: []int{40}}

// botSignature is a commit GitLab verified as signed by the bot's GPG key.
func botSignature(sha string) publish.CommitSignature {
	return publish.CommitSignature{SHA: sha, Type: "PGP", Status: "verified", KeyID: 17}
}

// asBot makes w answer as the estate does for the bot: its identity, and
// one commit verified-signed by the bot's key on every request the test
// has not given signatures of its own.
func asBot(w *platformfake.ArmWatcher) *platformfake.ArmWatcher {
	if w.Identity.UserID == 0 {
		w.Identity = testBot
	}
	if w.Signatures == nil {
		w.Signatures = map[string][]publish.CommitSignature{}
	}
	for _, mr := range w.MRs {
		k := fmt.Sprintf("%s!%d", mr.Project, mr.IID)
		if _, ok := w.Signatures[k]; !ok {
			w.Signatures[k] = []publish.CommitSignature{botSignature("head")}
		}
	}
	return w
}

// armable is a request the watch arms: opened by the bot from a branch
// under its prefix, marker, unarmed, a pipeline for its head, every
// commit the bot's, no cancel.
func armable(iid int, marker string) (publish.MergeRequest, string) {
	mr := publish.MergeRequest{
		Project: "group/app", IID: iid, State: "opened", SHA: "head",
		SourceBranch: "pinup/app-1.x", AuthorID: 322, AuthorUsername: "pinup-bot",
		Description: "| File | Change |\n\n" + marker + "\n",
	}
	return mr, fmt.Sprintf("%s!%d", mr.Project, mr.IID)
}

func TestTheArmWatchArmsOnlyWhatIsReadyAndTheBots(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(mr *publish.MergeRequest, w *platformfake.ArmWatcher, k string)
		action string
		reason string
		// armed is the arm call expected, "" for none.
		armed string
	}{
		{"happy path, direct", func(*publish.MergeRequest, *platformfake.ArmWatcher, string) {}, "armed", "direct", "group/app!1 head true"},
		{"happy path, merge when the pipeline succeeds", func(mr *publish.MergeRequest, _ *platformfake.ArmWatcher, _ string) {
			mr.Description = "x\n\n" + automergeMarker + "\n"
		}, "armed", "pipeline running", "group/app!1 head false"},
		{"direct and mergeable now: merged", func(_ *publish.MergeRequest, w *platformfake.ArmWatcher, k string) {
			w.MergeableNow = map[string]bool{k: true}
			w.Pipelines[k] = platformfake.Pipeline{Status: "success", SHA: "head"}
		}, "merged", "pipeline success", "group/app!1 head true"},
		{"marker missing", func(mr *publish.MergeRequest, _ *platformfake.ArmWatcher, _ string) {
			mr.Description = "| File | Change |\n"
		}, "skipped", "no automerge marker", ""},
		{"already armed", func(mr *publish.MergeRequest, _ *platformfake.ArmWatcher, _ string) { mr.Automerge = true }, "skipped", "already armed", ""},
		{"draft", func(mr *publish.MergeRequest, _ *platformfake.ArmWatcher, _ string) { mr.Draft = true }, "skipped", "draft", ""},
		{"conflicted", func(mr *publish.MergeRequest, _ *platformfake.ArmWatcher, _ string) { mr.Conflict = true }, "skipped", "conflicted", ""},
		{"pipeline missing", func(_ *publish.MergeRequest, w *platformfake.ArmWatcher, k string) { delete(w.Pipelines, k) }, "skipped", "no pipeline yet", ""},
		{"pipeline for an older head", func(_ *publish.MergeRequest, w *platformfake.ArmWatcher, k string) {
			w.Pipelines[k] = platformfake.Pipeline{Status: "success", SHA: "older"}
		}, "skipped", "not the head", ""},
		{"pipeline failed", func(_ *publish.MergeRequest, w *platformfake.ArmWatcher, k string) {
			w.Pipelines[k] = platformfake.Pipeline{Status: "failed", SHA: "head"}
		}, "skipped", "pipeline failed", ""},
		{"pipeline canceled", func(_ *publish.MergeRequest, w *platformfake.ArmWatcher, k string) {
			w.Pipelines[k] = platformfake.Pipeline{Status: "canceled", SHA: "head"}
		}, "skipped", "pipeline canceled", ""},
		{"a person's commit on the branch", func(_ *publish.MergeRequest, w *platformfake.ArmWatcher, k string) {
			w.Authors[k] = []string{"someone@example.invalid", botEmail}
		}, "skipped", "someone@example.invalid", ""},
		{"no commits read", func(_ *publish.MergeRequest, w *platformfake.ArmWatcher, k string) { delete(w.Authors, k) }, "skipped", "no commits", ""},
		{"a person canceled the automatic merge", func(_ *publish.MergeRequest, w *platformfake.ArmWatcher, k string) {
			w.Cancels = map[string][]string{k: {"ole"}}
		}, "skipped", "canceled by ole", ""},
		{"GitLab not ready", func(_ *publish.MergeRequest, w *platformfake.ArmWatcher, k string) {
			w.NotYet = map[string]bool{k: true}
		}, "not-yet", "", "group/app!1 head true"},
		{"GitLab refuses", func(_ *publish.MergeRequest, w *platformfake.ArmWatcher, k string) {
			w.Refuse = map[string]string{k: "the bot may not merge here"}
		}, "refused", "may not merge", "group/app!1 head true"},
		{"a read fails", func(_ *publish.MergeRequest, w *platformfake.ArmWatcher, _ string) {
			w.ReadErr = errors.New("boom")
		}, "failed", "boom", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mr, k := armable(1, directMarker)
			w := &platformfake.ArmWatcher{
				Pipelines: map[string]platformfake.Pipeline{k: {Status: "running", SHA: "head"}},
				Authors:   map[string][]string{k: {"PINUP@example.invalid"}},
			}
			tc.change(&mr, w, k)
			w.MRs = []publish.MergeRequest{mr}
			got, err := ArmWatch(context.Background(), asBot(w), ArmWatchOptions{Label: "pinup", AuthorEmail: botEmail, BranchPrefix: "pinup/"})
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0].Action != tc.action || !strings.Contains(got[0].Reason, tc.reason) {
				t.Fatalf("got %v, want %s (%s)", got, tc.action, tc.reason)
			}
			var want []string
			if tc.armed != "" {
				want = []string{tc.armed}
			}
			if !slices.Equal(w.Armed, want) {
				t.Errorf("arm calls %v, want %v", w.Armed, want)
			}
		})
	}
}

// A pass is idempotent: what it armed is "already armed" the next time,
// without a further read. Projects outside the filter are not read at all.
func TestTheArmWatchIsIdempotentAndStaysInItsFilter(t *testing.T) {
	mr, k := armable(1, directMarker)
	out := mr
	out.Project, out.IID = "elsewhere/app", 2
	w := &platformfake.ArmWatcher{
		MRs:       []publish.MergeRequest{mr, out},
		Pipelines: map[string]platformfake.Pipeline{k: {Status: "running", SHA: "head"}},
		Authors:   map[string][]string{k: {botEmail}},
	}
	o := ArmWatchOptions{Label: "pinup", AuthorEmail: botEmail, BranchPrefix: "pinup/", Only: glob.NewSet([]string{"group/**"})}
	first, err := ArmWatch(context.Background(), asBot(w), o)
	if err != nil || len(first) != 1 || first[0].Action != "armed" {
		t.Fatalf("first pass: %v %v", first, err)
	}
	calls := len(w.Calls)
	second, err := ArmWatch(context.Background(), w, o)
	if err != nil || len(second) != 1 || second[0].Action != "skipped" || second[0].Reason != "already armed" {
		t.Fatalf("second pass: %v %v", second, err)
	}
	if extra := w.Calls[calls:]; !slices.Equal(extra, []string{"OpenLabelled pinup", "Self"}) {
		t.Errorf("the second pass read more than the listing and the bot's identity: %v", extra)
	}
	for _, c := range w.Calls {
		if strings.Contains(c, "elsewhere/") {
			t.Errorf("a project outside the filter was read: %s", c)
		}
	}
	w.ListErr = errors.New("listing down")
	if _, err := ArmWatch(context.Background(), w, o); err == nil {
		t.Error("a failed listing is not an error")
	}
}

// The label, the marker and a commit's author email are all a Developer
// can write: a request is the bot's only when the bot's account opened it,
// from a branch under the bot's prefix, and every commit carries a
// signature the platform verified as one of the bot's keys. Anything else
// is refused, never armed or merged, and an arm the bot left on it is
// taken back.
func TestTheArmWatchRefusesARequestThatIsNotTheBots(t *testing.T) {
	type state struct {
		mr *publish.MergeRequest
		w  *platformfake.ArmWatcher
		o  *ArmWatchOptions
		k  string
	}
	spoofed := func(s state) {
		// A Developer's own request: label, marker, the bot's branch
		// naming and the bot's author email on every commit.
		s.mr.AuthorID, s.mr.AuthorUsername = 77, "dev"
	}
	for _, tc := range []struct {
		name   string
		change func(s state)
		action string
		reason string
		// armed is the arm call expected, "" for none; canceled whether
		// an arm was taken back.
		armed    string
		canceled bool
		// readsMR is false where the listing alone must rule it out,
		// with no call on the request at all.
		readsMR bool
	}{
		{"the bot's request is armed", func(state) {}, "armed", "direct", "group/app!1 head true", false, true},
		{"the bot's request signed with its SSH key is armed", func(s state) {
			s.w.Signatures[s.k] = []publish.CommitSignature{{SHA: "head", Type: "SSH", Status: "verified", KeyID: 40}}
		}, "armed", "direct", "group/app!1 head true", false, true},
		{"a Developer's request with label, marker and the bot's email", spoofed,
			"refused", "opened by dev (user 77), not by the bot pinup-bot (user 322)", "", false, false},
		{"a request whose author the platform did not give", func(s state) { s.mr.AuthorID, s.mr.AuthorUsername = 0, "" },
			"refused", "opened by an unknown user (user 0)", "", false, false},
		{"a source branch outside the bot's prefix", func(s state) { s.mr.SourceBranch = "feature/bump" },
			"refused", `source branch "feature/bump" is not under the bot's prefix "pinup/"`, "", false, false},
		{"a branch that only contains the prefix", func(s state) { s.mr.SourceBranch = "x/pinup/bump" },
			"refused", "not under the bot's prefix", "", false, false},
		{"no branch prefix configured", func(s state) { s.o.BranchPrefix = "" },
			"refused", "branch prefix is unknown", "", false, false},
		{"an unsigned commit", func(s state) {
			s.w.Signatures[s.k] = []publish.CommitSignature{{SHA: "head", Status: "unsigned"}}
		}, "refused", "commit head is unsigned", "", false, true},
		{"an unverified signature by the bot's key id", func(s state) {
			s.w.Signatures[s.k] = []publish.CommitSignature{{SHA: "head", Type: "PGP", Status: "unverified", KeyID: 17}}
		}, "refused", "commit head is unverified", "", false, true},
		{"a verified signature by someone else's key", func(s state) {
			s.w.Signatures[s.k] = []publish.CommitSignature{{SHA: "head", Type: "PGP", Status: "verified", KeyID: 99}}
		}, "refused", "key 99, which is not one of the bot's", "", false, true},
		{"an SSH signature naming the bot's GPG key id", func(s state) {
			s.w.Signatures[s.k] = []publish.CommitSignature{{SHA: "head", Type: "SSH", Status: "verified", KeyID: 17}}
		}, "refused", "not one of the bot's", "", false, true},
		{"an X.509 signature", func(s state) {
			s.w.Signatures[s.k] = []publish.CommitSignature{{SHA: "head", Type: "X509", Status: "verified", KeyID: 17}}
		}, "refused", "not one of the bot's", "", false, true},
		{"one of two commits unsigned", func(s state) {
			s.w.Signatures[s.k] = []publish.CommitSignature{botSignature("first"), {SHA: "second", Status: "unsigned"}}
			s.w.Authors[s.k] = []string{botEmail, botEmail}
		}, "refused", "commit second is unsigned", "", false, true},
		{"no signatures read", func(s state) { s.w.Signatures[s.k] = []publish.CommitSignature{} },
			"refused", "no commit signatures read", "", false, true},
		{"unsigned commits allowed by option", func(s state) {
			s.w.Signatures[s.k] = []publish.CommitSignature{{SHA: "head", Status: "unsigned"}}
			s.o.AllowUnsignedCommits = true
		}, "armed", "direct", "group/app!1 head true", false, true},
		{"a spoofed request the bot had armed is disarmed", func(s state) {
			spoofed(s)
			s.mr.Automerge = true
		}, "disarmed", "not the bot's request; merge-when-pipeline-succeeds taken back", "", true, true},
		{"a spoofed request its author armed stays theirs, never merged by the watch", func(s state) {
			spoofed(s)
			s.mr.Automerge = true
			s.w.ArmedByOther = map[string]string{s.k: "dev"}
		}, "skipped", "armed by dev; left to them", "", false, true},
		{"a spoofed request with a merge window is not merged inside it", func(s state) {
			spoofed(s)
			s.mr.Description = "x\n\n<!-- pinup:automerge direct tz=UTC schedule=* * * * * -->\n"
			s.w.Pipelines[s.k] = platformfake.Pipeline{Status: "success", SHA: "head"}
			s.w.MergeableNow = map[string]bool{s.k: true}
		}, "refused", "opened by dev", "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mr, k := armable(1, directMarker)
			w := &platformfake.ArmWatcher{
				Pipelines:  map[string]platformfake.Pipeline{k: {Status: "running", SHA: "head"}},
				Authors:    map[string][]string{k: {botEmail}},
				Identity:   testBot,
				Signatures: map[string][]publish.CommitSignature{k: {botSignature("head")}},
			}
			o := ArmWatchOptions{Label: "pinup", AuthorEmail: botEmail, BranchPrefix: "pinup/", Now: func() time.Time { return opened }}
			tc.change(state{&mr, w, &o, k})
			w.MRs = []publish.MergeRequest{mr}
			got, err := ArmWatch(context.Background(), w, o)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0].Action != tc.action || !strings.Contains(got[0].Reason, tc.reason) {
				t.Fatalf("got %v, want %s (%s)", got, tc.action, tc.reason)
			}
			var want []string
			if tc.armed != "" {
				want = []string{tc.armed}
			}
			if !slices.Equal(w.Armed, want) || len(w.Merged) > 0 {
				t.Errorf("arm calls %v, merges %v, want arms %v and no merge", w.Armed, w.Merged, want)
			}
			if canceled := slices.Contains(w.Canceled, k); canceled != tc.canceled {
				t.Errorf("arm taken back: %v, want %v", canceled, tc.canceled)
			}
			read := slices.ContainsFunc(w.Calls, func(c string) bool { return strings.HasSuffix(c, " "+k) })
			if read != tc.readsMR {
				t.Errorf("the request was read: %v, want %v (calls %v)", read, tc.readsMR, w.Calls)
			}
		})
	}
}

// The bot's identity comes from the platform, once per pass. One the
// platform did not give refuses every request; one it could not read
// fails the pass before anything is armed.
func TestTheArmWatchRefusesEverythingWithoutTheBotsIdentity(t *testing.T) {
	mr, k := armable(1, directMarker)
	w := &platformfake.ArmWatcher{
		MRs:        []publish.MergeRequest{mr},
		Pipelines:  map[string]platformfake.Pipeline{k: {Status: "success", SHA: "head"}},
		Authors:    map[string][]string{k: {botEmail}},
		Signatures: map[string][]publish.CommitSignature{k: {botSignature("head")}},
	}
	o := ArmWatchOptions{Label: "pinup", AuthorEmail: botEmail, BranchPrefix: "pinup/"}
	got, err := ArmWatch(context.Background(), w, o)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Action != "refused" || !strings.Contains(got[0].Reason, "the bot's own user is unknown") {
		t.Fatalf("got %v, want refused for an unknown bot", got)
	}
	// A request opened by user 0 must not match an identity of user 0.
	w.MRs[0].AuthorID = 0
	if got, _ := ArmWatch(context.Background(), w, o); got[0].Action != "refused" {
		t.Errorf("an unknown bot matched an unknown author: %v", got)
	}
	w.SelfErr = errors.New("token expired")
	if _, err := ArmWatch(context.Background(), w, o); err == nil || !strings.Contains(err.Error(), "token expired") {
		t.Errorf("an unreadable identity did not fail the pass: %v", err)
	}
	if len(w.Armed)+len(w.Merged) > 0 {
		t.Errorf("armed %v, merged %v without the bot's identity", w.Armed, w.Merged)
	}
	if n := slices.Index(w.Calls, "Self"); n != 1 {
		t.Errorf("Self is not read once per pass, right after the listing: %v", w.Calls)
	}
}
