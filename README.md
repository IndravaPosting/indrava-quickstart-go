# indrava-quickstart-go

Runnable Go starter for the [Indrava](https://indrava.net) API: list channels, upload media,
schedule a post. Standard library only, no dependencies.

## Run

```sh
git clone https://github.com/IndravaPosting/indrava-quickstart-go
cd indrava-quickstart-go
export INDRAVA_API_KEY=...        # app.indrava.net > Developers > API keys

go run . channels                          # list connected channels
go run . upload ./photo.jpg                # add a file to the media library
go run . schedule "Hello from the API"     # schedule a post for tomorrow
go run . schedule "With a picture" ./photo.jpg
```

Go 1.24 or newer. `INDRAVA_BASE_URL` overrides `https://api.indrava.net`. `go test ./...`
runs offline tests against a local server.

## Auth

Create an API key under **Developers** in the app. Scopes needed: `channels:read`,
`media:write` (upload), `posts:write` to save drafts, `posts:publish` to schedule or publish.
A key without `posts:publish` can only save drafts: change `Action` to `"draft"` in
`main.go`. Keep the key in the environment, never in code.

## Code

`client.go` is a 100-line client (bearer auth, JSON, one `APIError` with status and body, retry
on 429 honoring `Retry-After`). Copy `Client.JSON` to call any other operation:

```go
var overview any
c.JSON("GET", "/analytics/overview?from=2026-12-01T00:00:00Z&to=2026-12-08T00:00:00Z", nil, &overview)
```

## More

- Docs: https://indrava.forumulate.com
- Other starters and recipes: [indrava-examples](https://github.com/IndravaPosting/indrava-examples)

MIT licensed.
