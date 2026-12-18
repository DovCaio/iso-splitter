package iso

import "testing"
func TestReadBothEndian32(t *testing.T) {
    data := []byte{
        0x00, 0x10, 0x00, 0x00,
        0x00, 0x00, 0x10, 0x00,
    }

    got, err := readBothEndian32(data)

    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if got != 4096 {
        t.Errorf("got %d, want 4096", got)
    }
}

func TestReadBothEndian16(t *testing.T) {
    data := []byte{
        0x00, 0x10,
        0x10, 0x00,
    }

    got, err := readBothEndian16(data)

    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }

    if got != 4096 {
        t.Errorf("got %d, want 4096", got)
    }
}