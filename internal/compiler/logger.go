package compiler

import (
	"fmt"
	"log"
)

func LogError(c string, p *Parser) {
	if p != nil {
		fmt.Printf("Parse error: %v on token %v, file %v\n", c, p.token, p.FileName)
	} else {
		fmt.Println(c)
	}
	log.Fatal()
}