package iso

import (
	"os"
	"path/filepath"
	"testing"
)

func createDescriptor(
    descriptorType byte,
) []byte {
    data := make([]byte, SectorSize)

    data[0] = descriptorType
    copy(data[1:6], "CD001")
    data[6] = 1

    return data
}

func createTestISO(t *testing.T) *os.File {
    t.Helper()

    dir := t.TempDir()
    path := filepath.Join(dir, "test.iso")

    file, err := os.Create(path)
    if err != nil {
        t.Fatal(err)
    }

    t.Cleanup(func() {
        file.Close()
    })

    padding := make([]byte, 16*SectorSize)

    if _, err := file.Write(padding); err != nil {
        t.Fatal(err)
    }

    if _, err := file.Write(createDescriptor(2)); err != nil {
        t.Fatal(err)
    }

    if _, err := file.Write(createDescriptor(1)); err != nil {
        t.Fatal(err)
    }

    if _, err := file.Write(createDescriptor(255)); err != nil {
        t.Fatal(err)
    }

    return file
}

func TestReadPrimaryVolumeDescriptor(t *testing.T) {
    file := createTestISO(t)

    pvd, err := readPrimaryVolumeDescriptor(file)

    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if pvd[0] != PrimaryDescriptor {
        t.Errorf("expected PVD type 1, got %d", pvd[0])
    }
}