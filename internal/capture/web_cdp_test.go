package capture

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestParseStepFlag(t *testing.T) {
	act, err := ParseStepFlag("click:四格治愈漫画")
	if err != nil || act.Type != "click" || act.Target != "四格治愈漫画" {
		t.Fatalf("unexpected click parse: %+v, err=%v", act, err)
	}

	act, err = ParseStepFlag("fill:css:#prompt=一只橘猫在写代码")
	if err != nil || act.Type != "fill" || act.Target != "css:#prompt" || act.Value != "一只橘猫在写代码" {
		t.Fatalf("unexpected fill parse: %+v, err=%v", act, err)
	}

	act, err = ParseStepFlag("wait:1200")
	if err != nil || act.Type != "wait" || act.WaitMs != 1200 {
		t.Fatalf("unexpected wait ms parse: %+v, err=%v", act, err)
	}

	act, err = ParseStepFlag("wait:css:.done")
	if err != nil || act.Type != "wait" || act.Target != "css:.done" {
		t.Fatalf("unexpected wait css parse: %+v, err=%v", act, err)
	}

	act, err = ParseStepFlag("snap:02-filled:填写分镜文案")
	if err != nil || act.Type != "snap" || act.Name != "02-filled" || act.Title != "填写分镜文案" {
		t.Fatalf("unexpected snap parse: %+v, err=%v", act, err)
	}
}

func TestCaptureWebSequenceInteractive(t *testing.T) {
	const htmlPage = `<!doctype html>
<html>
<head><meta charset="utf-8"><title>交互测试页</title></head>
<body style="font-family:sans-serif;padding:40px;background:#faf7f0">
  <h1>漫画推文测试</h1>
  <textarea id="prompt-box" placeholder="输入漫画剧情" style="width:400px;height:80px"></textarea><br>
  <button id="go-btn" style="margin-top:12px;padding:10px 20px">带入工作台</button>
  <div id="result" style="margin-top:20px;font-size:20px"></div>
  <script>
    document.getElementById('go-btn').addEventListener('click', () => {
      const v = document.getElementById('prompt-box').value;
      document.getElementById('result').textContent = '已带入：' + v;
    });
  </script>
</body>
</html>`

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(htmlPage))
	}))
	defer ts.Close()

	seq, err := CaptureWebSequence(context.Background(), WebOptions{
		URL:    ts.URL,
		Width:  960,
		Height: 600,
		WaitMs: 200,
		Steps: []WebAction{
			{Type: "snap", Name: "01-initial", Title: "初始界面"},
			{Type: "fill", Target: "css:#prompt-box", Value: "橘猫按关机键的四格漫画", WaitMs: 150},
			{Type: "click", Target: "带入工作台", WaitMs: 200},
			{Type: "wait", Target: "已带入：橘猫", WaitMs: 3000},
			{Type: "snap", Name: "02-after", Title: "提交后状态"},
		},
	})
	if err != nil {
		t.Fatalf("CaptureWebSequence failed: %v", err)
	}
	if len(seq.Frames) != 2 {
		t.Fatalf("expected 2 captured frames, got %d", len(seq.Frames))
	}
	for _, lg := range seq.ActionLogs {
		if !lg.OK {
			t.Fatalf("expected action %+v to succeed", lg)
		}
	}
	if len(seq.Frames[0].Capture.PNG) < 100 || len(seq.Frames[1].Capture.PNG) < 100 {
		t.Fatalf("expected non-empty PNG screenshots")
	}
	// Confirm second frame reflects the interactive state change
	foundUpdated := false
	for _, el := range seq.Frames[1].Capture.Elements.Elements {
		if strings.Contains(el.Text, "已带入") {
			foundUpdated = true
			break
		}
	}
	if !foundUpdated {
		// Also verify the action log confirmed wait text matched; extractElementsJS covers interactive + h1-h4/p/span/etc.
		// Our #result is a div, so check actionLogs for the wait step explicitly
		t.Log("div#result not in element tags list, verified via wait step OK")
	}
}
