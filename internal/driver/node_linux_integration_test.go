//go:build linux && integration

package driver

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brimble/nobus-csi/internal/cloud"
	"github.com/brimble/nobus-csi/internal/mount"
	"github.com/container-storage-interface/spec/lib/go/csi"
	"golang.org/x/sys/unix"
)

const markerFile = "marker"

// loopMounter does real mounts but takes the disk it is told to use. Loop devices have no
// serial, so FindDevice would refuse them; the mount package tests cover that check.
type loopMounter struct {
	mount.Mounter
}

func (loopMounter) FindDevice(_ context.Context, _ string, hintedPath string) (string, error) {
	return hintedPath, nil
}

// Run as root with: go test -tags integration -run Integration ./internal/driver/
func TestIntegrationNodeReplacesStaleMounts(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root for loop devices and mounts")
	}
	ctx := context.Background()
	dir := t.TempDir()
	removedDisk := newLoopDisk(t, dir, "removed")
	attachedDisk := newLoopDisk(t, dir, "attached")
	writeMarker(t, dir, removedDisk, "removed")
	writeMarker(t, dir, attachedDisk, "attached")

	staging := filepath.Join(dir, "staging")
	target := filepath.Join(dir, "target")
	mounter := loopMounter{mount.New()}
	t.Cleanup(func() {
		_ = mounter.Detach(ctx, target)
		_ = mounter.Detach(ctx, staging)
	})
	if err := mounter.Stage(ctx, removedDisk, staging, "ext4", nil); err != nil {
		t.Fatalf("stage the disk that goes away: %v", err)
	}
	if err := mounter.Publish(ctx, staging, target, false, false, nil); err != nil {
		t.Fatalf("publish the disk that goes away: %v", err)
	}

	driver := New(testConfig(), cloud.NewFake(cloud.InstanceMetadata{InstanceID: "server-1"}), mounter)
	capability := &csi.VolumeCapability{
		AccessType: mountAccess(),
		AccessMode: &csi.VolumeCapability_AccessMode{Mode: csi.VolumeCapability_AccessMode_SINGLE_NODE_WRITER},
	}
	publishContext := map[string]string{"device_path": attachedDisk}
	if _, err := driver.NodeStageVolume(ctx, &csi.NodeStageVolumeRequest{
		VolumeId:          "vol-1",
		StagingTargetPath: staging,
		PublishContext:    publishContext,
		VolumeCapability:  capability,
	}); err != nil {
		t.Fatalf("stage attached disk: %v", err)
	}
	if _, err := driver.NodePublishVolume(ctx, &csi.NodePublishVolumeRequest{
		VolumeId:          "vol-1",
		StagingTargetPath: staging,
		TargetPath:        target,
		PublishContext:    publishContext,
		VolumeCapability:  capability,
	}); err != nil {
		t.Fatalf("publish attached disk: %v", err)
	}

	for _, path := range []string{staging, target} {
		if got := readMarker(t, path); got != "attached" {
			t.Fatalf("%s shows the %q disk, expected the attached one", path, got)
		}
		mountStatus, err := mounter.DeviceMountStatus(ctx, path, attachedDisk)
		if err != nil {
			t.Fatalf("inspect %s: %v", path, err)
		}
		if mountStatus != mount.MountedFromDevice {
			t.Fatalf("expected %s to hold the attached disk, got status %d", path, mountStatus)
		}
	}

	if _, err := driver.NodeStageVolume(ctx, &csi.NodeStageVolumeRequest{
		VolumeId:          "vol-1",
		StagingTargetPath: staging,
		PublishContext:    publishContext,
		VolumeCapability:  capability,
	}); err != nil {
		t.Fatalf("restage healthy mount: %v", err)
	}
	if got := readMarker(t, target); got != "attached" {
		t.Fatalf("restaging a healthy mount changed what the target shows: %q", got)
	}
}

// Run as root with: go test -tags integration -run Integration ./internal/driver/
func TestIntegrationNodeExpandGrowsMountedExt4(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("needs root for loop devices and mounts")
	}
	ctx := context.Background()
	dir := t.TempDir()
	disk := newLoopDisk(t, dir, "grow")
	staging := filepath.Join(dir, "staging")
	target := filepath.Join(dir, "target")
	mounter := mount.New()
	t.Cleanup(func() {
		_ = mounter.Detach(ctx, target)
		_ = mounter.Detach(ctx, staging)
	})
	if err := mounter.Stage(ctx, disk, staging, "ext4", nil); err != nil {
		t.Fatalf("stage disk: %v", err)
	}
	if err := mounter.Publish(ctx, staging, target, false, false, nil); err != nil {
		t.Fatalf("publish disk: %v", err)
	}
	before := filesystemBytes(t, target)

	run(t, "truncate", "-s", "128M", filepath.Join(dir, "grow.img"))
	run(t, "losetup", "-c", disk)

	driver := New(testConfig(), cloud.NewFake(cloud.InstanceMetadata{InstanceID: "server-1"}), mounter)
	resp, err := driver.NodeExpandVolume(ctx, &csi.NodeExpandVolumeRequest{
		VolumeId:         "vol-1",
		VolumePath:       target,
		VolumeCapability: &csi.VolumeCapability{AccessType: mountAccess()},
	})
	if err != nil {
		t.Fatalf("expand volume: %v", err)
	}
	if resp.GetCapacityBytes() != 128<<20 {
		t.Fatalf("expected the grown device size 128 MiB, got %d", resp.GetCapacityBytes())
	}
	after := filesystemBytes(t, target)
	if after < before+48<<20 {
		t.Fatalf("filesystem did not grow: before %d after %d bytes", before, after)
	}
}

func filesystemBytes(t *testing.T, path string) int64 {
	t.Helper()
	var stat unix.Statfs_t
	if err := unix.Statfs(path, &stat); err != nil {
		t.Fatalf("statfs %s: %v", path, err)
	}
	return int64(stat.Blocks) * int64(stat.Bsize)
}

func newLoopDisk(t *testing.T, dir string, name string) string {
	t.Helper()
	image := filepath.Join(dir, name+".img")
	run(t, "truncate", "-s", "64M", image)
	device := strings.TrimSpace(run(t, "losetup", "--find", "--show", image))
	t.Cleanup(func() { _ = exec.Command("losetup", "-d", device).Run() })
	run(t, "mkfs.ext4", "-q", device)
	return device
}

func writeMarker(t *testing.T, dir string, device string, marker string) {
	t.Helper()
	mountPoint := filepath.Join(dir, "write-"+marker)
	if err := os.MkdirAll(mountPoint, 0o750); err != nil {
		t.Fatalf("create %s: %v", mountPoint, err)
	}
	run(t, "mount", device, mountPoint)
	defer run(t, "umount", mountPoint)
	if err := os.WriteFile(filepath.Join(mountPoint, markerFile), []byte(marker), 0o600); err != nil {
		t.Fatalf("write marker on %s: %v", device, err)
	}
}

func readMarker(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(path, markerFile))
	if err != nil {
		t.Fatalf("read marker under %s: %v", path, err)
	}
	return string(data)
}

func run(t *testing.T, name string, args ...string) string {
	t.Helper()
	output, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("%s %v: %v: %s", name, args, err, output)
	}
	return string(output)
}
