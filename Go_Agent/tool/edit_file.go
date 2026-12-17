package tool

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// TODO: seperate editing and creation
var EditFileDefinition = ToolDefinition{
	Name: "edit_file",
	Description: `Make edits to a text file.
	Replaces 'old_str' with 'new_str' in the given file. 'old_str' and 'new_str' MUST be different from each other.
	If file does not exist,set 'old_str' to an empty string and 'new_str' to the full file content, this tool will create the file.`,
	InputSchema: EditFileInputSchema,
	Function:    EditFile,
}

type EditFileInput struct {
	Path   string `json:"path" jsonschema_description:"The path to the file."`
	OldStr string `json:"old_str" jsonschema_description:"Text to search for - must match exactly and must only have one match exactly."`
	NewStr string `json:"new_str" jsonschema_description:"Text to replace old_str with."`
}

var EditFileInputSchema = GenerateSchema[EditFileInput]()

func EditFile(input json.RawMessage) (string, error) {
	editFileInput := EditFileInput{}
	err := json.Unmarshal(input, &editFileInput)
	if err != nil {
		return "error processing json input.", err
	}

	if editFileInput.Path == "" {
		return "", fmt.Errorf("path must not be empty")
	}

	if editFileInput.OldStr == editFileInput.NewStr {
		return "", fmt.Errorf("old_str and new_str must be different; to create a new file, set old_str to an empty string")
	}

	contentBytes, err := os.ReadFile(editFileInput.Path)

	if err != nil {
		if os.IsNotExist(err) && editFileInput.OldStr == "" {
			return CreateNewFile(editFileInput.Path, editFileInput.NewStr)
		}
		return "", err
	}

	oldContent := string(contentBytes)
	if !strings.Contains(oldContent, editFileInput.OldStr) {
		return "", fmt.Errorf("text not found in %s", editFileInput.Path)
	}

	newContent := strings.Replace(oldContent, editFileInput.OldStr, editFileInput.NewStr, -1)
	err = os.WriteFile(editFileInput.Path, []byte(newContent), 0644)
	if err != nil {
		return "", err
	}

	return "file updated", nil
}

func CreateNewFile(filePath, content string) (string, error) {
	err := os.MkdirAll(filepath.Dir(filePath), 0755)
	if err != nil {
		return fmt.Sprintf("failed to create directory %s", filePath), err
	}

	err = os.WriteFile(filePath, []byte(content), 0644)
	if err != nil {
		return "", err
	}

	return "file created", nil
}
