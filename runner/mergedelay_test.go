// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package runner

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ohartwig/pinup/fake/platformfake"
	"github.com/ohartwig/pinup/model"
	"github.com/ohartwig/pinup/publish"
)

// opened is when the delayed request of these tests opened.
var opened = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

func TestArmDecisionWaitsForTheMergeDelay(t *testing.T) {
	notBefore := delayFrom(opened, 2*time.Hour)
	for _, tc := range []struct {
		name     string
		at       time.Time
		watch    bool
		arm      bool
		deferred bool
	}{
		{"as it opens", opened, true, false, true},
		{"a minute before the end, without the watch", notBefore.Add(-time.Minute), false, false, true},
		{"at the end", notBefore, true, true, false},
		{"after the end, without the watch", notBefore.Add(time.Hour), false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			arm, note, err := armDecision(model.Window{}, 2*time.Hour, notBefore, tc.at, tc.watch)
			if err != nil {
				t.Fatal(err)
			}
			if arm != tc.arm || (note != "") != tc.deferred {
				t.Errorf("arm=%v note=%q, want arm=%v deferred=%v", arm, note, tc.arm, tc.deferred)
			}
			if tc.deferred && !strings.Contains(note, "waits 2h0m0s after the merge request opened; merges from 2026-12-20 14:00 UTC") {
				t.Errorf("the deferral does not say why and when: %q", note)
			}
		})
	}
	// No delay is no wait, whatever the clock.
	if arm, note, _ := armDecision(model.Window{}, 0, delayFrom(opened, 0), opened, true); !arm || note != "" {
		t.Errorf("no delay: arm=%v note=%q", arm, note)
	}
}

func TestTheMarkerCarriesTheDelayAndRefusesWhatItCannotRead(t *testing.T) {
	desc := withAutomergeMarker("| File | Change |\n", true, true, model.Window{}, 2*time.Hour)
	if !strings.HasSuffix(desc, "<!-- pinup:automerge direct delay=2h0m0s -->\n") {
		t.Fatalf("marker as written:\n%s", desc)
	}
	m, ok := readMarker(desc)
	if !ok || !m.direct || m.delay != 2*time.Hour || len(m.window.Raw) > 0 {
		t.Errorf("read back as %+v, %v", m, ok)
	}
	both := withAutomergeMarker("x\n", true, false, nightWindow, 2*time.Hour)
	if !strings.HasSuffix(both, "<!-- pinup:automerge delay=2h0m0s tz=Europe/Berlin schedule=* 3-5 * * * -->\n") {
		t.Fatalf("marker as written:\n%s", both)
	}
	if m, ok := readMarker(both); !ok || m.direct || m.delay != 2*time.Hour || !slices.Equal(m.window.Raw, nightWindow.Raw) {
		t.Errorf("read back as %+v, %v", m, ok)
	}
	for _, line := range []string{
		"<!-- pinup:automerge delay= -->",
		"<!-- pinup:automerge delay=2 hours -->",
		"<!-- pinup:automerge delay=-2h -->",
		"<!-- pinup:automerge delay=0s -->",
		"<!-- pinup:automerge direct delay=2h later -->",
		"<!-- pinup:automerge delay=2h direct -->",
	} {
		if _, ok := readMarker("x\n\n" + line); ok {
			t.Errorf("%q read as a marker", line)
		}
	}
	// A marker without a delay carries none, as every earlier pinup wrote it.
	if m, ok := readMarker("x\n\n" + directMarker); !ok || m.delay != 0 {
		t.Errorf("%q read as %+v, %v", directMarker, m, ok)
	}
}

// A run opens the request at once and does not arm it; the run after the
// delay arms it. Measured from the request's creation, not the run's.
func TestARunArmsADelayedRequestOnlyAfterTheDelay(t *testing.T) {
	for _, watch := range []bool{true, false} {
		t.Run(map[bool]string{true: "with the arm watch", false: "without it"}[watch], func(t *testing.T) {
			_, repo := fixture(t)
			pf := &platformfake.Platform{Verification: "verified"}
			b := model.Branch{Name: "pinup/major-vuln", Title: "update vuln to v3 [SECURITY]", UpdateKeys: []string{"vuln"},
				Edits: []model.Edit{edit("3.20", "3.21")}, Automerge: true, MergeDelay: "2 hours"}
			o := options(repo, pf)
			o.MergeWatch = watch
			o.Now, o.Clock = opened, func() time.Time { return opened }
			outcomes, err := Execute(context.Background(), plan(b), o)
			if err != nil {
				t.Fatal(err)
			}
			if len(pf.MRs) != 1 || pf.MRs[0].Automerge {
				t.Fatalf("the request was not opened, or opened armed: %+v", pf.MRs)
			}
			if len(outcomes) != 1 || !strings.Contains(outcomes[0].Message, "automerge deferred: waits 2h0m0s") {
				t.Errorf("the run's line does not say the merge waits: %+v", outcomes)
			}
			if m, ok := readMarker(pf.MRs[0].Description); !ok || m.delay != 2*time.Hour {
				t.Errorf("the marker lost the delay (%+v, %v):\n%s", m, ok, pf.MRs[0].Description)
			}
			pf.MRs[0].CreatedAt = opened

			// 13:55: still inside the delay; kept current, not armed.
			b.Edits = []model.Edit{edit("3.20", "3.22")}
			at := opened.Add(115 * time.Minute)
			o.Now, o.Clock = at, func() time.Time { return at }
			if _, err := Execute(context.Background(), plan(b), o); err != nil {
				t.Fatal(err)
			}
			if pf.MRs[0].Automerge || pf.Requests[len(pf.Requests)-1].Automerge {
				t.Error("armed before the delay passed")
			}

			// 14:05: past it; armed like any request.
			at = opened.Add(125 * time.Minute)
			o.Now, o.Clock = at, func() time.Time { return at }
			outcomes, err = Execute(context.Background(), plan(b), o)
			if err != nil {
				t.Fatal(err)
			}
			if !pf.Requests[len(pf.Requests)-1].Automerge {
				t.Errorf("not asked to arm after the delay: %+v", pf.Requests[len(pf.Requests)-1])
			}
			if strings.Contains(outcomes[0].Message, "deferred") {
				t.Errorf("reported deferred after the delay: %q", outcomes[0].Message)
			}
		})
	}
}

// A delay that does not parse withholds the merge and says so.
func TestARunWithholdsAMergeWhoseDelayDoesNotParse(t *testing.T) {
	_, repo := fixture(t)
	pf := &platformfake.Platform{Verification: "verified"}
	o := options(repo, pf)
	o.Clock = func() time.Time { return opened }
	p := plan(model.Branch{Name: "pinup/major-vuln", Title: "vuln", UpdateKeys: []string{"vuln"},
		Edits: []model.Edit{edit("3.20", "3.21")}, Automerge: true, MergeDelay: "soon"})
	if _, err := Execute(context.Background(), p, o); err != nil {
		t.Fatal(err)
	}
	if pf.MRs[0].Automerge {
		t.Error("armed with a delay nobody can read")
	}
	if _, ok := readMarker(pf.MRs[0].Description); ok {
		t.Errorf("the description asks the watch to merge it:\n%s", pf.MRs[0].Description)
	}
	if !slices.ContainsFunc(p.Warnings, func(w model.Warning) bool { return strings.Contains(w.Msg, "merge delay") }) {
		t.Errorf("no warning: %+v", p.Warnings)
	}
}

// delayed is an armable request opened at opened whose marker carries a
// two-hour delay.
func delayed(iid int) (publish.MergeRequest, string) {
	mr, k := armable(iid, "<!-- pinup:automerge direct delay=2h0m0s -->")
	mr.CreatedAt = opened
	return mr, k
}

func TestTheArmWatchArmsADelayedRequestOnlyAfterTheDelay(t *testing.T) {
	for _, tc := range []struct {
		name     string
		after    time.Duration
		armed    bool
		other    string
		pipeline string
		action   string
		calls    []string
	}{
		{"green an hour in: waits", time.Hour, false, "", "success", "deferred", nil},
		{"armed by the bot inside the delay: taken back", time.Hour, true, "", "running", "disarmed", []string{"CancelAutomerge"}},
		{"armed by a person inside the delay: theirs", time.Hour, true, "someone", "running", "skipped", []string{"CancelAutomerge"}},
		{"running after the delay: armed", 2*time.Hour + 5*time.Minute, false, "", "running", "armed", []string{"ArmAutomerge"}},
		{"green after the delay: merged", 2*time.Hour + 5*time.Minute, false, "", "success", "merged", []string{"ArmAutomerge"}},
		{"armed after the delay: left armed", 3 * time.Hour, true, "", "running", "skipped", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mr, k := delayed(1)
			mr.Automerge = tc.armed
			w := &platformfake.ArmWatcher{
				MRs:          []publish.MergeRequest{mr},
				Pipelines:    map[string]platformfake.Pipeline{k: {Status: tc.pipeline, SHA: "head"}},
				Authors:      map[string][]string{k: {botEmail}},
				MergeableNow: map[string]bool{k: tc.pipeline == "success"},
				ArmedByOther: map[string]string{k: tc.other},
			}
			got, err := ArmWatch(context.Background(), asBot(w), ArmWatchOptions{Label: "pinup", AuthorEmail: botEmail, BranchPrefix: "pinup/", Now: func() time.Time { return opened.Add(tc.after) }})
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0].Action != tc.action {
				t.Fatalf("got %v, want %s", got, tc.action)
			}
			if tc.action == "deferred" && !strings.Contains(got[0].Reason, "merges from 2026-12-20 14:00 UTC") {
				t.Errorf("the deferral does not say when: %q", got[0].Reason)
			}
			var writes []string
			for _, c := range w.Calls {
				name, _, _ := strings.Cut(c, " ")
				if name == "ArmAutomerge" || name == "MergeNow" || name == "CancelAutomerge" {
					writes = append(writes, name)
				}
			}
			if !slices.Equal(writes, tc.calls) {
				t.Errorf("writes %v, want %v (calls %v)", writes, tc.calls, w.Calls)
			}
		})
	}
}

// Without a clock, or without the request's creation time, the delay
// cannot be judged, and nothing is armed or merged.
func TestTheArmWatchLeavesADelayedRequestItCannotJudgeAlone(t *testing.T) {
	for name, tc := range map[string]struct {
		now     func() time.Time
		created time.Time
	}{
		"no clock":         {nil, opened},
		"no creation time": {func() time.Time { return opened.Add(3 * time.Hour) }, time.Time{}},
	} {
		t.Run(name, func(t *testing.T) {
			mr, k := delayed(1)
			mr.CreatedAt = tc.created
			w := &platformfake.ArmWatcher{
				MRs:          []publish.MergeRequest{mr},
				Pipelines:    map[string]platformfake.Pipeline{k: {Status: "success", SHA: "head"}},
				Authors:      map[string][]string{k: {botEmail}},
				MergeableNow: map[string]bool{k: true},
			}
			got, err := ArmWatch(context.Background(), asBot(w), ArmWatchOptions{Label: "pinup", AuthorEmail: botEmail, BranchPrefix: "pinup/", Now: tc.now})
			if err != nil {
				t.Fatal(err)
			}
			if got[0].Action != "skipped" || len(w.Armed)+len(w.Merged) > 0 {
				t.Errorf("got %v, armed %v, merged %v", got, w.Armed, w.Merged)
			}
		})
	}
}
