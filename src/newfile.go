package src

import (
	"errors"
	"fmt"
	"os"
)

func Newfile(filename string) {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_EXCL|os.O_RDONLY, 0644)
	if errors.Is(err, os.ErrExist) {
		fmt.Printf("Error: file %s already exists.\n", filename)
	} else if err != nil {
		fmt.Println("Error making file:", err)
	} else {
		fmt.Println("File created succesfully!")
	}
	defer file.Close()
}
