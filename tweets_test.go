package main

import "testing"

func TestParseTweet(t *testing.T) {
	body := `{"url":"https:\/\/x.com\/a\/status\/1","author_name":"A","author_url":"https:\/\/x.com\/a","html":"\u003Cblockquote class=\"twitter-tweet\"\u003E\u003Cp lang=\"ja\" dir=\"ltr\"\u003Eone\u003Cbr\u003Etwo \u003Cscript\u003Ex\u003C\/script\u003E\u003Ca href=\"https:\/\/t.co\/zz\"\u003Epic.twitter.com\/zz\u003C\/a\u003E \u003Ca href=\"javascript:x\"\u003Ebad\u003C\/a\u003E\u003C\/p\u003E&mdash; A (@a) \u003Ca href=\"https:\/\/x.com\/a\/status\/1?ref_src=twsrc%5Etfw\"\u003E2025年8月31日\u003C\/a\u003E\u003C\/blockquote\u003E"}`
	got, err := parseTweet([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	want := `one<br>two x<a href="https://t.co/zz" target="_blank" rel="noopener nofollow ugc">pic.twitter.com/zz</a> bad`
	if string(got.Text) != want || got.Name != "A" || got.Handle != "a" || got.Date != "2025年8月31日" || got.Link != "https://x.com/a/status/1" {
		t.Errorf("got %+v", got)
	}
}

func TestIsTweetURL(t *testing.T) {
	for u, want := range map[string]bool{
		"https://x.com/a/status/1": true, "https://twitter.com/a/status/1": true, "https://www.x.com/a/status/1": true,
		"https://x.com/a": false, "https://example.com/a/status/1": false, "javascript:alert(1)": false,
	} {
		if isTweetURL(u) != want {
			t.Errorf("%s: want %v", u, want)
		}
	}
}
