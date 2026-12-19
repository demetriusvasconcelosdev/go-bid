package domain

import (
	"testing"
	"time"
)

func TestAuction(t *testing.T) {
	now := time.Unix(1, 0)
	deadline := now.Add(time.Minute)
	a, err := New("a", "one", "Watch", 100, deadline, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		cents int64
		at    time.Time
		want  error
	}{
		{"ONE", 100, now, ErrOwner}, {"two", 99, now, ErrPrice}, {"two", 100, now, nil}, {"three", 100, now, ErrPrice}, {"three", 120, now, nil}, {"four", 150, deadline, ErrClosed},
	} {
		if got := a.Offer(tc.name, tc.cents, tc.at); got != tc.want {
			t.Fatal(tc, got)
		}
	}
	leader, ok := a.Leader()
	if !ok || leader.Bidder != "three" || len(a.History) != 2 {
		t.Fatal(a)
	}
}
