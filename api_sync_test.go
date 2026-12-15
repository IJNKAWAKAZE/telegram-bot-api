package tgbotapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestGetMeReturnsBotFullInfo 验证 getMe 的结果解码为 BotFullInfo，并缓存到 BotAPI.Self。
func TestGetMeReturnsBotFullInfo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/getMe") {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"ok":true,"result":{"id":42,"is_bot":true,"first_name":"Test","username":"test_bot",
			"active_usernames":["test_bot","test_ai"],"can_join_groups":true,"can_read_all_group_messages":false,
			"supports_guest_queries":false,"supports_inline_queries":true,"inline_query_placeholder":"搜索…",
			"needs_inline_query_location":true,"can_connect_to_business":false,"has_main_web_app":false,
			"has_topics_enabled":true,"allows_users_to_create_topics":false,"has_topic_sidebar":true,
			"can_manage_bots":false,"supports_join_request_queries":false}}`)
	}))
	defer srv.Close()

	api, err := NewBotAPIWithAPIEndpoint("123:TOKEN", srv.URL+"/bot%s/%s")
	if err != nil {
		t.Fatal(err)
	}
	self := api.Self
	if self.ID != 42 || self.UserName != "test_bot" || self.FirstName != "Test" || !self.IsBot {
		t.Fatalf("unexpected Self: %+v", self)
	}
	if len(self.ActiveUsernames) != 2 || self.ActiveUsernames[1] != "test_ai" {
		t.Fatalf("ActiveUsernames = %v", self.ActiveUsernames)
	}
	if self.InlineQueryPlaceholder != "搜索…" || !self.NeedsInlineQueryLocation || !self.HasTopicSidebar || !self.SupportsInlineQueries {
		t.Fatalf("10.5 fields not decoded: %+v", self)
	}
	if !api.IsMessageToMe(Message{Text: "hi @test_bot"}) {
		t.Fatal("IsMessageToMe should match Self.UserName")
	}

	me, err := api.GetMe()
	if err != nil {
		t.Fatal(err)
	}
	if me.ID != self.ID || !me.HasTopicsEnabled {
		t.Fatalf("GetMe = %+v", me)
	}
}

func TestRichBlockNewVariants(t *testing.T) {
	raw := `[
		{"type":"expandable_blockquote","blocks":[{"type":"paragraph","text":"内部"}],"credit":"作者"},
		{"type":"buttons","buttons":[{"text":"打开","url":"https://example.com"},{"text":"禁用","disabled":{}}],"align":"center"},
		{"type":"document","document":{"file_id":"f","file_unique_id":"u"}},
		{"type":"table","cells":[],"is_compact":true}
	]`
	var blocks []RichBlock
	if err := json.Unmarshal([]byte(raw), &blocks); err != nil {
		t.Fatal(err)
	}
	quote, ok := blocks[0].Value.(*RichBlockExpandableBlockQuotation)
	if !ok || len(quote.Blocks) != 1 {
		t.Fatalf("blocks[0] = %#v", blocks[0].Value)
	}
	if _, ok := quote.Blocks[0].Value.(*RichBlockParagraph); !ok {
		t.Fatalf("nested block = %#v", quote.Blocks[0].Value)
	}
	buttons, ok := blocks[1].Value.(*RichBlockButtons)
	if !ok || len(buttons.Buttons) != 2 || buttons.Buttons[1].Disabled == nil || *buttons.Align != "center" {
		t.Fatalf("blocks[1] = %#v", blocks[1].Value)
	}
	if doc, ok := blocks[2].Value.(*RichBlockDocument); !ok || doc.Document.FileID != "f" {
		t.Fatalf("blocks[2] = %#v", blocks[2].Value)
	}
	if table, ok := blocks[3].Value.(*RichBlockTable); !ok || table.IsCompact == nil || !*table.IsCompact {
		t.Fatalf("blocks[3] = %#v", blocks[3].Value)
	}

	// 回写时应保留判别字段。
	encoded, err := json.Marshal(InputRichBlock{Value: InputRichBlockExpandableBlockQuotation{
		Type:   "expandable_blockquote",
		Blocks: []InputRichBlock{{Value: InputRichBlockDivider{Type: "divider"}}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"blocks":[{"type":"divider"}]`) {
		t.Fatalf("encoded = %s", encoded)
	}
}

func TestRichTextNewVariants(t *testing.T) {
	var texts []RichText
	raw := `[{"type":"ton_address","text":"EQ…","address":"EQabc"},{"type":"button","button":{"text":"按钮","callback_data":"x"}}]`
	if err := json.Unmarshal([]byte(raw), &texts); err != nil {
		t.Fatal(err)
	}
	if addr, ok := texts[0].Value.(*RichTextTonAddress); !ok || addr.Address != "EQabc" {
		t.Fatalf("texts[0] = %#v", texts[0].Value)
	}
	if btn, ok := texts[1].Value.(*RichTextButton); !ok || *btn.Button.CallbackData != "x" || btn.Button.Text.Value != "按钮" {
		t.Fatalf("texts[1] = %#v", texts[1].Value)
	}
}

func TestWidgetQueryAndStoppedGenerationUpdates(t *testing.T) {
	raw := `[
		{"update_id":1,"widget_query":{"id":"q","from":{"id":7,"first_name":"U"},"chat":{"id":7,"type":"private"},
			"chat_instance":"ci","type":{"type":"sign_data","wallet":{"address":"A","amount":"10"},"sign_data":"{}"},"data":"d"}},
		{"update_id":2,"shared_widget_query":{"id":"s","from":{"id":8,"first_name":"V"},"type":{"type":"data"},"data":"d","widget_id":"w"}},
		{"update_id":3,"stopped_message_generation":{"chat":{"id":9,"type":"private"},"draft_id":5}}
	]`
	var updates []Update
	if err := json.Unmarshal([]byte(raw), &updates); err != nil {
		t.Fatal(err)
	}
	sign, ok := updates[0].WidgetQuery.Type.Value.(*WidgetQueryTypeSignData)
	if !ok || sign.Wallet.Address != "A" {
		t.Fatalf("widget query type = %#v", updates[0].WidgetQuery.Type.Value)
	}
	if updates[0].ChatID() != 7 || updates[0].UserID() != 7 {
		t.Fatalf("widget query chat/user = %d/%d", updates[0].ChatID(), updates[0].UserID())
	}
	if _, ok := updates[1].SharedWidgetQuery.Type.Value.(*WidgetQueryTypeData); !ok || updates[1].UserID() != 8 {
		t.Fatalf("shared widget query = %#v", updates[1].SharedWidgetQuery)
	}
	if updates[2].StoppedMessageGeneration.DraftID != 5 || updates[2].ChatID() != 9 {
		t.Fatalf("stopped generation = %#v", updates[2].StoppedMessageGeneration)
	}
}

func TestChatShareThemeUnion(t *testing.T) {
	raw := `{"id":1,"type":"private","accent_color_id":0,"max_reaction_count":0,
		"share_theme":{"type":"emoji","emojis":[{"type":"emoji","emoji":"🔥"},{"type":"custom_emoji","custom_emoji_id":"123"}]},
		"ton_wallet_card":{"address":"A","amount":"1","stickers":[{"position":{"x_percentage":1,"y_percentage":2,"width_percentage":3,"height_percentage":4,"rotation_angle":0,"corner_radius_percentage":0},
			"nft":{"address":"N","index":"0","name":"n","description":"d"}}]}}`
	var info ChatFullInfo
	if err := json.Unmarshal([]byte(raw), &info); err != nil {
		t.Fatal(err)
	}
	theme, ok := info.ShareTheme.Value.(*ChatShareThemeEmoji)
	if !ok || len(theme.Emojis) != 2 {
		t.Fatalf("share theme = %#v", info.ShareTheme.Value)
	}
	if custom, ok := theme.Emojis[1].Value.(*EmojiTypeCustomEmoji); !ok || custom.CustomEmojiID != "123" {
		t.Fatalf("emoji[1] = %#v", theme.Emojis[1].Value)
	}
	var position StoryAreaPosition = info.TonWalletCard.Stickers[0].Position
	if position.HeightPercentage != 4 {
		t.Fatalf("position = %#v", position)
	}
}

func TestReplyMarkupForceReplyOnKeyboards(t *testing.T) {
	cases := map[string]any{
		`{"inline_keyboard":[[{"text":"a","callback_data":"b"}]],"force_reply":true}`: &InlineKeyboardMarkup{},
		`{"keyboard":[[{"text":"a"}]],"force_reply":true}`:                            &ReplyKeyboardMarkup{},
		`{"force_reply":true}`: &ForceReply{},
	}
	for raw, want := range cases {
		var markup ReplyMarkup
		if err := json.Unmarshal([]byte(raw), &markup); err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
		if fmt.Sprintf("%T", markup.Value) != fmt.Sprintf("%T", want) {
			t.Fatalf("%s decoded as %T, want %T", raw, markup.Value, want)
		}
	}
}

func TestInputMessageContentWidgets(t *testing.T) {
	var content InputMessageContent
	if err := json.Unmarshal([]byte(`{"html":"<b>x</b>","allow_queries":true}`), &content); err != nil {
		t.Fatal(err)
	}
	if _, ok := content.Value.(*InputWidgetMessageContent); !ok {
		t.Fatalf("content = %#v", content.Value)
	}
	if err := json.Unmarshal([]byte(`{"widget_id":"w"}`), &content); err != nil {
		t.Fatal(err)
	}
	if _, ok := content.Value.(*InputSharedWidgetMessageContent); !ok {
		t.Fatalf("content = %#v", content.Value)
	}
}

func TestEphemeralMessageParameters(t *testing.T) {
	callbackID := "cb"
	replace := true
	msg := NewMessage(0, "仅你可见")
	msg.EphemeralMessageParameters = &EphemeralMessageParameters{CallbackQueryID: &callbackID, ReplaceCallbackQueryMessage: &replace}
	params, err := msg.params()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := params["chat_id"]; ok {
		t.Fatalf("chat_id should be omitted for ephemeral callback replies: %v", params)
	}
	if params["ephemeral_message_parameters"] != `{"callback_query_id":"cb","replace_callback_query_message":true}` {
		t.Fatalf("ephemeral_message_parameters = %q", params["ephemeral_message_parameters"])
	}
	if _, ok := params["receiver_user_id"]; ok {
		t.Fatal("receiver_user_id must not be sent as a top-level parameter any more")
	}

	rich := SendRichMessageConfig{EphemeralMessageParameters: &EphemeralMessageParameters{CallbackQueryID: &callbackID}}
	params, err = rich.params()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := params["chat_id"]; ok {
		t.Fatalf("SendRichMessageConfig without ChatID should omit chat_id: %v", params)
	}
}

func TestSetMySettingsSendsExplicitFalse(t *testing.T) {
	disabled := false
	mode := "inline"
	config := NewSetMySettings()
	config.CanJoinGroups = &disabled
	config.CallbackQueryMode = &mode
	params, err := config.params()
	if err != nil {
		t.Fatal(err)
	}
	if params["can_join_groups"] != "false" || params["callback_query_mode"] != "inline" || len(params) != 2 {
		t.Fatalf("params = %v", params)
	}
	if config.method() != "setMySettings" {
		t.Fatal(config.method())
	}
}

func TestReplyParametersCompatibility(t *testing.T) {
	// 只设置旧字段时转换为 reply_parameters，不再发送文档中已移除的旧参数。
	msg := NewMessage(1, "hi")
	msg.ReplyToMessageID = 10
	msg.AllowSendingWithoutReply = true
	params, err := msg.params()
	if err != nil {
		t.Fatal(err)
	}
	if params["reply_parameters"] != `{"allow_sending_without_reply":true,"message_id":10}` {
		t.Fatalf("legacy reply params = %v", params)
	}
	if _, ok := params["reply_to_message_id"]; ok {
		t.Fatalf("reply_to_message_id should not be sent: %v", params)
	}
	if _, ok := params["allow_sending_without_reply"]; ok {
		t.Fatalf("allow_sending_without_reply should not be sent: %v", params)
	}

	// 设置 ReplyParameters 后只发送 reply_parameters。
	replyTo := int64(20)
	msg.ReplyParameters = &ReplyParameters{MessageID: &replyTo}
	params, err = msg.params()
	if err != nil {
		t.Fatal(err)
	}
	if params["reply_parameters"] != `{"message_id":20}` {
		t.Fatalf("reply_parameters = %q", params["reply_parameters"])
	}
	for _, key := range []string{"reply_to_message_id", "allow_sending_without_reply"} {
		if _, ok := params[key]; ok {
			t.Fatalf("%s should be dropped when reply_parameters is set: %v", key, params)
		}
	}

	// 外层配置自带 ReplyParameters 的情况（VideoConfig）同样生效。
	video := NewVideo(1, FileID("v"))
	video.BaseChat.ReplyToMessageID = 5
	video.ReplyParameters = &ReplyParameters{MessageID: &replyTo}
	params, err = video.params()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := params["reply_to_message_id"]; ok || params["reply_parameters"] == "" {
		t.Fatalf("video reply params = %v", params)
	}

	group := NewMediaGroup(1, []interface{}{NewInputMediaPhoto(FileID("p"))})
	group.ReplyToMessageID = 7
	params, err = group.params()
	if err != nil {
		t.Fatal(err)
	}
	if params["reply_parameters"] != `{"message_id":7}` || params["reply_to_message_id"] != "" {
		t.Fatalf("media group legacy reply = %v", params)
	}
	group.ReplyParameters = &ReplyParameters{MessageID: &replyTo}
	group.ProtectContent = true
	params, err = group.params()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := params["reply_to_message_id"]; ok || params["reply_parameters"] == "" || params["protect_content"] != "true" {
		t.Fatalf("media group params = %v", params)
	}
}

func TestLinkPreviewOptionsMapping(t *testing.T) {
	msg := NewMessage(1, "https://example.com")
	msg.DisableWebPagePreview = true
	params, err := msg.params()
	if err != nil {
		t.Fatal(err)
	}
	if params["link_preview_options"] != `{"is_disabled":true}` {
		t.Fatalf("link_preview_options = %q", params["link_preview_options"])
	}
	if _, ok := params["disable_web_page_preview"]; ok {
		t.Fatal("disable_web_page_preview must not be sent any more")
	}

	above := true
	msg.LinkPreviewOptions = &LinkPreviewOptions{ShowAboveText: &above}
	params, _ = msg.params()
	if params["link_preview_options"] != `{"show_above_text":true}` {
		t.Fatalf("explicit LinkPreviewOptions should win: %q", params["link_preview_options"])
	}

	plain := NewMessage(1, "x")
	params, _ = plain.params()
	if _, ok := params["link_preview_options"]; ok {
		t.Fatalf("link_preview_options should be omitted by default: %v", params)
	}

	edit := NewEditMessageText(1, 2, "")
	edit.DisableWebPagePreview = true
	edit.RichMessage = &InputRichMessage{}
	params, err = edit.params()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := params["text"]; ok {
		t.Fatalf("empty text should be omitted when rich_message is set: %v", params)
	}
	if params["link_preview_options"] != `{"is_disabled":true}` || params["rich_message"] == "" {
		t.Fatalf("edit params = %v", params)
	}
}

func TestCommonSendParamsPerMethod(t *testing.T) {
	photo := NewPhoto(1, FileID("p"))
	photo.MessageThreadID = 99
	photo.BusinessConnectionID = "bc"
	photo.HasSpoiler = true
	params, err := photo.params()
	if err != nil {
		t.Fatal(err)
	}
	if params["message_thread_id"] != "99" || params["business_connection_id"] != "bc" || params["has_spoiler"] != "true" {
		t.Fatalf("photo params = %v", params)
	}

	// sendChatAction 只支持 business_connection_id 和 message_thread_id。
	action := NewChatAction(1, ChatTyping)
	action.MessageThreadID = 3
	action.DirectMessagesTopicID = 4
	action.MessageEffectID = "e"
	params, _ = action.params()
	if params["message_thread_id"] != "3" {
		t.Fatalf("chat action params = %v", params)
	}
	for _, key := range []string{"direct_messages_topic_id", "message_effect_id"} {
		if _, ok := params[key]; ok {
			t.Fatalf("sendChatAction must not send %s: %v", key, params)
		}
	}

	// forwardMessage 不支持 business_connection_id。
	forward := NewForward(1, 2, 3)
	forward.BusinessConnectionID = "bc"
	params, _ = forward.params()
	if _, ok := params["business_connection_id"]; ok {
		t.Fatalf("forwardMessage must not send business_connection_id: %v", params)
	}

	inline := InlineConfig{InlineQueryID: "q", SwitchPMText: "登录", SwitchPMParameter: "start"}
	params, _ = inline.params()
	if params["button"] != `{"text":"登录","start_parameter":"start"}` {
		t.Fatalf("button = %q", params["button"])
	}
	if _, ok := params["switch_pm_text"]; ok {
		t.Fatal("switch_pm_text must not be sent any more")
	}

	if (ChatMemberCountConfig{}).method() != "getChatMemberCount" {
		t.Fatal("ChatMemberCountConfig should call getChatMemberCount")
	}
}
