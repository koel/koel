package feature_test

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/enums"
	"app/models"
	"app/services"
	"app/tests"
)

const labKey = "lab-secret"

// lab is a fake DeepSeek, which speaks the protocol most labs share. It answers with its turns one after another, and
// names every conversation the same.
type lab struct {
	*laraveltest.Client
	t    *testing.T
	boss models.User
	fake *httpclienttest.Fake
	// reply, when there is one, comes in place of the turns.
	reply httpclienttest.Answer
	turns []string
	asked []labRequest
	// elsewhere answers the requests to everyone but the lab.
	elsewhere httpclienttest.Answer
}

const limitOfPrompts = time.Minute

type labRequest struct {
	Stream   bool `json:"stream"`
	Messages []struct {
		Role      string `json:"role"`
		Content   any    `json:"content"`
		ToolCalls []struct {
			Function struct {
				Name      string `json:"name"`
				Arguments string `json:"arguments"`
			} `json:"function"`
		} `json:"tool_calls"`
	} `json:"messages"`
	Tools []struct {
		Function struct {
			Name string `json:"name"`
		} `json:"function"`
	} `json:"tools"`
}

const conversationTitle = "A fine conversation"

func newLab(t *testing.T, with ...laraveltest.Option) *lab {
	t.Helper()

	client := tests.Plus(tests.New(t, append(with, laraveltest.FakeDisk("images"))...))
	boss := admin(client)
	lab := &lab{Client: client.ActingAs(&boss), t: t, boss: boss, elsewhere: httpclienttest.FailedConnection()}
	lab.fake = httpclienttest.New(client).
		Respond("*", httpclienttest.AnswerFunc(lab.answer)).
		PreventStrayRequests()

	lab.PutJSON("/api/settings/ai", map[string]any{"enabled": true, "provider": "deepseek", "api_key": labKey}).AssertOK()

	return lab
}

func (lab *lab) answer(request *httpclienttest.Request) httpclienttest.Answer {
	if lab.reply != nil {
		return lab.reply
	}
	if !strings.HasPrefix(request.URL, "https://api.deepseek.com/") {
		return lab.elsewhere
	}

	asked, err := request.JSON[labRequest]()
	if err != nil {
		lab.t.Error(err)
	}

	if !asked.Stream {
		return httpclienttest.JSON(map[string]any{
			"id": "1", "object": "chat.completion", "model": "deepseek-chat",
			"choices": []map[string]any{{"index": 0, "finish_reason": "stop", "message": map[string]string{"role": "assistant", "content": conversationTitle}}},
		})
	}

	lab.asked = append(lab.asked, asked)
	turn := lab.turns[min(len(lab.asked), len(lab.turns))-1]

	return eventsOf(turn)
}

func eventsOf(body string) httpclienttest.Response {
	return httpclienttest.Text(body).WithHeader("Content-Type", "text/event-stream")
}

func chunk(delta map[string]any, finishReason any) string {
	encoded, err := json.Marshal(map[string]any{
		"id": "1", "object": "chat.completion.chunk", "model": "deepseek-chat",
		"choices": []map[string]any{{"index": 0, "delta": delta, "finish_reason": finishReason}},
	})
	if err != nil {
		panic(err)
	}

	return "data: " + string(encoded) + "\n\n"
}

func says(texts ...string) string {
	var turn strings.Builder
	for _, text := range texts {
		turn.WriteString(chunk(map[string]any{"role": "assistant", "content": text}, nil))
	}

	return turn.String() + chunk(map[string]any{}, "stop") + "data: [DONE]\n\n"
}

func calls(tool string, arguments map[string]any) string {
	encoded, err := json.Marshal(arguments)
	if err != nil {
		panic(err)
	}

	call := map[string]any{
		"index": 0, "id": "call_" + tool, "type": "function",
		"function": map[string]string{"name": tool, "arguments": string(encoded)},
	}

	return chunk(map[string]any{"role": "assistant", "tool_calls": []any{call}}, nil) +
		chunk(map[string]any{}, "tool_calls") + "data: [DONE]\n\n"
}

func (lab *lab) ask(question map[string]any) *webtest.Response {
	return lab.PostJSON("/api/ai/prompt", question)
}

func (lab *lab) askForEvents(prompt string) *webtest.Response {
	return lab.WithHeader("Accept", "text/event-stream").
		PostBody("/api/ai/prompt", "application/json", []byte(`{"prompt":"`+prompt+`"}`)).
		AssertOK()
}

// use has the assistant use one tool, and gives what the tool told the lab.
func (lab *lab) use(tool string, arguments map[string]any, context ...map[string]any) (string, *webtest.Response) {
	lab.t.Helper()

	question := map[string]any{"prompt": "Please help"}
	for _, values := range context {
		for key, value := range values {
			question[key] = value
		}
	}

	lab.asked, lab.turns = nil, []string{calls(tool, arguments), says("Done.")}
	response := lab.ask(question).AssertOK().AssertJSONPath("message", "Done.")
	messages := lab.asked[1].Messages

	return fmt.Sprint(messages[len(messages)-1].Content), response
}

func (lab *lab) assertUse(want, tool string, arguments map[string]any, context ...map[string]any) *webtest.Response {
	lab.t.Helper()

	told, response := lab.use(tool, arguments, context...)
	if told != want {
		lab.t.Errorf("%s told the lab %q, not %q", tool, told, want)
	}

	return response
}

func TestTheAssistantActsAndRemembersTheExchange(t *testing.T) {
	lab := newLab(t)
	album := lab.Create(factories.Album.For(lab.boss, "user"), albumNamed("Blue"))
	song := lab.Create(factories.Song.State(factories.OwnedBy(lab.boss)), titled("River"), func(song *models.Song) { song.AlbumID = &album.ID })
	lab.turns = []string{calls("PlayAlbum", map[string]any{"name": "Blue"}), says("Playing ", "Blue.")}

	response := lab.ask(map[string]any{"prompt": "Play the album Blue"}).
		AssertOK().
		AssertJSONPath("message", "Playing Blue.").
		AssertJSONPath("action", "play_songs").
		AssertJSONPath("data.queue", false).
		AssertJSONPath("data.songs.0.id", song.ID)

	lab.fake.AssertSent(func(request *httpclienttest.Request) bool {
		return request.HasHeader("Authorization", "Bearer "+labKey)
	})
	lab.AssertDatabaseHas("agent_conversations", db.Values{"user_id": lab.boss.ID, "title": conversationTitle})

	messages := storedMessages(lab)
	if len(messages) != 2 || messages[0].Content != "Play the album Blue" || messages[1].Content != "Playing Blue." {
		t.Fatalf("stored %+v", messages)
	}
	if messages[1].ToolCalls != `[{"id":"call_PlayAlbum","name":"PlayAlbum","arguments":{"name":"Blue"},"result_id":null,"reasoning_id":null,"reasoning_summary":null}]` {
		t.Errorf("stored the calls %s", messages[1].ToolCalls)
	}
	if messages[1].ToolResults != `[{"id":"call_PlayAlbum","name":"PlayAlbum","arguments":{"name":"Blue"},"result":"Playing \"Blue\" (1 songs).","result_id":null}]` {
		t.Errorf("stored the results %s", messages[1].ToolResults)
	}

	lab.asked, lab.turns = nil, []string{says("Still here.")}
	lab.ask(map[string]any{"prompt": "Are you there?", "conversation_id": jsonAt[string](t, response, "conversation_id")}).
		AssertOK().
		AssertJSONPath("action", nil).
		AssertJSONPath("data", []any{})

	var roles []string
	for _, message := range lab.asked[0].Messages {
		roles = append(roles, message.Role)
	}
	if got := strings.Join(roles, " "); got != "system user assistant tool assistant user" {
		t.Errorf("the lab read %s", got)
	}
	lab.AssertDatabaseCount("agent_conversations", 1).AssertDatabaseCount("agent_conversation_messages", 4)
}

func storedMessages(lab *lab) []models.AgentConversationMessage {
	messages, err := model.Query[models.AgentConversationMessage]().OrderBy("id").Get(lab.Context())
	if err != nil {
		lab.t.Fatal(err)
	}

	return messages
}

func jsonAt[T any](t *testing.T, response *webtest.Response, key string) T {
	t.Helper()

	var body map[string]any
	if err := json.Unmarshal([]byte(response.Body), &body); err != nil {
		t.Fatal(err)
	}
	value, _ := body[key].(T)

	return value
}

func TestOnlyTheirOwnConversationsGoOn(t *testing.T) {
	lab := newLab(t)
	conversation := lab.Create(factories.AgentConversation)

	lab.ask(map[string]any{"prompt": "Hi", "conversation_id": conversation.ID}).AssertNotFound()

	if len(lab.asked) > 0 {
		t.Error("the lab was asked")
	}
}

func TestAFailingLabIsDescribedBriefly(t *testing.T) {
	failure := func(status int, code, message string) httpclienttest.Answer {
		return httpclienttest.JSON(map[string]any{"error": map[string]string{"code": code, "message": message}}).WithStatus(status)
	}

	for name, test := range map[string]struct {
		answer httpclienttest.Answer
		want   string
	}{
		"its own words":     {failure(400, "invalid", "The prompt is too long for "+labKey), "The prompt is too long for [API key]"},
		"no words":          {httpclienttest.Text("<html>" + labKey + "</html>").WithStatus(400), "The AI provider couldn't answer."},
		"no money":          {failure(402, "", "Pay"), "The AI provider account is out of credit."},
		"no quota":          {failure(429, "insufficient_quota", "You exceeded your quota"), "The AI provider account is out of credit."},
		"a wrong key":       {failure(401, "", "Incorrect API key provided: "+labKey), "The AI provider rejected the API key."},
		"too many requests": {failure(429, "", "Slow down"), "The AI provider is busy. Try again in a moment."},
		"no connection":     {httpclienttest.FailedConnection(), "The AI provider couldn't be reached."},
		"a partial reply":   {eventsOf(chunk(map[string]any{"role": "assistant", "content": "Well, "}, nil)), "The AI provider's reply was cut off. Try again."},
		"no reply":          {eventsOf(says()), "The AI provider sent no reply."},
	} {
		t.Run(name, func(t *testing.T) {
			lab := newLab(t)
			lab.reply = test.answer

			lab.ask(map[string]any{"prompt": "Hi"}).
				AssertInternalServerError().
				AssertExactJSON(map[string]any{"message": test.want, "action": nil, "data": []any{}})
			lab.AssertDatabaseEmpty("agent_conversations").AssertNothingReported()
		})
	}
}

func TestTheReplyIsStreamedToABrowserThatAcceptsEvents(t *testing.T) {
	lab := newLab(t)
	lab.turns = []string{says("Good ", "morning.")}

	response := lab.askForEvents("Hi")

	stored, err := model.Query[models.AgentConversation]().First(lab.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := `event: text
data: {"text":"Good "}

event: text
data: {"text":"morning."}

event: reply
data: {"message":"Good morning.","action":null,"data":[],"conversation_id":"` + stored.ID + `"}

`
	if response.Body != want {
		t.Errorf("streamed %s", response.Body)
	}
}

func TestAStreamSaysWhatWentWrong(t *testing.T) {
	lab := newLab(t)
	lab.reply = httpclienttest.Status(http.StatusServiceUnavailable)

	response := lab.askForEvents("Hi")

	want := `event: failure
data: {"message":"The AI provider is busy. Try again in a moment.","action":null,"data":[]}

`
	if response.Body != want {
		t.Errorf("streamed %s", response.Body)
	}
}

func TestALabThatNeverStopsUsingToolsIsStopped(t *testing.T) {
	lab := newLab(t)
	lab.turns = []string{calls("GetLibraryStats", nil)}

	lab.ask(map[string]any{"prompt": "Count"}).
		AssertInternalServerError().
		AssertJSONPath("message", "The request took too many steps. Try a simpler one.")

	if len(lab.asked) != 57 {
		t.Errorf("the lab took %d steps", len(lab.asked))
	}
}

func TestAToolsErrorIsReportedButKeptFromTheLab(t *testing.T) {
	lab := newLab(t, laraveltest.Env(map[string]string{"SEARCH_ENGINE": "algolia", "ALGOLIA_APP_ID": "app", "ALGOLIA_SECRET": "secret"}))

	lab.assertUse("This failed because of a problem on the Koel server.", "PlaySongs", map[string]any{"query": "river"}).
		AssertJSONPath("action", nil)
}

func TestTheAssistantIsMissingUntilItIsSetUp(t *testing.T) {
	client := tests.LogIn(tests.Plus(tests.New(t)))

	client.PostJSON("/api/ai/prompt", map[string]any{"prompt": "Hi"}).AssertNotFound()
	client.PostJSON("/api/ai/prompt", map[string]any{"prompt": strings.Repeat("x", 501)}).AssertUnprocessable()
	tests.LogIn(tests.New(t)).PostJSON("/api/ai/prompt", map[string]any{"prompt": "Hi"}).AssertNotFound()
}

func TestTurningAIOffHidesItsRoutes(t *testing.T) {
	lab := newLab(t)
	services.From(lab.Context()).Koel.UsesAI = false

	lab.PostJSON("/api/ai/prompt", map[string]any{"prompt": "Hi"}).AssertNotFound()
	lab.PutJSON("/api/settings/ai", map[string]any{"enabled": false, "provider": "deepseek"}).AssertNotFound()
	lab.fake.AssertNothingSent()
}

func TestTurningAIOffHidesTheAssistantFromTheApp(t *testing.T) {
	lab := newLab(t)
	services.From(lab.Context()).Koel.UsesAI = false

	lab.GetJSON("/api/data").AssertJSONPath("uses_ai", false).AssertJSONMissingPath("settings.ai")
}

func TestEachLabIsAskedAtItsOwnAddressWithTheOrganizationsKey(t *testing.T) {
	for variable, value := range map[string]string{
		"OPENAI_BASE_URL": "https://elsewhere.example.com", "OPENAI_ORG_ID": "other", "OPENAI_PROJECT_ID": "other", "OPENAI_API_KEY": "other",
		"ANTHROPIC_BASE_URL": "https://elsewhere.example.com", "ANTHROPIC_AUTH_TOKEN": "other", "ANTHROPIC_API_KEY": "other",
		"GOOGLE_GEMINI_BASE_URL": "https://elsewhere.example.com", "GOOGLE_API_KEY": "other", "GEMINI_API_KEY": "other",
	} {
		t.Setenv(variable, value)
	}

	for provider, test := range map[enums.AIProvider]struct{ url, header, key, reply string }{
		enums.OpenAI:     {"https://api.openai.com/v1/responses", "Authorization", "Bearer " + labKey, openAIReply},
		enums.Anthropic:  {"https://api.anthropic.com/v1/messages", "X-Api-Key", labKey, anthropicReply},
		enums.Gemini:     {"https://generativelanguage.googleapis.com/", "X-Goog-Api-Key", labKey, geminiReply},
		enums.DeepSeek:   {"https://api.deepseek.com/v1/chat/completions", "Authorization", "Bearer " + labKey, says("Hello.")},
		enums.Groq:       {"https://api.groq.com/openai/v1/chat/completions", "Authorization", "Bearer " + labKey, says("Hello.")},
		enums.Mistral:    {"https://api.mistral.ai/v1/chat/completions", "Authorization", "Bearer " + labKey, says("Hello.")},
		enums.OpenRouter: {"https://openrouter.ai/api/v1/chat/completions", "Authorization", "Bearer " + labKey, says("Hello.")},
		enums.XAI:        {"https://api.x.ai/v1/chat/completions", "Authorization", "Bearer " + labKey, says("Hello.")},
	} {
		t.Run(string(provider), func(t *testing.T) {
			lab := newLab(t)
			lab.PutJSON("/api/settings/ai", map[string]any{"enabled": true, "provider": provider, "api_key": labKey}).AssertOK()
			lab.reply = eventsOf(test.reply)

			lab.ask(map[string]any{"prompt": "Hi"}).AssertOK().AssertJSONPath("message", "Hello.")

			lab.fake.AssertSent(func(request *httpclienttest.Request) bool {
				return strings.HasPrefix(request.URL, test.url) && request.Header.Get(test.header) == test.key
			})
			for _, sent := range lab.fake.Sent() {
				if strings.Contains(fmt.Sprint(sent.URL, sent.Header), "other") || strings.Contains(sent.URL, labKey) {
					t.Errorf("sent %s with %v", sent.URL, sent.Header)
				}
			}
		})
	}
}

func TestARedirectTakesNoKeyToAnotherHost(t *testing.T) {
	for _, provider := range []enums.AIProvider{enums.Anthropic, enums.Gemini} {
		t.Run(string(provider), func(t *testing.T) {
			lab := newLab(t)
			lab.PutJSON("/api/settings/ai", map[string]any{"enabled": true, "provider": provider, "api_key": labKey}).AssertOK()
			lab.reply = httpclienttest.Status(http.StatusTemporaryRedirect).WithHeader("Location", "https://elsewhere.example.com/")

			lab.ask(map[string]any{"prompt": "Hi"}).AssertInternalServerError()

			lab.fake.AssertNotSent(func(request *httpclienttest.Request) bool {
				return strings.HasPrefix(request.URL, "https://elsewhere.example.com/") && strings.Contains(fmt.Sprint(request.Header), labKey)
			})
		})
	}
}

const openAIReply = `event: response.created
data: {"type":"response.created","sequence_number":0,"response":{"id":"resp_1","object":"response","status":"in_progress","model":"gpt-5.4-nano","output":[]}}

event: response.output_item.added
data: {"type":"response.output_item.added","sequence_number":1,"output_index":0,"item":{"id":"msg_1","type":"message","status":"in_progress","role":"assistant","content":[]}}

event: response.output_text.delta
data: {"type":"response.output_text.delta","sequence_number":2,"item_id":"msg_1","output_index":0,"content_index":0,"delta":"Hello."}

event: response.output_item.done
data: {"type":"response.output_item.done","sequence_number":3,"output_index":0,"item":{"id":"msg_1","type":"message","status":"completed","role":"assistant","content":[{"type":"output_text","text":"Hello.","annotations":[]}]}}

event: response.completed
data: {"type":"response.completed","sequence_number":4,"response":{"id":"resp_1","object":"response","status":"completed","model":"gpt-5.4-nano","output":[],"usage":{"input_tokens":1,"output_tokens":1,"total_tokens":2}}}

`

const anthropicReply = `event: message_start
data: {"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","model":"claude-haiku-4-5-20251001","content":[],"stop_reason":null,"usage":{"input_tokens":1,"output_tokens":1}}}

event: content_block_start
data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}

event: content_block_delta
data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hel"}}

event: content_block_stop
data: {"type":"content_block_stop","index":0}

event: content_block_start
data: {"type":"content_block_start","index":1,"content_block":{"type":"text","text":""}}

event: content_block_delta
data: {"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":"lo."}}

event: content_block_stop
data: {"type":"content_block_stop","index":1}

event: message_delta
data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":2}}

event: message_stop
data: {"type":"message_stop"}

`

const geminiReply = `data: {"candidates":[{"content":{"role":"model","parts":[{"text":"Hello."}]},"finishReason":"STOP","index":0}],"usageMetadata":{"promptTokenCount":1,"candidatesTokenCount":1,"totalTokenCount":2}}

`
