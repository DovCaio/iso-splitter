package iso

import (
	"encoding/binary"
	"testing"
)

func setBothEndian32(data []byte, value uint32) {
	binary.LittleEndian.PutUint32(data[:4], value)
	binary.BigEndian.PutUint32(data[4:8], value)
}

func setBothEndian16(data []byte, value uint16) {
	binary.LittleEndian.PutUint16(data[:2], value)
	binary.BigEndian.PutUint16(data[2:4], value)
}

func createValidPVD() []byte {
	data := make([]byte, 2048)

	copy(data[40:72], "TEST_DISC")

	setBothEndian32(data[80:88], 1000)

	setBothEndian16(data[120:124], 1)

	setBothEndian16(data[124:128], 1)

	setBothEndian16(data[128:132], 2048)

	root := data[156:190]

	root[0] = 34 
	root[1] = 0  

	setBothEndian32(root[2:10], 20)

	setBothEndian32(root[10:18], 4096)

	root[25] = 0x02

	setBothEndian16(root[28:32], 1)

	root[32] = 1

	root[33] = 0

	return data
}

func TestParsePrimaryVolumeDescriptor(t *testing.T) {
	data := createValidPVD()

	image, err := parsePrimaryVolumeDescriptor(data)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if image == nil {
		t.Fatal("expected image, got nil")
	}

	if image.VolumeID != "TEST_DISC" {
		t.Errorf("expected VolumeID TEST_DISC, got %q", image.VolumeID)
	}

	if image.Size != 2048000 {
		t.Errorf("expected Size 2048000, got %d", image.Size)
	}

	if image.LogicalBlockSize != 2048 {
		t.Errorf("expected LogicalBlockSize 2048, got %d", image.LogicalBlockSize)
	}

	if image.RootDirectory.ExtentLocation != 20 {
		t.Errorf("expected ExtentLocation 20, got %d",
			image.RootDirectory.ExtentLocation)
	}

	if image.RootDirectory.DataLength != 4096 {
		t.Errorf("expected DataLength 4096, got %d",
			image.RootDirectory.DataLength)
	}

	if !image.RootDirectory.IsDirectory {
		t.Error("expected root entry to be a directory")
	}
}

func TestParsePrimaryVolumeDescriptorInvalidSize(t *testing.T) {
	data := make([]byte, 100)

	_, err := parsePrimaryVolumeDescriptor(data)

	if err == nil {
		t.Fatal("expected error for invalid descriptor size")
	}
}

func TestParsePrimaryVolumeDescriptorInvalidRootRecord(t *testing.T) {
	data := createValidPVD()

	data[156] = 0

	_, err := parsePrimaryVolumeDescriptor(data)

	if err == nil {
		t.Fatal("expected error for invalid root directory record")
	}
}

func TestParsePrimaryVolumeDescriptorRootNotDirectory(t *testing.T) {
	data := createValidPVD()

	data[156+25] = 0

	image, err := parsePrimaryVolumeDescriptor(data)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if image.RootDirectory.IsDirectory {
		t.Error("expected root entry not to be a directory")
	}
}