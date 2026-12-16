package tgbotapi

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// 上传文件失败时也要带上错误码，调用方据此判断是否值得重试
func TestUploadErrorHasCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		_, _ = io.WriteString(w, `{"ok":false,"error_code":400,"description":"Bad Request: PHOTO_INVALID_DIMENSIONS"}`)
	}))
	defer srv.Close()
	bot := &BotAPI{Token: "t", Client: srv.Client()}
	bot.SetAPIEndpoint(srv.URL + "/bot%s/%s")
	_, err := bot.Send(NewPhoto(1, FileBytes{Name: "a.png", Bytes: []byte("x")}))
	var apiErr *Error
	if !errors.As(err, &apiErr) || apiErr.Code != 400 {
		t.Fatalf("错误码丢失: %#v", err)
	}
}
