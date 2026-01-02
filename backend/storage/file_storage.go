package storage

import (
    "os"
    "path/filepath"
)

const (
    uploadsDir = "../uploads"
)

// SaveFile saves the uploaded file to the local filesystem.
func SaveFile(fileName string, data []byte) (string, error) {
    filePath := filepath.Join(uploadsDir, fileName)
    err := os.WriteFile(filePath, data, 0644)
    if err != nil {
        return "", err
    }
    return filePath, nil
}

// GetFilePath returns the full path of the uploaded file.
func GetFilePath(fileName string) string {
    return filepath.Join(uploadsDir, fileName)
}

// DeleteFile removes the file from the local filesystem.
func DeleteFile(fileName string) error {
    filePath := GetFilePath(fileName)
    return os.Remove(filePath)
}