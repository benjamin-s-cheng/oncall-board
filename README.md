# oncall-board

A Go desk that turns a page into a short on-call note. It refuses when the page does not actually mention the thing you asked about.

```
go test ./...
go run . "who is on kiln this Saturday"
```

Pages live in `data/`. The HTTP handler is `POST /ask`.
