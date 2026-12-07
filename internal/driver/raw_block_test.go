package driver

import (
	"context"
	"testing"

	"github.com/brimble/nobus-csi/internal/cloud"
	"github.com/brimble/nobus-csi/internal/mount"
	"github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestNodeRawBlockStageVerifiesDeviceWithoutFormatting(t *testing.T) {
	mounter := &rawBlockMounter{Fake: mount.NewFake()}
	d := New(testConfig(), cloud.NewFake(cloud.InstanceMetadata{}), mounter)
	req := &csi.NodeStageVolumeRequest{
		VolumeId: "vol-1", StagingTargetPath: "/staging",
		PublishContext:   map[string]string{"device_path": "/dev/vdb"},
		VolumeCapability: &csi.VolumeCapability{AccessType: &csi.VolumeCapability_Block{Block: &csi.VolumeCapability_BlockVolume{}}},
	}
	for range 2 {
		if _, err := d.NodeStageVolume(context.Background(), req); err != nil {
			t.Fatal(err)
		}
	}
	if mounter.staged || mounter.verified != 2 || mounter.volumeID != "vol-1" || mounter.hint != "/dev/vdb" {
		t.Fatalf("raw block must verify the requested disk on every call without staging: %+v", mounter)
	}
}

func TestNodeRawBlockStageRejectsUnverifiedDevice(t *testing.T) {
	mounter := &rawBlockMounter{Fake: mount.NewFake(), findErr: cloud.ErrConflict}
	d := New(testConfig(), cloud.NewFake(cloud.InstanceMetadata{}), mounter)
	_, err := d.NodeStageVolume(context.Background(), &csi.NodeStageVolumeRequest{
		VolumeId: "vol-1", StagingTargetPath: "/staging",
		VolumeCapability: &csi.VolumeCapability{AccessType: &csi.VolumeCapability_Block{Block: &csi.VolumeCapability_BlockVolume{}}},
	})
	if status.Code(err) != codes.FailedPrecondition || mounter.staged || mounter.verified != 1 {
		t.Fatalf("unverified disk must be refused without formatting: %v", err)
	}
}

type rawBlockMounter struct {
	*mount.Fake
	staged         bool
	verified       int
	volumeID, hint string
	findErr        error
}

func (m *rawBlockMounter) Stage(context.Context, string, string, string, []string) error {
	m.staged = true
	return nil
}

func (m *rawBlockMounter) FindDevice(ctx context.Context, volumeID, hint string) (string, error) {
	m.verified++
	m.volumeID, m.hint = volumeID, hint
	if m.findErr != nil {
		return "", m.findErr
	}
	return m.Fake.FindDevice(ctx, volumeID, hint)
}
