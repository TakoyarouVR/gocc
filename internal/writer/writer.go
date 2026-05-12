package writer

import (
	"fmt"
	"log"
	"os"
)

var content string

func Writeln(c string) {
	fmt.Printf("%v\n", c)
	content += (c + "\n")
}

func Save(path string) {
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	_, err = f.Write([]byte(content))
	if err != nil {
		log.Fatal(err)
	}
}

func Clear() {
	content = ""
}