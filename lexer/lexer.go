package lexer

import (
	"unicode"
	"lisp/token"
	"lisp/position"
)

type Lexer struct {
	file string
	src string
	char byte
	position int
	line int
	column int
}

func isSymbol(char byte) bool {
	return char != '(' 	&& char != ')' && char != '\n' && !unicode.IsSpace(rune(char)) && char != 0
}

func LexerNew(file string, src string) *Lexer {
	l := &Lexer{
		file: file,
		src: src,
		char: 0,
		position: -1,
		line: 1,
		column: 0,
	}
	l.advance()
	return l
}

func (l *Lexer) advance() {
	if l.position+1 < len(l.src) {
		l.position++
		l.column++
		l.char = l.src[l.position]
	} else {
		l.char = 0
	}
}

func (l *Lexer) Lex() ([]*token.Token, error) {
	var tokens []*token.Token
	
	for l.char != 0 {
		if l.char == '\n' {
			l.line++
			l.column = 0
			l.advance()
		
		} else if unicode.IsSpace(rune(l.char)) {
			l.advance()
		
		} else if unicode.IsDigit(rune(l.char)) {
			tokens = append(tokens, l.getNumber())
		
		} else if l.char == '(' || l.char == ')' {
			var typ token.TokenType

			if l.char == '(' {
				typ = token.LPAREN
			} else {
				typ = token.RPAREN
			}

			tokens = append(tokens, token.TokenNew(
				position.PositionNew(l.file, l.line, l.column),
				typ,
				string(l.char),
			))

			l.advance()
		
		} else {
			tokens = append(tokens, l.getSymbol())
		}		
	}

	return tokens, nil
}

func (l* Lexer) getNumber() *token.Token {
	number := ""
	line := l.line
	column := l.column

	for unicode.IsDigit(rune(l.char)) {
		number += string(l.char)
		l.advance()
	}

	return token.TokenNew(position.PositionNew(l.file, line, column), token.NUMBER, number)
}

func (l* Lexer) getSymbol() *token.Token {
	symbol := ""
	line := l.line
	column := l.column

	for isSymbol(l.char) {
		symbol += string(l.char)
		l.advance()
	}

	return token.TokenNew(position.PositionNew(l.file, line, column), token.SYMBOL, symbol)
}

