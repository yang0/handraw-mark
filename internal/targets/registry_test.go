package targets

import "testing"

func TestDiscoverURLAndBuiltin(t *testing.T) {
	urlRes := Discover("https://handraw-style.com")
	if !urlRes.Matched || urlRes.Method != "url" || urlRes.ResolvedURL != "https://handraw-style.com" {
		t.Fatalf("unexpected url discovery: %+v", urlRes)
	}

	hrRes := Discover("手绘风客户端首页")
	if !hrRes.Matched || hrRes.Target == nil || hrRes.Target.ID != "handraw-client" {
		t.Fatalf("expected handraw-client match, got: %+v", hrRes)
	}
}
