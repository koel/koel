package feature_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/view"
	"go.laravel.com/vite"
	"go.laravel.com/web"

	"app/database/factories"
	"app/models"
	"app/services"
	"app/services/frontend"
	"app/services/tokens"
	"app/tests"
)

func TestTheHomePageTellsTheFrontendItsSettings(t *testing.T) {
	client := tests.New(t, tests.WithLiveEvents, laraveltest.Env(map[string]string{"APP_NAME": "</script><b>Koel"}))

	client.Get("/").
		AssertOK().
		AssertHeader("Cache-Control", "no-store").
		AssertSeeHTML("<title>&lt;/script&gt;&lt;b&gt;Koel</title>").
		AssertDontSeeHTML("</script><b>").
		AssertSeeHTML(`"build":"` + tests.BuildID + `"`).
		AssertSeeHTML(`"server_sent_events":true`).
		AssertSeeHTML(`"accepted_audio_extensions":["`).
		AssertSeeHTML(`"mailer_configured":false`).
		AssertSeeHTML(`src="/build/assets/app-abc123.js"`).
		AssertSeeHTML(`href="/build/assets/shared-789abc.css"`)
}

func TestTheRemoteControllerHasItsOwnPage(t *testing.T) {
	tests.New(t).Get("/remote").
		AssertOK().
		AssertHeader("Cache-Control", "no-store").
		AssertSeeHTML("Remote Controller</title>").
		AssertSeeHTML("/manifest-remote.json").
		AssertSeeHTML(`src="/build/assets/remote-def456.js"`)
}

func TestPlainURLsLoadTheApp(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/albums/1/songs", "/reset-password/cGF5bG9hZA==", "/embed/1/b3B0aW9ucw", "/search?q=a.b"} {
		client.Get(path).AssertOK().AssertSeeHTML("window.KOEL")
	}

	for _, path := range []string{"/api/missing", "/img/missing", "/build/assets/gone-123.js", "/storage/images/gone.webp", "/../.env"} {
		client.Get(path).AssertNotFound()
	}
}

func TestWithoutPlainURLsUnknownPagesStayUnknown(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"CLEAN_URLS_ENABLED": "false"}))

	client.Get("/").AssertOK().AssertSeeHTML(`"clean_urls":false`)
	client.Get("/albums").AssertNotFound()
}

func TestOtherSitesMayOnlyFramePagesThatShowEmbeds(t *testing.T) {
	client := tests.New(t)

	for path, want := range map[string]string{"/": "", "/embed/1/options": "", "/albums": "SAMEORIGIN"} {
		if got := client.Get(path).Header.Get("X-Frame-Options"); got != want {
			t.Errorf("%s answers with X-Frame-Options %q", path, got)
		}
	}

	withoutEmbeds := tests.New(t, laraveltest.Env(map[string]string{"EMBED_ENABLED": "false"}))
	withoutEmbeds.Get("/").AssertHeader("X-Frame-Options", "SAMEORIGIN")
}

func TestAVisitorOfTheDemoIsLoggedInToTheirAccount(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"KOEL_DEMO": "true"}))

	client.Get("/").AssertOK().AssertSeeHTML(`window.KOEL.demo_account = {"email":"`)
}

func TestOnlyAnAllowedProxyLogsAUserIn(t *testing.T) {
	proxied := laraveltest.Env(map[string]string{"PROXY_AUTH_ENABLED": "true", "PROXY_AUTH_ALLOW_LIST": "10.0.0.0/8"})
	client := tests.New(t, proxied)
	alice := client.WithHeader("Remote-User", "alice")

	alice.WithIP("10.1.2.3").Get("/").AssertOK().AssertDontSeeHTML("auth_token")

	tests.Plus(client)

	alice.WithIP("203.0.113.7").WithHeader("X-Forwarded-For", "10.1.2.3").Get("/").AssertOK().AssertDontSeeHTML("auth_token")
	client.AssertDatabaseCount("users", 0)

	alice.WithIP("10.1.2.3").Get("/albums").AssertOK().AssertSeeHTML(`window.KOEL.auth_token = {"token":"`)

	user, err := model.Query[models.User]().First(client.Context())
	if err != nil || user.Email != "alice@reverse.proxy" {
		t.Fatalf("the proxy's user is %v, %v", user.Email, err)
	}
}

func TestTheHomePageAsksForTheSecondStepOfALoginThatMiddlewareHandsOver(t *testing.T) {
	handOver := laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Middleware = func(stacks *laravel.Middleware, _ *config.Config) {
			stacks.Web.Append(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
				return next(view.Share(r, "two_factor_login_token", "login-token-abc"))
			}))
		}
	})

	tests.New(t, handOver).Get("/").AssertOK().AssertSeeHTML(`window.KOEL.two_factor_login_token = "login-token-abc"`)
}

func TestTheHomePageLogsInWithATokenThatMiddlewareHandsOver(t *testing.T) {
	handOver := laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Middleware = func(stacks *laravel.Middleware, _ *config.Config) {
			stacks.Web.Append(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
				return next(view.Share(r, "auth_token", tokens.Composite{Token: "token-abc", AudioToken: "audio-abc"}))
			}))
		}
	})

	tests.New(t, handOver).Get("/").AssertOK().
		AssertSeeHTML(`window.KOEL.auth_token = {"token":"token-abc","audio-token":"audio-abc"}`)
}

func TestLinksAreSecureWhenHTTPSIsForced(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"FORCE_HTTPS": "true"}))

	client.Get("/manifest.json").AssertJSONPath("start_url", "https://example.com/")
	client.Get("/manifest-remote.json").AssertJSONPath("start_url", "https://example.com/remote")
}

func TestTheManifestsNameTheBrand(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_NAME": "Jukebox"}))

	client.Get("/manifest.json").
		AssertHeader("Content-Type", "application/manifest+json").
		AssertJSONPath("name", "Jukebox")
	client.Get("/manifest-remote.json").AssertJSONPath("name", "Jukebox Remote Controller")
}

func TestBrowsersKeepOnlyHashedFiles(t *testing.T) {
	client := tests.New(t)

	script := client.Get("/build/assets/app-abc123.js").
		AssertOK().
		AssertHeader("Cache-Control", "public, max-age=31536000, immutable")
	if !strings.HasPrefix(script.Body, "console.log") {
		t.Errorf("the script is %q", script.Body)
	}

	config := client.Get("/browserconfig.xml").AssertOK().AssertHeader("Cache-Control", "no-cache")
	client.WithHeader("If-None-Match", config.Header.Get("ETag")).Get("/browserconfig.xml").AssertStatus(304)
}

func TestFrontendFilesAreCompressedUnlessAPartIsAskedFor(t *testing.T) {
	client := tests.New(t).WithHeader("Accept-Encoding", "gzip, zstd")

	client.Get("/build/assets/app-abc123.js").
		AssertHeader("Content-Encoding", "gzip").
		AssertHeader("Vary", "Accept-Encoding")

	part := client.WithHeader("Range", "bytes=0-6").Get("/build/assets/app-abc123.js").AssertStatus(206)
	if part.Body != "console" {
		t.Errorf("the first seven bytes are %q", part.Body)
	}
}

func TestBrowsersThatTakeBrotliGetTheCopyFromTheBuild(t *testing.T) {
	client := tests.New(t)
	browser := client.WithHeader("Accept-Encoding", "gzip, deflate, br, zstd")

	script := browser.Get("/build/assets/app-abc123.js").
		AssertOK().
		AssertHeader("Content-Encoding", "br").
		AssertHeader("Content-Type", "text/javascript; charset=utf-8").
		AssertHeader("Content-Length", "13").
		AssertHeader("Vary", "Accept-Encoding")
	if script.Body != "a Brotli copy" {
		t.Errorf("the script is %q", script.Body)
	}

	browser.WithHeader("Range", "bytes=0-6").Get("/build/assets/app-abc123.js").
		AssertStatus(206).
		AssertHeaderMissing("Content-Encoding")
	client.WithHeader("Accept-Encoding", "gzip, br;q=0").Get("/build/assets/app-abc123.js").
		AssertHeader("Content-Encoding", "gzip")
	browser.Get("/browserconfig.xml").AssertOK().AssertHeaderMissing("Content-Encoding")
	client.Get("/build/assets/app-abc123.js.br").AssertNotFound()
}

func TestOpenTabsHearOfANewBuild(t *testing.T) {
	client := tests.New(t, tests.WithLiveEvents)
	user := client.Create(factories.User)

	client.Command("koel:announce-update").AssertSuccessful()

	events := tests.EventsNamed(t, client, "app.updated")
	if len(events) != 1 || events[0].Payload != `{"build":"`+tests.BuildID+`"}` || !events[0].IsForUser(user) {
		t.Fatalf("the browsers hear %v", events)
	}
	client.Get("/api/ping").AssertOK().AssertHeader("X-Koel-Build", tests.BuildID)
}

func TestAMissingFrontendBuildIsExplained(t *testing.T) {
	client := tests.New(t)
	services.From(client.Context()).Frontend = frontend.New(fstest.MapFS{})

	for _, path := range []string{"/", "/remote"} {
		client.Get(path).AssertStatus(503).AssertSee("pnpm run build")
	}
	client.Command("koel:announce-update").AssertSuccessful().AssertErrorOutputContains("nothing to announce")
}

func TestThePageLoadsFromVitesDevServerWhileItRuns(t *testing.T) {
	client := tests.New(t)
	hotFile := filepath.Join(t.TempDir(), "hot")
	if err := os.WriteFile(hotFile, []byte("http://localhost:5173"), 0o600); err != nil {
		t.Fatal(err)
	}
	vite.From(client.Context()).HotFile = hotFile

	client.Get("/").
		AssertOK().
		AssertSeeHTML(`src="http://localhost:5173/resources/assets/js/app.ts"`).
		AssertSeeHTML(`"build":null`)
}
