package domain

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrInvalid = errors.New("invalid auction or bid")
	ErrClosed  = errors.New("bidding has ended")
	ErrPrice   = errors.New("a higher bid is required")
	ErrOwner   = errors.New("the seller cannot bid")
)

type Bid struct {
	Bidder string    `json:"bidder"`
	Cents  int64     `json:"cents"`
	At     time.Time `json:"at"`
}
type Auction struct {
	ID       string    `json:"id"`
	Seller   string    `json:"seller"`
	Title    string    `json:"title"`
	Reserve  int64     `json:"minimum_cents"`
	Deadline time.Time `json:"deadline"`
	History  []Bid     `json:"bids"`
}

func New(id, seller, title string, minimum int64, deadline, now time.Time) (Auction, error) {
	seller = strings.TrimSpace(seller)
	title = strings.TrimSpace(title)
	if id == "" || seller == "" || title == "" || minimum < 1 || !deadline.After(now) {
		return Auction{}, ErrInvalid
	}
	return Auction{ID: id, Seller: seller, Title: title, Reserve: minimum, Deadline: deadline, History: []Bid{}}, nil
}
func (a Auction) Leader() (Bid, bool) {
	if len(a.History) == 0 {
		return Bid{}, false
	}
	return a.History[len(a.History)-1], true
}
func (a *Auction) Offer(bidder string, cents int64, now time.Time) error {
	bidder = strings.TrimSpace(bidder)
	if !now.Before(a.Deadline) {
		return ErrClosed
	}
	if bidder == "" || cents < 1 {
		return ErrInvalid
	}
	if strings.EqualFold(bidder, a.Seller) {
		return ErrOwner
	}
	if last, ok := a.Leader(); cents < a.Reserve || (ok && cents <= last.Cents) {
		return ErrPrice
	}
	a.History = append(a.History, Bid{Bidder: bidder, Cents: cents, At: now})
	return nil
}
