package src

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

func Reset() {
	// Getting json info
	jsonFile, err := os.Open("./backups/info.json")
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("There is no backups folder or it doesn't have an info.json.")
		return
	}
	defer jsonFile.Close()

	savesArr := make([]SaveInfo, 0)
	err = json.NewDecoder(jsonFile).Decode(&savesArr)
	if err != nil {
		fmt.Println("Error decoding info.json file:", err)
		return
	}

	// Finding most recent backup
	var resetName string
	var min time.Duration = 999999999999999999
	for _, sv := range savesArr {
		if time.Since(sv.Date) < min {
			min = time.Since(sv.Date)
			resetName = sv.BackupName
		}
	}

	if resetName == "" {
		fmt.Println("Something went horroibly wrong.")
		return
	}

	// Asking user
	var input string
	fmt.Printf("Are you sure you want to reset to %s? (Y/N): ", resetName)
	fmt.Scan(&input)
	switch strings.ToUpper(strings.TrimSpace(input)) {
	case "Y":
		fmt.Println("Reseting...")
	case "N":
		fmt.Println("It's ok to have doubts :3")
		return
	default:
		fmt.Println("Response must be Y or N!")
		return
	}

	// Reseting
	Copy("./backups/"+resetName, ".", true)
}
