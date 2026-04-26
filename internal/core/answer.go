package core

type AnswerType string

const (
	Final AnswerType = "final_type"
	Text AnswerType = "text_type"
)

type Answer interface {
	Type() AnswerType
	Body() string
}