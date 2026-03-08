package src

import (
	"encoding/json"
	"fmt"
	"os"
)

func Remove(name string) {
	Delete([]string{"backups/" + name})

	jsonFile, err := os.Open("backups/info.json")
	if err != nil {
		fmt.Println("Error opening info.json file:", err)
		return
	}
	defer jsonFile.Close()

	savesArr := make([]SaveInfo, 0)

	err = json.NewDecoder(jsonFile).Decode(&savesArr)
	if err != nil {
		fmt.Println("Error decoding info.json file:", err)
		return
	}

	for i, sv := range savesArr {
		if sv.BackupName == name {
			savesArr[i] = savesArr[len(savesArr)-1]
			savesArr = savesArr[:len(savesArr)-1]
			break
		}
	}

	jsonFile, err = os.Create("backups/info.json")
	if err != nil {
		fmt.Println("Error truncating info.json file:", err)
		return
	}

	enc := json.NewEncoder(jsonFile)
	enc.SetIndent("", "  ")
	err = enc.Encode(savesArr)
	if err != nil {
		fmt.Println("Error encoding info.json file:", err)
	}
}
