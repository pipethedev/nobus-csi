//go:build linux

package mount

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/brimble/nobus-csi/internal/cloud"
)

func TestLinuxDeviceHintDoesNotBypassIdentity(t *testing.T) {
	target := t.TempDir() + "/not-a-disk"
	if err := os.WriteFile(target, nil, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := (&Linux{}).FindDevice(ctx, "vol-1", target)
	if !errors.Is(err, context.Canceled) || !errors.Is(err, cloud.ErrInvalid) {
		t.Fatalf("hint was trusted or error lost: %v", err)
	}
}

func TestLinuxCharacterDeviceIsNotBlock(t *testing.T) {
	block, err := (&Linux{}).IsBlock(context.Background(), "/dev/null")
	if err != nil || block {
		t.Fatalf("character device accepted as block: %v", err)
	}
}
