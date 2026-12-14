package sso

import (
	"net/http"
	"testing"

	koelconfig "app/config"
)

func TestARepeatedProxyUserHeaderNamesNoOne(t *testing.T) {
	header := http.Header{"Remote-User": {"visitor@koel.dev", "admin@koel.dev"}}

	if user := UserOfProxyHeaders(header, koelconfig.SSO{ProxyAuthUserHeader: "remote-user"}); user != nil {
		t.Fatalf("got user %+v", user)
	}
}

func TestAnEmailIdentifierIsKeptAsTheEmailAndNamesTheUserWithoutAPreferredName(t *testing.T) {
	user := UserOfProxyHeaders(http.Header{"Remote-User": {"phan@koel.dev"}}, koelconfig.SSO{
		ProxyAuthUserHeader:          "remote-user",
		ProxyAuthPreferredNameHeader: "remote-preferred-name",
	})

	if user.Email != "phan@koel.dev" || user.Name != "phan@koel.dev" {
		t.Fatalf("unexpected proxied user %+v", user)
	}
}
