package application

import (
	"errors"
	"go-bid/internal/domain"
	"time"
)

var ErrMissing = errors.New("auction not found")
var ErrExists = errors.New("auction already exists")

// Update serializes each change and discards it when the callback returns an error.
type Auctions interface {
	Add(domain.Auction) error
	Get(id string) (domain.Auction, error)
	Update(id string, change func(*domain.Auction) error) error
}
type Service struct {
	Repo Auctions
	Now  func() time.Time
	ID   func() string
}

func (s Service) List(seller, title string, minimum int64, deadline time.Time) (domain.Auction, error) {
	a, err := domain.New(s.ID(), seller, title, minimum, deadline, s.Now())
	if err != nil {
		return domain.Auction{}, err
	}
	return a, s.Repo.Add(a)
}
func (s Service) Lookup(id string) (domain.Auction, error) { return s.Repo.Get(id) }
func (s Service) Bid(id, bidder string, cents int64) error {
	return s.Repo.Update(id, func(a *domain.Auction) error { return a.Offer(bidder, cents, s.Now()) })
}
