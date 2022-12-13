package main

import (
	"io"
	"io/ioutil"
	"os"

	"github.com/01-edu/z01"
)

func main() {
	arguments := os.Args
	if len(arguments) == 1 {
		reader, _ := io.ReadAll(os.Stdin)
		for _, line := range reader {
			z01.PrintRune(rune(line))
		}
	} else {
		for i := 0; i < len(arguments); i++ {
			file, err := ioutil.ReadFile(os.Args[i])
			if err != nil {
				msg := "ERROR: " + err.Error()
				for _, letter := range msg {
					z01.PrintRune(letter)
				}
				z01.PrintRune('\n')
				os.Exit(1)
			} else {
				readerFile(file)
			}
		}
	}
}

func readerFile(text []byte) {
	filecontent := string(text)
	for _, letter := range filecontent {
		z01.PrintRune(letter)
	}
}
