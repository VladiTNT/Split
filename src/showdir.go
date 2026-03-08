package src

import (
	"errors"
	"fmt"
	"os"
	"slices"
)

func ShowDir(dirName string, recursionDepth int, flags []string) {
	entries, err := os.ReadDir(dirName)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Printf("Directory %s does not exist.\n", dirName)
		return
	} else if err != nil {
		fmt.Println("Error getting dir entries:", err)
		return
	}

	indent := ""
	for range recursionDepth {
		indent += "  "
	}

	for _, entry := range entries {
		fmt.Println(indent + "-" + entry.Name())
		if entry.IsDir() && slices.Contains(flags, "-all") {
			ShowDir(dirName+"/"+entry.Name(), recursionDepth+1, flags)
		}
	}
}
