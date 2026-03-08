package src

import (
	"bufio"
	"errors"
	"fmt"
	"os"
)

func Read(filename string) {
	// Opening file
	file, err := os.Open(filename)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Printf("Error: file %s does not exist.\n", filename)
	} else if err != nil {
		fmt.Println("Error opening file:", err)
	}
	defer file.Close()

	// scanner
	scnr := bufio.NewScanner(file)
	for scnr.Scan() {
		line := scnr.Text()
		fmt.Println(line)
	}

	if err = scnr.Err(); err != nil {
		fmt.Println("Error with scanner:", err)
	}
}
