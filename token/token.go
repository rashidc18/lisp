package token

import (
	"fmt"
	"lisp/position"
)

type TokenType string

const (
	LPAREN TokenType = "("
	RPAREN TokenType = ")"
	SYMBOL TokenType = "<symbol>"
	NUMBER TokenType = "<number>"
	STRING TokenType = "<string>"
	EOF    TokenType = "[EOF]"
)

type Token struct {
	position *position.Position
	Type TokenType
	Literal string
}

func TokenNew(position *position.Position, typ TokenType, literal string) *Token {
	return &Token{
		position: position,
		Type: typ,
		Literal: literal,
	}
}

func (t *Token) ToString() string {
	return fmt.Sprintf("%s %s '%s'", t.position.ToString(), t.Type, t.Literal)
}

