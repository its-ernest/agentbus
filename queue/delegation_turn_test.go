package queue

import (
	"testing"
)

// TestDelegatedLaneOverride reproduces issue: delegatedJob SQL is the sole
// lane classifier, so a misclassified turn has no second copy and no runtime
// correction. With jobs.delegated, SetDelegated overrides the SQL rule at
// runtime and Take / JobDelegated honor it immediately.
func TestDelegatedLaneOverride(t *testing.T) {
	q, _ := open(t)
	r := runner(t, q, 64)

	// A person's turn: SQL says not delegated (tree == session).
	p := job(t, q, "")
	if isDelegated(t, q, p) {
		t.Fatalf("person's turn is delegated before override: %+v", p)
	}

	// Force it into the delegated lane, correcting the SQL misclassification.
	if err := q.SetDelegated(DefaultTeam, p.ID, true); err != nil {
		t.Fatalf("SetDelegated: %v", err)
	}
	if d, err := q.JobDelegated(DefaultTeam, p.ID); err != nil || !d {
		t.Fatalf("JobDelegated after override: %v %v, want true", d, err)
	}

	// It now takes from the delegated lane.
	got, _, ok, _, err := q.Take(r.ID, lease, LaneDelegated)
	if err != nil || !ok || got.ID != p.ID {
		t.Fatalf("delegated lane did not take overridden turn: %v %v %s", ok, err, got.ID)
	}

	// And it is no longer available in the interactive lane.
	if _, ok := takeLane(t, q, r, LaneInteractive); ok {
		t.Fatal("interactive lane took an overridden delegated turn")
	}
}

// TestDelegatedLaneOverrideReverse confirms a delegated turn can be forced
// back into the person's lane at runtime.
func TestDelegatedLaneOverrideReverse(t *testing.T) {
	q, _ := open(t)
	r := runner(t, q, 64)

	// An agent-asked turn: SQL says delegated.
	a := delegated(t, q)
	if !isDelegated(t, q, a) {
		t.Fatalf("asked turn is not delegated before override: tree %q session %q", a.Tree, a.Session)
	}

	// Force it out of the delegated lane.
	if err := q.SetDelegated(DefaultTeam, a.ID, false); err != nil {
		t.Fatalf("SetDelegated: %v", err)
	}
	if d, err := q.JobDelegated(DefaultTeam, a.ID); err != nil || d {
		t.Fatalf("JobDelegated after reverse override: %v %v, want false", d, err)
	}

	// It takes from the interactive lane now.
	got, _, ok, _, err := q.Take(r.ID, lease, LaneInteractive)
	if err != nil || !ok || got.ID != a.ID {
		t.Fatalf("interactive lane did not take reverse-overridden turn: %v %v %s", ok, err, got.ID)
	}

	if _, ok := takeLane(t, q, r, LaneDelegated); ok {
		t.Fatal("delegated lane took a reverse-overridden person-turn")
	}
}
