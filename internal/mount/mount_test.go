package mount

import (
	"context"
	"errors"
	"os"
	"slices"
	"testing"
)

func TestFake_StagePublishUnmount(t *testing.T) {
	mounter := NewFake()
	ctx := context.Background()
	if err := mounter.Stage(ctx, "/dev/sda", "/staging", "ext4", nil); err != nil {
		t.Fatalf("stage: %v", err)
	}
	mounted, err := mounter.IsMounted(ctx, "/staging")
	if err != nil {
		t.Fatalf("inspect staging: %v", err)
	}
	if !mounted {
		t.Fatalf("expected staging path to be mounted")
	}
	if err := mounter.Publish(ctx, "/staging", "/target", false, false, nil); err != nil {
		t.Fatalf("publish: %v", err)
	}
	if err := mounter.Unmount(ctx, "/target"); err != nil {
		t.Fatalf("unmount target: %v", err)
	}
	if err := mounter.Unmount(ctx, "/staging"); err != nil {
		t.Fatalf("unmount staging: %v", err)
	}
	mounted, err = mounter.IsMounted(ctx, "/staging")
	if err != nil {
		t.Fatalf("inspect unmounted staging: %v", err)
	}
	if mounted {
		t.Fatalf("expected staging path to be unmounted")
	}
}

func TestFake_FindDevice_UsesHint(t *testing.T) {
	path, err := NewFake().FindDevice(context.Background(), "vol-1", "/dev/vdb")
	if err != nil {
		t.Fatalf("find device: %v", err)
	}
	if path != "/dev/vdb" {
		t.Fatalf("expected hinted path, got %q", path)
	}
}

func TestDeviceCandidates_IncludesTruncatedVirtioSerial(t *testing.T) {
	got := deviceCandidates("6b8b7b66-3e8b-41af-8359-2d31289b9b88")
	want := []string{
		"/dev/disk/by-id/virtio-6b8b7b66-3e8b-41af-8359-2d31289b9b88",
		"/dev/disk/by-id/virtio-6b8b7b66-3e8b-41af-8",
		"/dev/disk/by-id/scsi-0QEMU_QEMU_HARDDISK_6b8b7b66-3e8b-41af-8359-2d31289b9b88",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func TestDeviceCandidates_ShortIDHasNoTruncatedLink(t *testing.T) {
	got := deviceCandidates("vol-1")
	want := []string{
		"/dev/disk/by-id/virtio-vol-1",
		"/dev/disk/by-id/scsi-0QEMU_QEMU_HARDDISK_vol-1",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("expected %v, got %v", want, got)
	}
}

func TestSerialMatchesVolume(t *testing.T) {
	volumeID := "6b8b7b66-3e8b-41af-8359-2d31289b9b88"
	cases := map[string]bool{
		volumeID:                 true,
		"6b8b7b66-3e8b-41af-8\n": true,
		"":                       false,
		" \n":                    false,
		"6b8b7b66":               false,
		"79eae8ac-a405-4395-9":   false,
	}
	for serial, want := range cases {
		if got := serialMatchesVolume(serial, volumeID); got != want {
			t.Fatalf("serialMatchesVolume(%q) = %v, want %v", serial, got, want)
		}
	}
}

func TestUnreadableOrEmptySerialIsRefused(t *testing.T) {
	for _, readErr := range []error{nil, os.ErrPermission, os.ErrNotExist} {
		err := verifyDeviceSerial("vol-1", []string{"serial", "device/serial"}, func(string) ([]byte, error) { return nil, readErr })
		if err == nil {
			t.Fatal("missing identity was trusted")
		}
		if readErr != nil && !errors.Is(err, readErr) {
			t.Fatalf("lost serial read failure: %v", err)
		}
	}
}
