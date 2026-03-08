package src

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

func ClearBackups() {
	// Getting dir entries
	entries, err := os.ReadDir("./backups")
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("Your project has no backups folder!")
		return
	} else if err != nil {
		fmt.Println("Error reading entries:", err)
		return
	}

	// Getting names of dir entries
	names := make([]string, 0)
	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	// Asking user
	var input string
	fmt.Println(names)
	fmt.Print("Are you sure you want to delete these backups? (Y/N): ")
	fmt.Scan(&input)
	switch strings.ToUpper(strings.TrimSpace(input)) {
	case "Y":
		fmt.Println("Deleteing...")
	case "N":
		fmt.Println("It's ok to have doubts :3")
		return
	default:
		fmt.Println("Response must be Y or N!")
		return
	}

	// Deleting bakups
	for _, entry := range entries {
		if err = os.RemoveAll("./backups/" + entry.Name()); err != nil {
			fmt.Println("Error deleteing this file:", entry.Name())
		} else {
			fmt.Println("Backups cleared successfully!")
		}
	}
}
