package main

import (
	"errors"
	"fmt"
)

const usageMessage = "usage: <program> <file-path>"

func Run(args []string) error {
	if len(args) < 1 {
		return errors.New(usageMessage)
	}

	reader, err := NewReaderFile(args[0])
	if err != nil {
		return err
	}
	defer reader.Close()

	data, err := reader.Read()
	if err != nil {
		return err
	}

	text := string(data)

	fmt.Printf("Lines: %d\n", CountLines(text))
	fmt.Printf("Words: %d\n", CountWords(text))
	fmt.Printf("Characters: %d\n", CountCharacters(text))

	return nil
}
