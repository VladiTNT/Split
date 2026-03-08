package src

import (
	"errors"
	"fmt"
	"os"
)

func Write(filename string, wr string) {
	// Opening file
	file, err := os.OpenFile(filename, os.O_APPEND, 0755)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Printf("File %s does not exist.\n", filename)
		return
	} else if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	// Preparing the string
	wr += "\n"

	// Writing to file
	n, err := file.Write([]byte(wr))
	if err != nil {
		fmt.Println("Error writing to file:", err)
		return
	}
	fmt.Printf("Wrote %d bytes to %s.\n", n, file.Name())
}
