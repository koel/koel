// Package assistant answers what users ask in plain language, with an AI lab and tools that act for them.
package assistant

import (
	"context"
	"strings"
	"time"

	"charm.land/fantasy"

	"app/models"
	"app/repositories"
	"app/services"
	"app/services/assistant/actions"
	"app/services/assistant/labs"
	"app/services/assistant/tools"
	"app/services/settings"
)

const (
	// Timeout leaves time to name a conversation and to store it after the longest reply.
	Timeout = replyTimeout + time.Minute

	replyTimeout       = 3 * time.Minute
	mostTokensInRun    = 300_000
	mostTokensInReply  = 8_192
	rememberedMessages = 100
	tooManySteps       = "The request took too many steps. Try a simpler one."
	emptyReply         = "The AI provider sent no reply."
)

// Failure is a lab that couldn't answer, in words for the user.
type Failure struct{ Message string }

func (failure *Failure) Error() string { return failure.Message }

// Question is what a viewer asks, in a new conversation when it names none.
type Question struct {
	Text                  string
	Viewer                repositories.Viewer
	AI                    settings.AI
	Conversation          *models.AgentConversation
	CurrentSongID         string
	CurrentRadioStationID string
}

// Reply comes without an action when the browser has nothing to do.
type Reply struct {
	Message        string
	Action         actions.Action
	ConversationID string
}

// Answer gives the reply's text to write piece by piece, as the lab sends it. An error from write stops the lab.
func Answer(ctx context.Context, question Question, write func(text string) error) (Reply, error) {
	lab, err := labs.Connect(ctx, question.AI.Provider, question.AI.APIKey)
	if err != nil {
		return Reply{}, err
	}

	history, err := historyOf(ctx, question.Conversation)
	if err != nil {
		return Reply{}, err
	}

	prompt := &tools.Prompt{
		Viewer:                question.Viewer,
		Koel:                  services.From(ctx).Koel,
		SearchesWeb:           len(lab.WebSearch) > 0,
		CurrentSongID:         question.CurrentSongID,
		CurrentRadioStationID: question.CurrentRadioStationID,
		UserMessages:          append(textsOfUser(history), question.Text),
	}

	result, err := run(ctx, lab, prompt, question.Text, history, write)
	if err != nil {
		return Reply{}, err
	}

	message := lastTextIn(result.Steps)
	if prompt.Action == nil {
		switch {
		case stoppedEarly(result.Steps):
			return Reply{}, &Failure{tooManySteps}
		case message == "":
			return Reply{}, &Failure{emptyReply}
		}
	}

	conversationID, err := remember(ctx, lab, question, message, result.Steps)

	return Reply{Message: message, Action: prompt.Action, ConversationID: conversationID}, err
}

func run(ctx context.Context, lab labs.Lab, prompt *tools.Prompt, text string, history []fantasy.Message, write func(text string) error) (*fantasy.AgentResult, error) {
	instructions, err := instructionsFor(prompt.Koel, prompt.SearchesWeb)
	if err != nil {
		return nil, err
	}

	available := prompt.Tools()
	agent := fantasy.NewAgent(lab.Model,
		fantasy.WithSystemPrompt(instructions),
		fantasy.WithTools(available...),
		fantasy.WithProviderDefinedTools(lab.WebSearch...),
		fantasy.WithTemperature(0),
		fantasy.WithMaxOutputTokens(mostTokensInReply),
		fantasy.WithMaxRetries(0),
		fantasy.WithStopConditions(
			fantasy.StepCountIs(mostStepsWith(len(available)+len(lab.WebSearch))),
			fantasy.MaxTokensUsed(mostTokensInRun),
		),
	)

	running, cancel := context.WithTimeout(ctx, replyTimeout)
	defer cancel()

	var writeErr error
	result, err := agent.Stream(running, fantasy.AgentStreamCall{
		Prompt:   text,
		Messages: history,
		OnTextDelta: func(_, text string) error {
			writeErr = write(text)

			return writeErr
		},
	})

	switch {
	case err == nil:
		return result, nil
	case writeErr != nil:
		return nil, writeErr
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case running.Err() != nil:
		err = running.Err()
	}

	return nil, &Failure{lab.DescribeFailure(err)}
}

// mostStepsWith allows three steps for every two tools, as Laravel's AI package does.
func mostStepsWith(toolCount int) int { return (toolCount*3 + 1) / 2 }

// stoppedEarly reports whether the lab still wanted to use a tool when a limit was reached.
func stoppedEarly(steps []fantasy.StepResult) bool {
	return len(steps) > 0 && steps[len(steps)-1].FinishReason == fantasy.FinishReasonToolCalls
}

func lastTextIn(steps []fantasy.StepResult) string {
	for i := len(steps) - 1; i >= 0; i-- {
		var text strings.Builder
		for _, content := range steps[i].Content {
			if part, ok := fantasy.AsContentType[fantasy.TextContent](content); ok {
				text.WriteString(part.Text)
			}
		}

		if text.Len() > 0 {
			return text.String()
		}
	}

	return ""
}
