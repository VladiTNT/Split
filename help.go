package main

import (
	"embed"
	"fmt"
)

//go:embed help.txt
var helpFS embed.FS

func description() {
	fmt.Print(`
-----------------------SPLIT_CLI--------------------------
Split is a file/backup management tool used to copy, save 
and delete files around your project, use the 'help'
command to get more info.
----------------------------------------------------------

`)
}

func help() {
	text, err := helpFS.ReadFile("README.txt")
	if err != nil {
		fmt.Println("Error opening embedded file:", err)
		return
	}
	fmt.Print(string(text))
}
