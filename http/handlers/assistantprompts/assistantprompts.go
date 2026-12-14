// Package assistantprompts passes what users ask to the AI assistant.
package assistantprompts

import (
	"errors"
	"net/http"

	"go.laravel.com"
	"go.laravel.com/web"

	"app/http/requests"
	"app/models"
	"app/repositories"
	"app/resources"
	"app/services/assistant"
	"app/services/settings"
)

const eventStream = "text/event-stream"

// Store streams the reply's text while the assistant writes it, to a browser that accepts events.
func Store(r *web.Request) *web.Response {
	input, err := r.Validate[requests.AskAssistant]()
	if err != nil {
		return web.Fail(err)
	}

	view, err := resources.ViewOf(r)
	if err != nil {
		return web.Fail(err)
	}

	ai, err := settings.AIOf(r, view.Viewer.OrganizationID)
	if err != nil {
		return web.Fail(err)
	}

	if !ai.IsUsable() {
		return web.Abort(http.StatusNotFound)
	}

	conversation, err := conversationOf(r, view.Viewer.User, input.ConversationID)
	if err != nil {
		return web.Fail(err)
	}

	question := assistant.Question{
		Text:                  input.Prompt,
		Viewer:                view.Viewer,
		AI:                    ai,
		Conversation:          conversation,
		CurrentSongID:         textOf(input.CurrentSongID),
		CurrentRadioStationID: textOf(input.CurrentRadioStationID),
	}

	if r.Prefers("application/json", eventStream) == eventStream {
		return streamReply(r, question, view)
	}

	reply, err := answer(r, question, view, func(string) error { return nil })
	if failure, ok := errors.AsType[*assistant.Failure](err); ok {
		return web.JSON(resources.AssistantFailure(failure.Message)).WithStatus(http.StatusInternalServerError)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(reply)
}

func conversationOf(r *web.Request, user models.User, id *string) (*models.AgentConversation, error) {
	if id == nil {
		return nil, nil
	}

	conversation, err := repositories.GetAgentConversationOfUser(r, user, *id)

	return &conversation, err
}

func answer(r *web.Request, question assistant.Question, view resources.View, write func(text string) error) (resources.AssistantReplyResource, error) {
	reply, err := assistant.Answer(r, question, write)
	if err != nil {
		return resources.AssistantReplyResource{}, err
	}

	return resources.AssistantReply(reply, view)
}

// streamReply ends with the whole reply, or with what went wrong.
func streamReply(r *web.Request, question assistant.Question, view resources.View) *web.Response {
	return web.EventStream{WithoutEndEvent: true, Stream: func(send func(web.Event) error) error {
		reply, err := answer(r, question, view, func(text string) error {
			return send(web.Event{Name: "text", Data: map[string]string{"text": text}})
		})
		if err == nil {
			return send(web.Event{Name: "reply", Data: reply})
		}

		if r.Err() != nil {
			return r.Err()
		}

		message := "Something went wrong. Please try again."
		if failure, ok := errors.AsType[*assistant.Failure](err); ok {
			message = failure.Message
		} else {
			laravel.Report(r, err)
		}

		return send(web.Event{Name: "failure", Data: resources.AssistantFailure(message)})
	}}.Response()
}

func textOf(text *string) string {
	if text == nil {
		return ""
	}

	return *text
}
