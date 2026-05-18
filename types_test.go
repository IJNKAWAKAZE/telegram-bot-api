package tgbotapi

import (
	"encoding/json"
	"testing"
)

func TestGuestMessageFields(t *testing.T) {
	data := []byte(`{
		"update_id": 1,
		"guest_message": {
			"message_id": 42,
			"date": 1710000000,
			"chat": {"id": -1001, "type": "supergroup", "title": "test"},
			"from": {"id": 2001, "is_bot": true, "first_name": "Ad Bot"},
			"guest_query_id": "guest-query",
			"guest_bot_caller_user": {"id": 1001, "is_bot": false, "first_name": "Caller"},
			"guest_bot_caller_chat": {"id": -1002, "type": "channel", "title": "Caller Channel"}
		}
	}`)

	var update Update
	if err := json.Unmarshal(data, &update); err != nil {
		t.Fatal(err)
	}

	if update.GuestMessage == nil {
		t.Fatal("expected guest message")
	}
	if got := update.SentFrom().ID; got != 2001 {
		t.Fatalf("SentFrom() = %d, want 2001", got)
	}
	if got := update.FromChat().ID; got != -1001 {
		t.Fatalf("FromChat() = %d, want -1001", got)
	}
	if got := update.GuestMessage.GuestQueryID; got != "guest-query" {
		t.Fatalf("GuestQueryID = %q, want guest-query", got)
	}
	if got := update.GuestMessage.GuestBotCallerUser.ID; got != 1001 {
		t.Fatalf("GuestBotCallerUser.ID = %d, want 1001", got)
	}
	if got := update.GuestMessage.GuestBotCallerChat.ID; got != -1002 {
		t.Fatalf("GuestBotCallerChat.ID = %d, want -1002", got)
	}
}

func TestUserSupportsGuestQueries(t *testing.T) {
	data := []byte(`{"id": 1, "is_bot": true, "first_name": "Bot", "supports_guest_queries": true}`)

	var user User
	if err := json.Unmarshal(data, &user); err != nil {
		t.Fatal(err)
	}

	if !user.SupportsGuestQueries {
		t.Fatal("expected SupportsGuestQueries")
	}
}

func TestSentGuestMessage(t *testing.T) {
	data := []byte(`{"inline_message_id":"inline-id"}`)

	var message SentGuestMessage
	if err := json.Unmarshal(data, &message); err != nil {
		t.Fatal(err)
	}

	if got := message.InlineMessageID; got != "inline-id" {
		t.Fatalf("InlineMessageID = %q, want inline-id", got)
	}
}

func TestNewAnswerGuestQuery(t *testing.T) {
	result := NewInlineQueryResultArticle("article-id", "Title", "Body")
	config := NewAnswerGuestQuery("guest-query", result)

	if config.method() != "answerGuestQuery" {
		t.Fatalf("method() = %q, want answerGuestQuery", config.method())
	}

	params, err := config.params()
	if err != nil {
		t.Fatal(err)
	}

	if got := params["guest_query_id"]; got != "guest-query" {
		t.Fatalf("guest_query_id = %q, want guest-query", got)
	}

	var decoded InlineQueryResultArticle
	if err := json.Unmarshal([]byte(params["result"]), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.ID != "article-id" {
		t.Fatalf("result.ID = %q, want article-id", decoded.ID)
	}
}
