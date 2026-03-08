package src

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

func Delete(filenames []string) {
	// Ask nicely
	fmt.Printf("Are you sure you want to delete %s? (Y/N): ", filenames)
	var inp string
	fmt.Scanln(&inp)
	switch strings.ToUpper(strings.TrimSpace(inp)) {
	case "Y":
		fmt.Println("Deleteing...")
	case "N":
		fmt.Println("It's ok to have doubts :3")
		return
	default:
		fmt.Println("Response must be Y or N!")
		return
	}

	// Deletion
	for _, filename := range filenames {
		err := os.RemoveAll(filename)
		if errors.Is(err, os.ErrNotExist) {
			fmt.Printf("The file %s does not exist!\n", filename)
		} else if err != nil {
			fmt.Println("Error deleteing file:", err)
		} else {
			fmt.Printf("File %s succesfully deleted!\n", filename)
		}
	}
}
