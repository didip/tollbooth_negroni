## tollbooth_negroni

[Negroni](https://github.com/urfave/negroni) middleware for rate limiting HTTP requests.

Requires [tollbooth](https://github.com/didip/tollbooth) v9, Negroni v3 and Go 1.25 or newer.

## Five Minutes Tutorial

```go
package main

import (
	"net/http"

	"github.com/didip/tollbooth/v9"
	"github.com/didip/tollbooth/v9/limiter"
	"github.com/didip/tollbooth_negroni"
	"github.com/urfave/negroni/v3"
)

func HelloHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, world!"))
	})
}

func main() {
	// Create a limiter that allows 1 request per second.
	lmt := tollbooth.NewLimiter(1, nil)

	// Pick how to find the client IP address. Defaults to RemoteAddr.
	lmt.SetIPLookup(limiter.IPLookup{
		Name:           "X-Real-IP",
		IndexFromRight: 0,
	})

	mux := http.NewServeMux()

	mux.Handle("/", negroni.New(
		tollbooth_negroni.LimitHandler(lmt),
		negroni.Wrap(HelloHandler()),
	))

	n := negroni.Classic()
	n.UseHandler(mux)
	n.Run(":12345")
}
```
