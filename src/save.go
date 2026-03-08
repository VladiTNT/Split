package src

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"
)

type SaveInfo struct {
	BackupName string    `json:"backup"`
	Date       time.Time `json:"date"`
}

func Save(projectName string) {
	err := os.Mkdir("backups/"+projectName, 0755)
	// If the backups folder dosen't exist:
	if errors.Is(err, os.ErrNotExist) {
		// Makes the backups folder
		err = os.Mkdir("backups", 0755)
		if err != nil {
			fmt.Println("Error making backups folder:", err)
		} else {
			fmt.Println("Backups folder created succesfully!")
		}
		// Making the projectName folder anyway:
		err = os.Mkdir("backups/"+projectName, 0755)
		if err != nil {
			fmt.Println("Error making backup folder:", err)
			return
		} else {
			fmt.Printf("Backup folder %s created succesfully!\n", projectName)
		}
		// If there is a folder with projectName already there:
	} else if errors.Is(err, os.ErrExist) {
		fmt.Printf("Backup %s already exists! Please give it a different name!\n", projectName)
		return
	} else if err != nil {
		fmt.Println("Error making backup folder:", err)
		return
	} else {
		fmt.Printf("Backup folder %s created succesfully!\n", projectName)
	}

	// Getting file names in project dirrectories
	dirContents, err := os.ReadDir(".")
	if err != nil {
		fmt.Println("Error getting entry names in root directory:", err)
		return
	}

	// Check if there are any files to ignore
	ignoreFiles := []string{}
	file, err := os.Open(".gitignore")
	if errors.Is(err, os.ErrNotExist) {
		ignoreFiles = []string{}
	} else if err != nil {
		fmt.Println("Error opening ignore file:", err)
	} else {
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := scanner.Text()
			ignoreFiles = append(ignoreFiles, line)
		}

		if err = scanner.Err(); err != nil {
			fmt.Println("Scanner error:", err)
		}
	}

	// Saves all the files in the project directory
	for _, entry := range dirContents {
		if entry.Name() == "backups" || entry.Name() == ".gitignore" || slices.Contains(ignoreFiles, entry.Name()) {
			continue
		}

		if entry.IsDir() {
			src := fmt.Sprintf("./%s", entry.Name())
			dst := fmt.Sprintf("backups/%s/%s", projectName, entry.Name())
			err = CopyDir(src, dst, ignoreFiles)
			if err != nil {
				fmt.Println("Error copying directory:", err)
			} else {
				fmt.Printf("Cloned folder %s into %s.\n", entry.Name(), dst)
			}
		} else {
			src := fmt.Sprintf("./%s", entry.Name())
			dst := fmt.Sprintf("backups/%s/%s", projectName, entry.Name())
			err = CopyFile(src, dst)
			if err != nil {
				fmt.Println("Error copying file:", err)
			} else {
				fmt.Printf("Cloned file %s into %s.\n", entry.Name(), dst)
			}
		}
	}

	fmt.Printf("Backup %s saved succesfully!\n", projectName)

	// Saving info about the backup

	// Opening info.json file
	jsonFile, err := os.Open("./backups/info.json")
	if errors.Is(err, os.ErrNotExist) {
		jsonFile, err = os.Create("./backups/info.json")
		if err != nil {
			fmt.Println("Error making info.json file:", err)
			return
		}
	} else if err != nil {
		fmt.Println("Error when opening info.json file:", err)
		return
	}
	defer jsonFile.Close()

	// Initializing array and adding current info
	savesArr := make([]SaveInfo, 0)

	// Stupid fucking error when decoding happens when info.json is empty
	json.NewDecoder(jsonFile).Decode(&savesArr)

	thisSave := SaveInfo{
		BackupName: projectName,
		Date:       time.Now(),
	}
	savesArr = append(savesArr, thisSave)

	jsonFile, err = os.Create("./backups/info.json")
	if err != nil {
		fmt.Println("Error finalizing info.json file:", err)
		return
	}
	enc := json.NewEncoder(jsonFile)
	enc.SetIndent("", "  ")
	err = enc.Encode(savesArr)
	if err != nil {
		fmt.Println("Error encoding info.json file:", err)
	}

}
