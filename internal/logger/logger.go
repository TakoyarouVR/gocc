package logger

import (
	"fmt"
	"log"
	"github.com/TakoyarouVR/gocc/internal/parser"

)

func LogError(c string, p *Parser) {
	if p != nil {
		fmt.Printf("Parse error: %v on token %v, file %v\n", c, p.token, p.FileName)
	} else {
		fmt.Printf(c)
	}
	log.Fatal()
}