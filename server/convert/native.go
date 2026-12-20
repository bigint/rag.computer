package convert

import (
	"fmt"
	"io"
	"os"
	"unicode/utf8"
)

const MaxTextChars = 50_000_000

var nativeExtensions = map[string]bool{".txt": true, ".md": true, ".csv": true, ".tsv": true, ".json": true, ".xml": true}

func IsNative(filename string) bool {
	return nativeExtensions[Extension(filename)]
}

func readNative(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", transient("The staged file couldn't be read.", err)
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, MaxTextChars*utf8.UTFMax+1))
	if err != nil {
		return "", transient("The staged file couldn't be read.", err)
	}
	if len(raw) > MaxTextChars*utf8.UTFMax {
		return "", permanent(fmt.Sprintf("Extracted text exceeds the maximum of %d characters.", MaxTextChars), nil)
	}
	if !utf8.Valid(raw) {
		return "", permanent("The file isn't valid UTF-8 text.", nil)
	}
	text := string(raw)
	if err := guardLength(text); err != nil {
		return "", err
	}
	return text, nil
}

func guardLength(text string) error {
	if count := utf8.RuneCountInString(text); count > MaxTextChars {
		return permanent(fmt.Sprintf("Extracted text length %d exceeds the maximum of %d characters.", count, MaxTextChars), nil)
	}
	return nil
}
