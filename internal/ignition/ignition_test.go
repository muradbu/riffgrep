package ignition

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

type testRoundTripper func(*http.Request) (*http.Response, error)

func (f testRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func testResponse(req *http.Request, status int, body string, header http.Header) *http.Response {
	if header == nil {
		header = make(http.Header)
	}
	return &http.Response{
		StatusCode: status,
		Status:     fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Header:     header,
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}
}

func TestLinkSendsBrowserFetchMetadata(t *testing.T) {
	toggle := Base + "/user/collectedcdlcs/toggle/73388?platform=pc&signature=test"
	download := Base + "/cdlc/73388/download?signature=test"
	page := `<html><head><meta name="csrf-token" content="token">` +
		`<title>CustomsForge | Ignition4 | Artist - Song by Creator</title></head>` +
		`<body><a href="` + toggle + `" title="Download PC">Windows</a></body></html>`

	var patchHeader, downloadHeader http.Header
	transport := testRoundTripper(func(req *http.Request) (*http.Response, error) {
		switch {
		case req.Method == http.MethodGet && req.URL.Path == "/cdlc/73388":
			return testResponse(req, http.StatusOK, page, nil), nil
		case req.Method == http.MethodPatch && req.URL.Path == "/user/collectedcdlcs/toggle/73388":
			patchHeader = req.Header.Clone()
			body := `{"success":true,"downloadLink":"` + download + `"}`
			return testResponse(req, http.StatusOK, body, http.Header{
				"Content-Type": []string{"application/json"},
			}), nil
		case req.Method == http.MethodGet && req.URL.Path == "/cdlc/73388/download":
			downloadHeader = req.Header.Clone()
			header := make(http.Header)
			header.Set("Location", "https://www.mediafire.com/file/example/file")
			return testResponse(req, http.StatusFound, "", header), nil
		default:
			return nil, fmt.Errorf("unexpected request: %s %s", req.Method, req.URL)
		}
	})

	client := &Client{http: &http.Client{Transport: transport}}
	link, err := client.Link(context.Background(), CDLC{ID: 73388}, PC)
	if err != nil {
		t.Fatal(err)
	}
	if link != "https://www.mediafire.com/file/example/file" {
		t.Fatalf("unexpected link %q", link)
	}

	for name, want := range map[string]string{
		"Sec-Fetch-Site": "same-origin",
		"Sec-Fetch-Mode": "cors",
		"Sec-Fetch-Dest": "empty",
	} {
		if got := patchHeader.Get(name); got != want {
			t.Errorf("PATCH %s = %q, want %q", name, got, want)
		}
	}
	for name, want := range map[string]string{
		"Sec-Fetch-Site": "same-origin",
		"Sec-Fetch-Mode": "navigate",
		"Sec-Fetch-Dest": "document",
	} {
		if got := downloadHeader.Get(name); got != want {
			t.Errorf("download %s = %q, want %q", name, got, want)
		}
	}
}
