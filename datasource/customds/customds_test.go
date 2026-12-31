// SPDX-FileCopyrightText: 2026 Kai Ole Hartwig <mail@ole-hartwig.eu>
// SPDX-License-Identifier: Apache-2.0

package customds

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ohartwig/pinup/fake/harness"
	"github.com/ohartwig/pinup/httpx"
	"github.com/ohartwig/pinup/lookup"
	"github.com/ohartwig/pinup/model"
)

func client(rt http.RoundTripper) *httpx.Client {
	return httpx.New(httpx.Options{Transport: rt, Now: func() time.Time { return time.Unix(0, 0) }, Sleep: func(time.Duration) {}})
}

// The estate's protonpass datasource, against the payload shape the
// endpoint serves.
func TestProtonpassTransform(t *testing.T) {
	served := 0
	rt := harness.NewRefusingTransport(t).Handle("proton.me", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		served++
		if r.URL.Path != "/download/pass-cli/versions.json" {
			w.WriteHeader(404)
			return
		}
		w.Write([]byte(`{"passCliVersions":[{"version":"1.2.3","os":"linux"},{"version":"1.3.0","os":"linux"}]}`))
	}))
	ds := New(model.CustomDatasource{
		Name: "protonpass", Format: "json",
		DefaultRegistryURLTemplate: "https://proton.me/download/pass-cli/versions.json",
		TransformTemplates:         []string{`{ "releases": [ { "version": passCliVersions.version } ] }`},
	}, client(rt))
	if ds.Name() != "custom.protonpass" {
		t.Errorf("name %q", ds.Name())
	}
	rs, err := ds.Releases(context.Background(), lookup.Ref{Datasource: "custom.protonpass", PackageName: "pass-cli"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range rs.Releases {
		got = append(got, r.Version)
	}
	if strings.Join(got, ",") != "1.2.3,1.3.0" || served != 1 {
		t.Errorf("versions %v, served %d", got, served)
	}
}

func TestPackageNameTemplateAndPlainFormat(t *testing.T) {
	rt := harness.NewRefusingTransport(t).Handle("idx.example.org", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/go-1.27.txt" {
			w.Write([]byte("# versions\n1.27.0-r0\n\n1.27.1-r0\n"))
			return
		}
		w.WriteHeader(404)
	}))
	ds := New(model.CustomDatasource{Name: "plainidx", Format: "plain", DefaultRegistryURLTemplate: "https://idx.example.org/{{packageName}}.txt"}, client(rt))
	rs, err := ds.Releases(context.Background(), lookup.Ref{PackageName: "go-1.27"})
	if err != nil || len(rs.Releases) != 2 || rs.Releases[1].Version != "1.27.1-r0" {
		t.Fatalf("plain: %+v %v", rs, err)
	}
	// A transform that yields no releases list is an error, not an empty
	// answer; a missing package is the status error.
	bad := New(model.CustomDatasource{Name: "bad", Format: "plain", DefaultRegistryURLTemplate: "https://idx.example.org/{{packageName}}.txt",
		TransformTemplates: []string{`{ "nothing": releases }`}}, client(rt))
	if _, err := bad.Releases(context.Background(), lookup.Ref{PackageName: "go-1.27"}); err == nil || !strings.Contains(err.Error(), "no releases list") {
		t.Errorf("want a no-releases error, got %v", err)
	}
	if _, err := ds.Releases(context.Background(), lookup.Ref{PackageName: "nonesuch"}); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("want a 404 error, got %v", err)
	}
}

// RegistryURL is the URL Releases asks: the rendered template, for
// --own-hosts to read. No URL without a template.
func TestRegistryURLIsTheRenderedTemplate(t *testing.T) {
	ds := New(model.CustomDatasource{Name: "koh-snapshot", DefaultRegistryURLTemplate: "https://bucket.example.org/koh/{{packageName}}/index.json"}, client(nil))
	if u, ok := ds.RegistryURL(lookup.Ref{PackageName: "aarch64"}); !ok || u != "https://bucket.example.org/koh/aarch64/index.json" {
		t.Errorf("RegistryURL = %q, %v", u, ok)
	}
	none := New(model.CustomDatasource{Name: "none"}, client(nil))
	if u, ok := none.RegistryURL(lookup.Ref{PackageName: "aarch64"}); ok {
		t.Errorf("no template must give no URL, got %q", u)
	}
}

// format html: every <a href> as a release string, the path kept as
// written, read by a tokenizer rather than a pattern over the text.
func TestHTMLFormat(t *testing.T) {
	page := `<!DOCTYPE html><html><head>
<!-- old > <a href="cacert-1999-01-01.pem">commented out</a> -->
<script>var s = '<a href="cacert-1998-01-01.pem">';</script>
<style>a[href="x"] { color: red }</style>
</head><body>
<p>Bundles: <a class="dl" href="/ca/cacert-2026-12-03.pem">2026-12-03</a>
<A HREF='https://curl.se/ca/cacert-2026-09-08.pem' title="a > b">older</A>
<a href=cacert-2026-06-02.pem>unquoted</a>
<a href="/ca/cacert-2026-12-03.pem">again</a>
<a href="">empty</a><a name="top">no href</a>
<a href="q?a=1&amp;b=2" href="second">entity, repeated attribute</a>
<img src="cacert-1997-01-01.pem"> 1 < 2
</body></html>`
	rt := harness.NewRefusingTransport(t).Handle("curl.example.org", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/docs/caextract.html":
			if r.Header.Get("Accept") != "text/html" {
				t.Errorf("accept %q", r.Header.Get("Accept"))
			}
			w.Write([]byte(page))
		case "/empty.html":
			w.Write([]byte("<html><body><p>no links here</p></body></html>"))
		case "/big.html":
			w.Write([]byte(strings.Repeat(`<a href="x">x</a>`, 200)))
		default:
			w.WriteHeader(404)
		}
	}))
	def := model.CustomDatasource{Name: "curl-cacert", Format: "html", DefaultRegistryURLTemplate: "https://curl.example.org/{{packageName}}"}
	rs, err := New(def, client(rt)).Releases(context.Background(), lookup.Ref{PackageName: "docs/caextract.html"})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, r := range rs.Releases {
		got = append(got, r.Version)
	}
	want := "/ca/cacert-2026-12-03.pem,https://curl.se/ca/cacert-2026-09-08.pem,cacert-2026-06-02.pem,q?a=1&b=2"
	if strings.Join(got, ",") != want {
		t.Errorf("hrefs\n got %v\nwant %v", strings.Join(got, ","), want)
	}

	// No links: no releases, and no error.
	rs, err = New(def, client(rt)).Releases(context.Background(), lookup.Ref{PackageName: "empty.html"})
	if err != nil || len(rs.Releases) != 0 {
		t.Errorf("a page without links: %+v %v", rs, err)
	}

	// The response cap holds for html as for json and plain.
	small := httpx.New(httpx.Options{Transport: rt, MaxBody: 1024, Now: func() time.Time { return time.Unix(0, 0) }, Sleep: func(time.Duration) {}})
	if _, err := New(def, small).Releases(context.Background(), lookup.Ref{PackageName: "big.html"}); err == nil || !strings.Contains(err.Error(), "exceeds") {
		t.Errorf("an oversized page must be refused: %v", err)
	}

	// Unknown formats still name the three.
	bad := model.CustomDatasource{Name: "x", Format: "xml", DefaultRegistryURLTemplate: "https://curl.example.org/{{packageName}}"}
	if _, err := New(bad, client(rt)).Releases(context.Background(), lookup.Ref{PackageName: "empty.html"}); err == nil || !strings.Contains(err.Error(), "json, plain, html") {
		t.Errorf("format xml: %v", err)
	}
}

// The tokenizer on its own: unterminated constructs end the scan quietly.
func TestHrefsUnterminated(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{`<a href="a">x</a><!-- open`, "a"},
		{`<a href="a"><script>no end`, "a"},
		{`<a href="b`, ""},
		{`<a href=c`, "c"},
		{`text < more <a href="d">`, "d"},
	} {
		if got := strings.Join(hrefs([]byte(c.in)), ","); got != c.want {
			t.Errorf("%q: got %q, want %q", c.in, got, c.want)
		}
	}
}
