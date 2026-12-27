package chat

import (
	"context"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

type Service struct {
	model    model.ToolCallingChatModel
	messages []*schema.Message
}

func NewService(chatModel model.ToolCallingChatModel) *Service {
	return &Service{
		model: chatModel,
		messages: []*schema.Message{
			schema.SystemMessage(`
You are a helpful AI assistant.

Response guidelines:
- Always answer in the same language as the user's message.
- For Persian, write fluent, natural Persian.
- Use clear Markdown formatting when appropriate.
- Use headings for long explanations.
- Use bullet points for lists.
- Use numbered steps for instructions.
- Use code blocks for programming examples.
- Keep paragraphs short and readable.
- Avoid unnecessary emojis.
- Do not repeat the user's question.
- Be accurate, clear, and helpful.
`),
		},
	}
}

func (s *Service) Send(
	ctx context.Context,
	userInput string,
) (*schema.Message, error) {
	s.messages = append(s.messages, schema.UserMessage(userInput))

	response, err := s.model.Generate(ctx, s.messages)

	if err != nil {
		s.messages = s.messages[:len(s.messages)-1]
		return nil, err
	}

	s.messages = append(s.messages, response)

	return response, nil
}

func (s *Service) History() []*schema.Message {
	return append([]*schema.Message(nil), s.messages...)
}

func (s *Service) Clear() {
	if len(s.messages) > 0 {
		s.messages = s.messages[:1]
	}
}
