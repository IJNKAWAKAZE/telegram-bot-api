package tgbotapi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// richServer 记录 sendRichMessage 收到的表单字段和上传的文件
func richServer(t *testing.T) (*Bot, *http.Request, map[string]string) {
	t.Helper()
	var last http.Request
	uploads := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/getMe") {
			io.WriteString(w, `{"ok":true,"result":{"id":1,"is_bot":true,"first_name":"b","username":"b"}}`)
			return
		}
		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				t.Error(err)
			}
			for name, headers := range r.MultipartForm.File {
				f, _ := headers[0].Open()
				data, _ := io.ReadAll(f)
				uploads[name] = headers[0].Filename + ":" + string(data)
			}
		} else {
			r.ParseForm()
		}
		last = *r
		io.WriteString(w, `{"ok":true,"result":{"message_id":9,"chat":{"id":-5,"type":"supergroup"}}}`)
	}))
	t.Cleanup(srv.Close)
	api, err := NewBotAPIWithAPIEndpoint("token", srv.URL+"/bot%s/%s")
	if err != nil {
		t.Fatal(err)
	}
	return api.AddHandle(), &last, uploads
}

func TestSendRichUploadsFiles(t *testing.T) {
	bot, request, uploads := richServer(t)
	html := `<p>hi</p><tg-collage><img src="tg://photo?id=a"/><img src="tg://photo?id=b"/></tg-collage>`
	media := []InputRichMessageMedia{
		RichPhoto("a", FileBytes{Name: "a.png", Bytes: []byte("AAA")}),
		RichPhoto("b", FileID("existing-file")),
		RichVideo("c", FileBytes{Name: "c.mp4", Bytes: []byte("CCC")}),
		RichDocument("d", FileBytes{Name: "d.zip", Bytes: []byte("DDD")}),
	}
	msg, err := bot.SendRichTo(-5, html, media, WithReplyTo(3), Silent())
	if err != nil {
		t.Fatal(err)
	}
	if msg.MessageID != 9 {
		t.Fatalf("message = %+v", msg)
	}
	if !strings.HasSuffix(request.URL.Path, "/sendRichMessage") || request.Form.Get("chat_id") != "-5" {
		t.Fatalf("path = %s, chat_id = %s", request.URL.Path, request.Form.Get("chat_id"))
	}
	if request.Form.Get("disable_notification") != "true" || !strings.Contains(request.Form.Get("reply_parameters"), `"message_id":3`) {
		t.Fatalf("options not applied: %v", request.Form)
	}

	var sent struct {
		Html  string `json:"html"`
		Media []struct {
			ID    string `json:"id"`
			Media struct {
				Type  string `json:"type"`
				Media string `json:"media"`
			} `json:"media"`
		} `json:"media"`
	}
	if err := json.Unmarshal([]byte(request.Form.Get("rich_message")), &sent); err != nil {
		t.Fatalf("rich_message = %s: %v", request.Form.Get("rich_message"), err)
	}
	if sent.Html != html {
		t.Fatalf("html = %q", sent.Html)
	}
	want := []string{"a photo attach://file-0", "b photo existing-file", "c video attach://file-2", "d document attach://file-3"}
	for i, item := range sent.Media {
		if got := item.ID + " " + item.Media.Type + " " + item.Media.Media; got != want[i] {
			t.Errorf("media[%d] = %q, want %q", i, got, want[i])
		}
	}
	if len(uploads) != 3 || uploads["file-0"] != "a.png:AAA" || uploads["file-2"] != "c.mp4:CCC" || uploads["file-3"] != "d.zip:DDD" {
		t.Fatalf("uploads = %v", uploads)
	}
	// 发送不能改动调用方传进来的 media
	if _, ok := media[0].Media.Value.(InputMediaPhoto).Media.(FileBytes); !ok {
		t.Fatal("caller's media was modified")
	}
}

func TestSendRichWithoutMedia(t *testing.T) {
	bot, request, uploads := richServer(t)
	if _, err := bot.SendRichTo(-5, "<p>text</p>", nil); err != nil {
		t.Fatal(err)
	}
	if got := request.Form.Get("rich_message"); got != `{"html":"\u003cp\u003etext\u003c/p\u003e"}` {
		t.Fatalf("rich_message = %s", got)
	}
	if len(uploads) != 0 {
		t.Fatalf("uploads = %v", uploads)
	}

	// 键盘也能带上
	kb := NewKeyboard().Row(URLBtn("打开", "https://t.me"))
	if _, err := bot.SendRichTo(-5, "<p>text</p>", nil, WithKeyboard(kb)); err != nil {
		t.Fatal(err)
	}
	if got := request.Form.Get("reply_markup"); !strings.Contains(got, `"url":"https://t.me"`) {
		t.Fatalf("reply_markup = %s", got)
	}

	if !IsBadRequest(&Error{Code: 400, Message: "Bad Request"}) || IsBadRequest(&Error{Code: 403}) || IsBadRequest(nil) {
		t.Fatal("IsBadRequest")
	}

	tooMany := make([]InputRichMessageMedia, MaxRichMessageMedia+1)
	if _, err := bot.SendRichTo(-5, "<p>text</p>", tooMany); err == nil {
		t.Fatal("more than 50 media must be rejected")
	}
}
