package middleware

import (
	"net/http"
	"strings"

	"github.com/klauspost/compress/gzhttp"
	"go.laravel.com/web"

	"app/services"
)

// The only possible error is a wrong option.
var compressWithGzip, _ = gzhttp.NewWrapper(gzhttp.EnableZstd(false))

// FrontendFiles serves the web app's files from the binary, compressed when the browser takes that.
var FrontendFiles = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	frontend := services.From(r).Frontend
	isRead := r.Method == http.MethodGet || r.Method == http.MethodHead
	if !isRead || !frontend.HasFile(r.URL.Path) {
		return next(r)
	}

	return web.WrapHandler(compressWithGzip(frontend))(r)
})

// BuildHeader lets open tabs compare the server's version with their own.
var BuildHeader = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	response := next(r)
	if build := services.From(r).Frontend.BuildID(r); build != "" {
		response.WithHeader("X-Koel-Build", build)
	}

	return response
})

// FramedEmbeds lets other sites show embeds in a frame, which the framework forbids for every page. Embed codes from
// before plain URLs load the home page: /#/embed/….
var FramedEmbeds = web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
	response := next(r)
	if services.From(r).Koel.AllowsEmbedding && mayShowEmbed(r.URL.Path) {
		response.Header.Del("X-Frame-Options")
	}

	return response
})

func mayShowEmbed(path string) bool {
	return path == "/" || strings.HasPrefix(path, "/embed/")
}
