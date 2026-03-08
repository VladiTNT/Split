package main

import (
	"fmt"
	"os"

	src "github.com/VladiTNT/Split-Lite/src"
)

func main() {
	if len(os.Args) < 2 {
		description()
		return
	}

	switch os.Args[1] {
	case "help":
		help()
	case "save":
		if len(os.Args) < 3 {
			fmt.Println("Error: No project name provided!")
			return
		}
		src.Save(os.Args[2])
	case "new":
		if len(os.Args) < 3 {
			fmt.Println("Error: No file name provided!")
			return
		}
		src.Newfile(os.Args[2])
	case "del":
		if len(os.Args) < 3 {
			fmt.Println("Error: No file name provided!")
			return
		}
		src.Delete(os.Args[2:])
	case "copy":
		if len(os.Args) < 4 {
			fmt.Println("Error: Paths not specified!")
			return
		}
		src.Copy(os.Args[2], os.Args[3], false)
	case "clear":
		src.ClearBackups()
	case "write":
		if len(os.Args) < 4 {
			fmt.Println("Error: You need a file and a string.")
			return
		}
		src.Write(os.Args[2], os.Args[3])
	case "read":
		if len(os.Args) < 3 {
			fmt.Println("Error: No file name provided!")
			return
		}
		src.Read(os.Args[2])
	case "reset":
		src.Reset()
	case "showdir":
		if len(os.Args) < 3 {
			fmt.Println("Error: No folder name provided!")
			return
		}
		src.ShowDir(os.Args[2], 0, os.Args[3:])
	case "remove":
		if len(os.Args) < 3 {
			fmt.Println("Error: No backup name provided!")
			return
		}
		src.Remove(os.Args[2])
	default:
		fmt.Println("Unknown command.")
	}
}
