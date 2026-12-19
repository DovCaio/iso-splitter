package iso

import (
	"bytes"
	"errors"
	"fmt"
	"os"
)

const (
    SectorSize       = 2048
    FirstDescriptor  = 16

    PrimaryDescriptor = 1
    Terminator        = 255

    StandardIdentifier = "CD001"
)

func readPrimaryVolumeDescriptor(file *os.File) ([]byte, error) {
	for block := FirstDescriptor; ; block++ {
		data, err := readVolumePart(file, int64(block))
		if err != nil {
			return nil, fmt.Errorf("failed to read volume descriptor: %w", err)
		}

		if !bytes.Equal(data[1:6], []byte(StandardIdentifier)) {
			return nil, errors.New("invalid standard identifier")
		}

		if data[6] != 1 {
			return nil, errors.New("invalid volume descriptor version")
		}

		switch data[0] {
		case PrimaryDescriptor:
			return data, nil
		case Terminator:
			return nil, errors.New("primary volume descriptor not found")
		default:
			continue
		}
	}
}

func readVolumePart(file *os.File, block int64) ([]byte, error) {
    offset := block * SectorSize
    data := make([]byte, SectorSize)

    _, err := file.ReadAt(data, offset)
    if err != nil {
        return nil, err
    }

    return data, nil
}
