package position

import "fmt"

type Position struct {
	file string
	line int
	column int
}

func PositionNew(file string, line int, column int) *Position {
	return &Position{
		file: file,
		line: line,
		column: column,
	}
}

func (p *Position) ToString() string {
	return fmt.Sprintf("%s:%d:%d:", p.file, p.line, p.column)
}

