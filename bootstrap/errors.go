package bootstrap

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/web"

	koelconfig "app/config"
	"app/http/subsonicapi"
	"app/services"
	"app/services/errortracking"
)

func reportError(ctx context.Context, err error) {
	services.From(ctx).Errors.Report(ctx, err)
}

func warnOfInvalidSentryDSN(logs slog.Handler, env *config.Env) (slog.Handler, error) {
	dsn := koelconfig.SentryFromEnv(env).DSN
	if dsn != "" && !errortracking.IsValidDSN(dsn) {
		slog.New(logs).Error("SENTRY_LARAVEL_DSN isn't a valid Sentry DSN, so errors aren't sent to Sentry.")
	}

	return logs, nil
}

func renderError(r *web.Request, err error) *web.Response {
	if res := subsonicapi.RenderError(r, err); res != nil {
		return res
	}

	if res := renderMissingRow(r, err); res != nil {
		return res
	}

	return renderUnauthenticated(r, err)
}

// renderMissingRow keeps the table's name out of the message, which debug mode shows otherwise.
func renderMissingRow(r *web.Request, err error) *web.Response {
	if _, isMissingRow := errors.AsType[*db.NotFoundError](err); !isMissingRow || web.StatusOf(err) != http.StatusNotFound || !r.ExpectsJSON() {
		return nil
	}

	return web.JSON(map[string]string{"message": http.StatusText(http.StatusNotFound)}).WithStatus(http.StatusNotFound)
}

// renderUnauthenticated sends an app asking for JSON a 401 with an error, and a browser to the home page, which
// shows the login form.
func renderUnauthenticated(r *web.Request, err error) *web.Response {
	if !errors.Is(err, auth.ErrUnauthenticated) {
		return nil
	}

	if asksForJSON(r) {
		return web.JSON(map[string]string{"error": "Unauthenticated."}).WithStatus(http.StatusUnauthorized)
	}

	return web.Redirect("/")
}

// asksForJSON is unlike ExpectsJSON in that an API route alone doesn't ask, so a browser opening an API URL is still
// sent home. The player listening to live events does ask: it stops at a 401, but would take the home page for a
// connection that keeps breaking.
func asksForJSON(r *web.Request) bool {
	accepted := strings.TrimSpace(strings.Split(r.Header.Get("Accept"), ",")[0])
	acceptsAnything := accepted == "" || accepted == "*/*" || accepted == "*"

	return r.WantsJSON() || accepted == "text/event-stream" || r.IsAJAX() && acceptsAnything
}
