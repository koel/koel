package assistant

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"strings"
	"time"
	"uuid"

	"charm.land/fantasy"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
	"app/repositories"
	"app/services/assistant/labs"
)

const (
	// agentName is the class that PHP Koel names on the messages it stores.
	agentName         = `App\Ai\Agents\KoelAssistant`
	userRole          = "user"
	assistantRole     = "assistant"
	noEntries         = "[]"
	titleInstructions = "Generate a concise 3-5 word title for a conversation that starts with the following message. Respond with only the title, no quotes or punctuation."
	titleTimeout      = 20 * time.Second
	longestTitle      = 100
	// mostStoredBytes is what MySQL's text columns hold.
	mostStoredBytes = 65_535
)

// toolCall and toolResult have the fields that PHP Koel stores.
type toolCall struct {
	ID               string         `json:"id"`
	Name             string         `json:"name"`
	Arguments        jsontext.Value `json:"arguments"`
	ResultID         *string        `json:"result_id"`
	ReasoningID      *string        `json:"reasoning_id"`
	ReasoningSummary *string        `json:"reasoning_summary"`
}

type toolResult struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Arguments jsontext.Value `json:"arguments"`
	Result    any            `json:"result"`
	ResultID  *string        `json:"result_id"`
}

func historyOf(ctx context.Context, conversation *models.AgentConversation) ([]fantasy.Message, error) {
	if conversation == nil {
		return nil, nil
	}

	stored, err := repositories.GetLatestMessagesInAgentConversation(ctx, *conversation, rememberedMessages)
	if err != nil {
		return nil, err
	}

	var history []fantasy.Message
	for _, message := range stored {
		if message.Role == userRole {
			history = append(history, fantasy.NewUserMessage(message.Content))
			continue
		}

		history = append(history, replayTools(message)...)
		if message.Content != "" {
			history = append(history, messageFrom(fantasy.MessageRoleAssistant, fantasy.TextPart{Text: message.Content}))
		}
	}

	return history, nil
}

// replayTools leaves out a call without a result, which labs refuse.
func replayTools(message models.AgentConversationMessage) []fantasy.Message {
	var calls []toolCall
	var results []toolResult
	if json.Unmarshal([]byte(message.ToolCalls), &calls) != nil || json.Unmarshal([]byte(message.ToolResults), &results) != nil {
		return nil
	}

	resultsByID := make(map[string]toolResult, len(results))
	for _, result := range results {
		resultsByID[result.ID] = result
	}

	var callParts, resultParts []fantasy.MessagePart
	for _, call := range calls {
		result, ok := resultsByID[call.ID]
		if !ok {
			continue
		}

		callParts = append(callParts, fantasy.ToolCallPart{ToolCallID: call.ID, ToolName: call.Name, Input: objectText(call.Arguments)})
		resultParts = append(resultParts, fantasy.ToolResultPart{
			ToolCallID: call.ID,
			Output:     fantasy.ToolResultOutputContentText{Text: textOfResult(result.Result)},
		})
	}

	if len(callParts) == 0 {
		return nil
	}

	return []fantasy.Message{
		messageFrom(fantasy.MessageRoleAssistant, callParts...),
		messageFrom(fantasy.MessageRoleTool, resultParts...),
	}
}

func messageFrom(role fantasy.MessageRole, parts ...fantasy.MessagePart) fantasy.Message {
	return fantasy.Message{Role: role, Content: parts}
}

// objectText is an empty object for PHP's empty array.
func objectText(arguments jsontext.Value) string {
	if arguments.Kind() != jsontext.KindBeginObject {
		return "{}"
	}

	return string(arguments)
}

func textOfResult(result any) string {
	if text, ok := result.(string); ok {
		return text
	}

	encoded, err := json.Marshal(result)
	if err != nil {
		return ""
	}

	return string(encoded)
}

func textsOfUser(history []fantasy.Message) []string {
	var texts []string
	for _, message := range history {
		if message.Role != fantasy.MessageRoleUser {
			continue
		}

		for _, part := range message.Content {
			if text, ok := fantasy.AsMessagePart[fantasy.TextPart](part); ok {
				texts = append(texts, text.Text)
			}
		}
	}

	return texts
}

// remember stores the exchange, in a new conversation for the first one, and gives the conversation's ID. The messages'
// IDs keep their order, which str.UUID7 doesn't within a millisecond.
func remember(ctx context.Context, lab labs.Lab, question Question, reply string, steps []fantasy.StepResult) (string, error) {
	calls, results, err := encodeToolUse(steps)
	if err != nil {
		return "", err
	}

	userID := &question.Viewer.ID
	conversation := question.Conversation
	if conversation == nil {
		conversation = &models.AgentConversation{UserID: userID, Title: titleFor(ctx, lab, question.Text)}
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		if question.Conversation == nil {
			if err := model.Create(ctx, conversation); err != nil {
				return err
			}
		}

		for _, message := range []models.AgentConversationMessage{
			{Role: userRole, Content: question.Text, ToolCalls: noEntries, ToolResults: noEntries},
			{Role: assistantRole, Content: reply, ToolCalls: calls, ToolResults: results},
		} {
			message.ID = uuid.NewV7().String()
			message.ConversationID = conversation.ID
			message.UserID = userID
			message.Agent = agentName
			message.Attachments, message.Usage, message.Meta = noEntries, noEntries, noEntries
			if err := model.Create(ctx, &message); err != nil {
				return err
			}
		}

		return model.Update(ctx, conversation, db.Values{"updated_at": date.Now(ctx)})
	})

	return conversation.ID, err
}

// encodeToolUse leaves out the searches that the lab ran itself.
func encodeToolUse(steps []fantasy.StepResult) (encodedCalls, encodedResults string, err error) {
	calls := []toolCall{}
	results := []toolResult{}
	arguments := make(map[string]jsontext.Value)

	for _, step := range steps {
		for _, call := range step.Content.ToolCalls() {
			if call.ProviderExecuted {
				continue
			}

			arguments[call.ToolCallID] = argumentsOf(call)
			calls = append(calls, toolCall{ID: call.ToolCallID, Name: call.ToolName, Arguments: arguments[call.ToolCallID]})
		}

		for _, result := range step.Content.ToolResults() {
			if result.ProviderExecuted {
				continue
			}

			results = append(results, toolResult{
				ID:        result.ToolCallID,
				Name:      result.ToolName,
				Arguments: arguments[result.ToolCallID],
				Result:    textOfOutput(result.Result),
			})
		}
	}

	if encodedCalls, err = encode(calls); err != nil {
		return "", "", err
	}
	if encodedResults, err = encode(results); err != nil {
		return "", "", err
	}

	if max(len(encodedCalls), len(encodedResults)) > mostStoredBytes {
		return noEntries, noEntries, nil
	}

	return encodedCalls, encodedResults, nil
}

func argumentsOf(call fantasy.ToolCallContent) jsontext.Value {
	if arguments := jsontext.Value(call.Input); arguments.IsValid() && arguments.Kind() == jsontext.KindBeginObject {
		return arguments
	}

	return jsontext.Value("{}")
}

func textOfOutput(output fantasy.ToolResultOutputContent) string {
	if text, ok := fantasy.AsToolResultOutputType[fantasy.ToolResultOutputContentText](output); ok {
		return text.Text
	}

	if failure, ok := fantasy.AsToolResultOutputType[fantasy.ToolResultOutputContentError](output); ok && failure.Error != nil {
		return failure.Error.Error()
	}

	return ""
}

func encode(value any) (string, error) {
	encoded, err := json.Marshal(value)

	return string(encoded), err
}

// titleFor is the start of the question when the lab finds no title.
func titleFor(ctx context.Context, lab labs.Lab, question string) string {
	ctx, cancel := context.WithTimeout(ctx, titleTimeout)
	defer cancel()

	agent := fantasy.NewAgent(lab.Model,
		fantasy.WithSystemPrompt(titleInstructions),
		fantasy.WithMaxOutputTokens(mostTokensInReply),
		fantasy.WithMaxRetries(0),
	)

	result, err := agent.Generate(ctx, fantasy.AgentCall{Prompt: question})
	if err == nil {
		if title := strings.TrimSpace(lastTextIn(result.Steps)); title != "" {
			return str.LimitWith(title, longestTitle, "")
		}
	}

	return str.LimitWith(question, longestTitle, "")
}
