package queue

import (
	"testing"
)

// TestDelegatedTurnClassifiedAtCreation validates issue fix: a turn's
// lane is set when the job is made, from links.chain.by, not re-derived at
// take time. Agent-asked turns (Chain.By set) are delegated (1); person- and
// other-initiated turns are left NULL so the existing SQL rule decides them.
func TestDelegatedTurnClassifiedAtCreation(t *testing.T) {
	q, _ := open(t)
	r := runner(t, q, 64)

	// Person-initiated turn: no Chain.By → delegated NULL → SQL says
	// interactive → takes from LaneInteractive, never LaneDelegated.
	p := job(t, q, "")
	if isDelegated(t, q, p) {
		t.Fatalf("person's turn is delegated at creation: %+v", p)
	}
	got, _, ok, _, err := q.Take(r.ID, lease, LaneInteractive)
	if err != nil || !ok || got.ID != p.ID {
		t.Fatalf("interactive lane did not take person's turn: %v %v %s", ok, err, got.ID)
	}
	if _, ok := takeLane(t, q, r, LaneDelegated); ok {
		t.Fatal("delegated lane took a person's turn")
	}

	// Agent-asked turn: Chain.By set → delegated (1) → takes from LaneDelegated,
	// never LaneInteractive.
	a := delegated(t, q)
	if !isDelegated(t, q, a) {
		t.Fatalf("asked turn is not delegated at creation: tree %q session %q", a.Tree, a.Session)
	}
	got, _, ok, _, err = q.Take(r.ID, lease, LaneDelegated)
	if err != nil || !ok || got.ID != a.ID {
		t.Fatalf("delegated lane did not take asked turn: %v %v %s", ok, err, got.ID)
	}
	if _, ok := takeLane(t, q, r, LaneInteractive); ok {
		t.Fatal("interactive lane took a delegated turn")
	}
}

// TestDelegatedRuntimeOverride validates SetDelegated as the manual override
// for exceptional cases where the creation-time classification needs
// correction.
func TestDelegatedRuntimeOverride(t *testing.T) {
	q, _ := open(t)
	r := runner(t, q, 64)

	// Person's turn is interactive at creation (delegated NULL → SQL).
	p := job(t, q, "")
	if isDelegated(t, q, p) {
		t.Fatalf("person's turn is delegated before override: %+v", p)
	}

	// Override it to delegated: it moves to the delegated lane.
	if err := q.SetDelegated(DefaultTeam, p.ID, true); err != nil {
		t.Fatalf("SetDelegated: %v", err)
	}
	if d, err := q.JobDelegated(DefaultTeam, p.ID); err != nil || !d {
		t.Fatalf("JobDelegated after override: %v %v, want true", d, err)
	}
	got, _, ok, _, err := q.Take(r.ID, lease, LaneDelegated)
	if err != nil || !ok || got.ID != p.ID {
		t.Fatalf("delegated lane did not take overridden turn: %v %v %s", ok, err, got.ID)
	}

	// A fresh person's turn, overridden back to interactive, takes from
	// LaneInteractive.
	p2 := job(t, q, "")
	if err := q.SetDelegated(DefaultTeam, p2.ID, false); err != nil {
		t.Fatalf("SetDelegated reverse: %v", err)
	}
	if d, err := q.JobDelegated(DefaultTeam, p2.ID); err != nil || d {
		t.Fatalf("JobDelegated after reverse override: %v %v, want false", d, err)
	}
	got, _, ok, _, err = q.Take(r.ID, lease, LaneInteractive)
	if err != nil || !ok || got.ID != p2.ID {
		t.Fatalf("interactive lane did not take reverse-overridden turn: %v %v %s", ok, err, got.ID)
	}
	if _, ok := takeLane(t, q, r, LaneDelegated); ok {
		t.Fatal("delegated lane took a reverse-overridden person-turn")
	}
}

// TestNonTurnJobsAreNotClassified validates that non-turn job kinds (put_away,
// discard) are not assigned a delegated value (NULL), so they are never
// classified as either lane by the stored column.
func TestNonTurnJobsAreNotClassified(t *testing.T) {
	q, _ := open(t)

	// A put_away job: not a turn → delegated stays NULL.
	j, _, err := q.Create(DefaultTeam, KindPutAway, "pa", Spec{Machine: "m"}, Links{})
	if err != nil {
		t.Fatalf("create put_away: %v", err)
	}
	d, err := q.JobDelegated(DefaultTeam, j.ID)
	if err != nil || d {
		t.Fatalf("put_away is delegated: %v %v, want NULL→SQL", d, err)
	}

	// A discard job: same.
	j2, _, err := q.Create(DefaultTeam, KindDiscard, "dc", Spec{Machine: "m"}, Links{})
	if err != nil {
		t.Fatalf("create discard: %v", err)
	}
	d, err = q.JobDelegated(DefaultTeam, j2.ID)
	if err != nil || d {
		t.Fatalf("discard is delegated: %v %v, want NULL→SQL", d, err)
	}
}
