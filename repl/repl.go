package repl

import (
	"fmt"
	"bufio"
	"os"
	"lisp/lexer"
)

type Repl struct {
	file string
}

func NewRepl() *Repl {
	r := &Repl{file: "<stdin>"}
	return r
}

func (r *Repl) GetLine() {
	scanner := bufio.NewScanner(os.Stdin)	
	start := true
	input := ""

	for {
		if start {
			fmt.Print("lisp> ")
		} else {
			fmt.Print("lisp# ")
		}

		parentheses := 0
		if scanner.Scan() {
			input += scanner.Text()
			
			for _, char := range input {
				if string(char) == "(" {
					parentheses++
				} else if string(char) == ")" {
					parentheses--
				}
			}
		}

		if parentheses > 0 {
			input += "\n"
			start = false
			continue
		}
		break
	}

	r.Run(input)
}

func (r *Repl) Run(input string) {
	l := lexer.LexerNew(r.file, input)
	tokens, err := l.Lex()

	if err != nil {
		fmt.Println(err)
		return
	}
	for _, token := range tokens {
		fmt.Println(token.ToString())
	}
}

func (r *Repl) Start() {
	fmt.Println("Lisp Interpreter (Press Ctrl+C to Exit).")
	for {
		r.GetLine()
	}
}

