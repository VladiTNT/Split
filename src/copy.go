package src

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func Copy(src, dst string, ignoreWarning bool) {
	// Getting info
	info, err := os.Stat(src)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Printf("Src path %s dosen't exist!\n", src)
	} else if err != nil {
		fmt.Println("Error getting info about src file:", err)
	}

	if src == dst {
		fmt.Println("Error: paths must be different!")
		return
	}

	// Checking if copying would overwrite a file
	_, err = os.Open(dst)
	if errors.Is(err, os.ErrNotExist) {
		defer fmt.Printf("Copied %s into new file/folder at %s succesfully!\n", src, dst)
	} else {
		if !ignoreWarning {
			fmt.Printf("There is already a file at %s, copy anyway? (Y/N): ", dst)

			var inp string
			fmt.Scanln(&inp)

			switch strings.TrimSpace(strings.ToUpper(inp)) {
			case "Y":
				fmt.Println("Copying...")
			case "N":
				fmt.Println("It's ok to have doubts :3")
				return
			default:
				fmt.Println("Response must be Y or N!")
				return
			}
		}
	}

	// Actual copy
	if info.IsDir() {
		err = CopyDir(src, dst, []string{})
		if err != nil {
			fmt.Println("Error copying directory:", err)
		}
	} else {
		err = CopyFile(src, dst)
		if errors.Is(err, os.ErrNotExist) {
			err = os.MkdirAll(filepath.Dir(dst), 0755)
			if err != nil {
				fmt.Println("Error making path to dst:", err)
			}
			err = CopyFile(src, dst)
			if err != nil {
				fmt.Println("Error copying file after fixing path issues:", err)
			}
		} else {
			if err != nil {
				fmt.Println("Error copying file:", err)
			}
		}
	}
}
