package memory_test

import (
	"go-bid/internal/application"
	"go-bid/internal/memory"
	"sync"
	"testing"
	"time"
)

func TestCompetingBids(t *testing.T) {
	now := time.Now()
	s := application.Service{Repo: memory.New(), Now: func() time.Time { return now }, ID: func() string { return "a" }}
	if _, err := s.List("alice", "Book", 1, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 1; i <= 100; i++ {
		wg.Go(func() { s.Bid("a", "guest", int64(i)) })
	}
	wg.Wait()
	auction, err := s.Lookup("a")
	if err != nil {
		t.Fatal(err)
	}
	if leader, ok := auction.Leader(); !ok || leader.Cents != 100 {
		t.Fatal(auction)
	}
	for i, bid := range auction.History {
		if i > 0 && bid.Cents <= auction.History[i-1].Cents {
			t.Fatal(auction)
		}
	}
	auction.History[0].Cents = 0
	saved, _ := s.Lookup("a")
	if saved.History[0].Cents == 0 {
		t.Fatal("snapshot leaked")
	}
}
