package iso

import (
	"encoding/binary"
	"errors"
	"strings"
)

func parsePrimaryVolumeDescriptor(data []byte) (*Image, error) {
	if len(data) < 2048 {
		return nil, errors.New("invalid primary volume descriptor size")
	}

	volumeId := strings.TrimRight(string(data[40:72]), " \x00")

	volumeSpace := binary.LittleEndian.Uint32(data[80:84])

	logicalBlockSize := binary.LittleEndian.Uint16(data[128:130])

	root := data[156:190]

	if root[0] != 34 {
		return nil, errors.New("invalid root directory record")
	}

	rootEntry := DirectoryEntry{
		ExtentLocation: binary.LittleEndian.Uint32(root[2:6]),
		DataLength:     binary.LittleEndian.Uint32(root[10:14]),
		IsDirectory:    root[25]&0x02 != 0,
	}

	image := &Image{
		VolumeId:        volumeId,
		Size:            int64(volumeSpace) * int64(logicalBlockSize),
		LogicalBlockSize: int64(logicalBlockSize),
		RootDirectory:   rootEntry,
	}

	return image, nil
}
