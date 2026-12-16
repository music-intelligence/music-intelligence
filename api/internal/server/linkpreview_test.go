package server

import (
	"reflect"
	"testing"
)

func TestLinkURLs(t *testing.T) {
	cases := map[string][]string{
		"see https://a.com/x.":                                                  {"https://a.com/x"},
		"(https://a.com/wiki/Foo_(bar)) ok":                                     {"https://a.com/wiki/Foo_(bar)"},
		"quiet <https://a.com> please":                                          nil,
		"`https://a.com` and ```\nhttps://b.com\n```":                           nil,
		"||https://spoiler.com||":                                               nil,
		"[site](https://a.com/p) and https://b.com":                             {"https://a.com/p", "https://b.com"},
		"https://a.com https://a.com https://b.com https://c.com https://d.com": {"https://a.com", "https://b.com", "https://c.com"},
		"ftp://x.com javascript:alert(1) https://u:p@x.com":                     nil,
	}
	for in, want := range cases {
		if got := linkURLs(in); !reflect.DeepEqual(got, want) {
			t.Errorf("linkURLs(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPreviewFrom(t *testing.T) {
	str := func(s string) *string { return &s }
	num := func(n float64) *float64 { return &n }
	if _, err := previewFrom("https://x.com", linkMeta{Title: str("x"), SafetyTags: []string{"adult"}}); err == nil {
		t.Error("a flagged page must get no preview")
	}
	if _, err := previewFrom("https://x.com", linkMeta{}); err == nil {
		t.Error("nothing to show: no preview")
	}
	p, err := previewFrom("https://www.x.com/a", linkMeta{
		Title: str("  A   title "), Image: &linkMetaImage{URL: str("https://x.com/i.png"), Width: num(1200), Height: num(630)},
		Favicon: []byte(`{"url":"javascript:alert(1)"}`), OG: map[string]string{"og:site_name": "X Site"},
	})
	if err != nil || p.Title != "A title" || p.Site != "X Site" || !p.Large || p.ImageSrc != "https://x.com/i.png" || p.FaviconSrc != "" {
		t.Errorf("previewFrom = %+v, %v", p, err)
	}
}

func TestPublicOnly(t *testing.T) {
	for _, a := range []string{"127.0.0.1:80", "10.0.0.5:443", "192.168.1.1:80", "169.254.169.254:80", "[::1]:80", "100.64.0.1:80", "0.0.0.0:80"} {
		if publicOnly("tcp", a, nil) == nil {
			t.Errorf("%s should be refused", a)
		}
	}
	if err := publicOnly("tcp", "93.184.216.34:443", nil); err != nil {
		t.Errorf("public address refused: %v", err)
	}
}
