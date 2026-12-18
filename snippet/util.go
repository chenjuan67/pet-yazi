package snippet

import (
	"os"
	"path/filepath"
	"regexp"

	"github.com/knqyf263/pet/path"
)

var tomlRegEx = regexp.MustCompile(`^.+\.(toml)$`)

// getFiles returns a list of TOML files in the specified directory.
func getFiles(dir string) ([]string, error) {
	absPath, err := path.NewAbsolutePath(dir)
	if err != nil {
		return nil, err
	}

	var fileList []string
	err = filepath.Walk(
		absPath.Get(),
		func(p string, f os.FileInfo, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if !f.IsDir() && tomlRegEx.MatchString(f.Name()) {
				fileList = append(fileList, p)
			}
			return nil
		},
	)
	if err != nil {
		return nil, err
	}

	return fileList, nil
}
