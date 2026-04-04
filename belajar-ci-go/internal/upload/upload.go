package upload

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

var allowedExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".webp": true,
}

type Uploader struct {
	Dir     string
	MaxSize int64
}

func New(dir string, maxSize int64) *Uploader {
	return &Uploader{Dir: dir, MaxSize: maxSize}
}

func (u *Uploader) Save(fh *multipart.FileHeader) (string, error) {
	if fh.Size > u.MaxSize {
		return "", fmt.Errorf("file size %d exceeds maximum %d bytes", fh.Size, u.MaxSize)
	}

	ext := strings.ToLower(filepath.Ext(fh.Filename))
	if !allowedExtensions[ext] {
		return "", fmt.Errorf("file type %s is not allowed", ext)
	}

	filename := uuid.New().String() + ext

	src, err := fh.Open()
	if err != nil {
		return "", fmt.Errorf("open uploaded file: %w", err)
	}
	defer src.Close()

	dstPath := filepath.Join(u.Dir, filename)
	dst, err := os.Create(dstPath)
	if err != nil {
		return "", fmt.Errorf("create destination file: %w", err)
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		os.Remove(dstPath)
		return "", fmt.Errorf("copy file: %w", err)
	}

	return filename, nil
}

func (u *Uploader) Delete(filename string) error {
	if filename == "" {
		return nil
	}
	path := filepath.Join(u.Dir, filename)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("delete file: %w", err)
	}
	return nil
}
