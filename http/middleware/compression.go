package middleware

import (
	"net/http"

	"github.com/klauspost/compress/gzhttp"
	"go.laravel.com/web"
)

// The only possible error is a wrong option.
var compressAnswerWithGzip, _ = gzhttp.NewWrapper(
	gzhttp.EnableZstd(false),
	gzhttp.ContentTypes([]string{"application/json", "application/xml", "text/javascript"}),
)

// CompressedAnswers gzips JSON, XML and JSONP answers when the client takes that. Streams and files, such as audio and
// live events, go out as they are.
var CompressedAnswers = web.WrapMiddleware(compressAnswers)

func compressAnswers(next http.Handler) http.Handler {
	return compressAnswerWithGzip(next)
}
