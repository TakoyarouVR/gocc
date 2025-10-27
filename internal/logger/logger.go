package logger

import (
	"fmt"
	"os"
)

var content string

func Logln(c string) {
	fmt.Printf("%v\n", c)
	content += (c + "\n")
}

func Save(path string) {
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	_, err = f.Write([]byte(content))
	if err != nil {
		panic(err)
	}
}
