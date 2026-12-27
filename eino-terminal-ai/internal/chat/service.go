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
			schema.SystemMessage("You are help full assistant. answer always in persian"),
		},
	}
}

func (s *Service) Chat(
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
