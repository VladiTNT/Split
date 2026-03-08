package src

import (
	"embed"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
)

func CopyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destinationFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destinationFile.Close()

	_, err = io.Copy(destinationFile, sourceFile)
	if err != nil {
		return err
	}

	err = destinationFile.Sync()
	if err != nil {
		return err
	}

	info, err := os.Stat(src)
	if err != nil {
		return err
	}
	return os.Chmod(dst, info.Mode())
}

func CopyDir(src, dst string, ignores []string) error {
	srcInfo, err := os.Stat(src)
	if err != nil {
		return err
	}

	err = os.MkdirAll(dst, srcInfo.Mode())
	if err != nil {
		return err
	}

	dirContents, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	// Trims the first path for recursive ignoring
	newIgnores := trimIgnore(slices.Clone(ignores))

	for _, entry := range dirContents {
		if slices.Contains(newIgnores, entry.Name()) {
			continue
		}

		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			if err := CopyDir(srcPath, dstPath, newIgnores); err != nil {
				return err
			}
		} else {
			if err := CopyFile(srcPath, dstPath); err != nil {
				return err
			}
		}
	}

	return nil
}

func trimIgnore(slice []string) []string {
	for i := range slice {
		var j int
		for _, r := range slice[i] {
			j++
			if r == '/' {
				break
			}
		}
		slice[i] = slice[i][j:]
	}
	slice = trimEmpty(slice)
	return slice
}

func trimEmpty(slice []string) []string {
	output := slice[:0]
	for _, s := range slice {
		if s != "" {
			output = append(output, s)
		}
	}
	return output
}

func CopyEmbeddedFS(efs embed.FS, src, dst string) error {
	entries, err := efs.ReadDir(src)
	if err != nil {
		return err
	}

	for _, e := range entries {
		srcPath := path.Join(src, e.Name())
		dstPath := filepath.Join(dst, e.Name())

		if e.IsDir() {
			if err := CopyEmbeddedFS(efs, srcPath, dstPath); err != nil {
				return err
			}
			continue
		}

		data, err := efs.ReadFile(srcPath)
		if err != nil {
			return err
		}

		if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
			return err
		}

		if err := os.WriteFile(dstPath, data, 0o644); err != nil {
			return err
		}
	}

	return nil
}
