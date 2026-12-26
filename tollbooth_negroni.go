// Package tollbooth_negroni provides rate-limiting middleware for Negroni.
package tollbooth_negroni

import (
	"net/http"

	"github.com/didip/tollbooth/v9"
	"github.com/didip/tollbooth/v9/limiter"
	"github.com/urfave/negroni/v3"
)

// LimitHandler returns Negroni middleware that rate-limits requests with lmt.
func LimitHandler(lmt *limiter.Limiter) negroni.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request, next http.HandlerFunc) {
		httpError := tollbooth.LimitByRequest(lmt, w, r)
		if httpError == nil {
			next(w, r)
			return
		}

		lmt.ExecOnLimitReached(w, r)
		if lmt.GetOverrideDefaultResponseWriter() {
			return
		}
		w.Header().Add("Content-Type", lmt.GetMessageContentType())
		w.WriteHeader(httpError.StatusCode)
		w.Write([]byte(httpError.Message))
	}
}
