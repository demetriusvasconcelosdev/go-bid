# Go Bid

Run a local auction API with timed listings, bid history and atomic price updates.

## Run locally

Use Go 1.25 or newer and run `go run .`. This demo accepts caller-supplied names, keeps data in memory and does not support payments or identity verification. Use fictitious data only.

```sh
curl -i http://127.0.0.1:8080/auctions -H 'Content-Type: application/json' -d '{"seller":"Ada","title":"Desk","minimum_cents":5000,"deadline":"2099-01-01T12:00:00Z"}'
```

Use the returned Location header as the auction path. POST `{"bidder":"Alex","cents":5200}` to that path followed by `/bids`. GET the auction path for the current history. The last accepted bid leads until the deadline. A matching or lower bid returns HTTP 409.

## Project structure

The domain owns bidding rules. Application services accept a clock, ID source and auction store. The memory adapter serializes writes and returns independent snapshots. The HTTP adapter maps domain errors to responses.

## Verification

Run `go test -race ./...` and `go vet ./...`. The suite includes 100 competing bids, the deadline boundary and an HTTP lifecycle.
