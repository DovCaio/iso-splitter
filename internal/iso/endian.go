package iso

import (
	"encoding/binary"
	"errors"
	"fmt"
)

func readBothEndian32(data []byte) (uint32, error) {

	if len(data) < 8 {
		return 0, fmt.Errorf("data slice too short to read both-endian uint32")
	}
	
	little := binary.LittleEndian.Uint32(data[:4])
	big := binary.BigEndian.Uint32(data[4:8])

	if little != big {
		return 0, fmt.Errorf("mismatched values for both-endian uint32: little=%d, big=%d", little, big)
	}

	return little, nil

}

func readBothEndian16(data []byte) (uint16, error) {
    if len(data) != 4 {
        return 0, errors.New("invalid data length")
    }

    little := binary.LittleEndian.Uint16(data[:2])
    big := binary.BigEndian.Uint16(data[2:])

    if little != big {
        return 0, errors.New("inconsistent endian values")
    }

    return little, nil
}