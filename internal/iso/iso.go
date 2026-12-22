package iso

import (
	"errors"
	"fmt"
	"os"
)


type Image struct {
	Path string
	Size int64
	VolumeID string
	LogicalBlockSize int64
	TotalBlocks int64
	RootDirectory DirectoryEntry
}

type DirectoryEntry struct {
	ExtentLocation uint32
	DataLength uint32
	IsDirectory bool
}

func Open(path string) (*Image, error) {
    file, err := os.Open(path)
    if err != nil {
        return nil, fmt.Errorf("failed to open ISO: %w", err)
    }
    defer file.Close()

    info, err := file.Stat()
    if err != nil {
        return nil, fmt.Errorf("failed to get ISO file information: %w", err)
    }

    if !info.Mode().IsRegular() {
        return nil, errors.New("ISO path is not a regular file")
    }

    pvd, err := readPrimaryVolumeDescriptor(file)
    if err != nil {
        return nil, fmt.Errorf("failed to read primary volume descriptor: %w", err)
    }

    image, err := parsePrimaryVolumeDescriptor(pvd)
    if err != nil {
        return nil, fmt.Errorf("failed to parse primary volume descriptor: %w", err)
    }

    image.Path = path
    image.Size = info.Size()

    return image, nil
}