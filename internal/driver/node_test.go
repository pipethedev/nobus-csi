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

func TestNodeGetInfo_EmptyRegion_OmitsRegionTopology(t *testing.T) {
	config := Config{
		DriverName:             DefaultDriverName,
		Version:                DefaultVersion,
		Mode:                   ModeAll,
		Endpoint:               DefaultEndpoint,
		MinimumVolumeBytes:     testGiB,
		VolumeGranularityBytes: testGiB,
		AvailabilityZone:       "nobus-wa-az2",
	}
	provider := cloud.NewFake(cloud.InstanceMetadata{
		InstanceID:       "server-1",
		AvailabilityZone: "nova",
	})
	driver := New(config, provider, mount.NewFake())
	resp, err := driver.NodeGetInfo(context.Background(), &csi.NodeGetInfoRequest{})
	if err != nil {
		t.Fatalf("get node info: %v", err)
	}
	if resp.GetNodeId() != "server-1" {
		t.Fatalf("expected node id server-1, got %q", resp.GetNodeId())
	}
	segments := resp.GetAccessibleTopology().GetSegments()
	if segments["topology.csi.nobus.io/zone"] != "nobus-wa-az2" {
		t.Fatalf("expected configured zone, got %q", segments["topology.csi.nobus.io/zone"])
	}
	if _, ok := segments["topology.csi.nobus.io/region"]; ok {
		t.Fatalf("expected empty region to be omitted")
	}
}

func TestNodeGetInfo_ProviderZoneIsKeptWhenSpecific(t *testing.T) {
	config := testConfig()
	config.AvailabilityZone = "az1"
	provider := cloud.NewFake(cloud.InstanceMetadata{
		InstanceID:       "server-1",
		AvailabilityZone: "az2",
	})
	driver := New(config, provider, mount.NewFake())
	resp, err := driver.NodeGetInfo(context.Background(), &csi.NodeGetInfoRequest{})
	if err != nil {
		t.Fatalf("get node info: %v", err)
	}
	segments := resp.GetAccessibleTopology().GetSegments()
	if segments[TopologyZoneKey] != "az2" {
		t.Fatalf("expected provider zone, got %q", segments[TopologyZoneKey])
	}
}

func TestNodeUnstageVolume_MissingVolumeID_ReturnsInvalidArgument(t *testing.T) {
	driver := newTestDriver()
	_, err := driver.NodeUnstageVolume(context.Background(), &csi.NodeUnstageVolumeRequest{
		StagingTargetPath: "/staging",
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument, got %s (%v)", status.Code(err), err)
	}
}

func TestNodeUnpublishVolume_MissingVolumeID_ReturnsInvalidArgument(t *testing.T) {
	driver := newTestDriver()
	_, err := driver.NodeUnpublishVolume(context.Background(), &csi.NodeUnpublishVolumeRequest{
		TargetPath: "/target",
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected InvalidArgument, got %s (%v)", status.Code(err), err)
	}
}

func TestNodeStageVolume_RestartedDriverLeavesExistingMount(t *testing.T) {
	mounter := mount.NewFake()
	provider := cloud.NewFake(cloud.InstanceMetadata{InstanceID: "server-1"})
	req := &csi.NodeStageVolumeRequest{
		VolumeId:          "vol-1",
		StagingTargetPath: "/staging",
		PublishContext:    map[string]string{"device_path": "/dev/vdc"},
		VolumeCapability: &csi.VolumeCapability{
			AccessType: mountAccess(),
			AccessMode: &csi.VolumeCapability_AccessMode{
				Mode: csi.VolumeCapability_AccessMode_SINGLE_NODE_WRITER,
			},
		},
	}
	first := New(testConfig(), provider, mounter)
	if _, err := first.NodeStageVolume(context.Background(), req); err != nil {
		t.Fatalf("stage volume: %v", err)
	}
	second := New(testConfig(), provider, mounter)
	if _, err := second.NodeStageVolume(context.Background(), req); err != nil {
		t.Fatalf("restage after restart: %v", err)
	}
	mounted, err := mounter.IsMounted(context.Background(), "/staging")
	if err != nil {
		t.Fatalf("inspect staging mount: %v", err)
	}
	if !mounted {
		t.Fatalf("expected staging path to stay mounted")
	}
}

func TestNodePublishVolume_RestartedDriverLeavesExistingMount(t *testing.T) {
	mounter := mount.NewFake()
	provider := cloud.NewFake(cloud.InstanceMetadata{InstanceID: "server-1"})
	req := &csi.NodePublishVolumeRequest{
		VolumeId:          "vol-1",
		TargetPath:        "/target",
		StagingTargetPath: "/staging",
		VolumeCapability: &csi.VolumeCapability{
			AccessType: mountAccess(),
			AccessMode: &csi.VolumeCapability_AccessMode{
				Mode: csi.VolumeCapability_AccessMode_SINGLE_NODE_WRITER,
			},
		},
	}
	if err := mounter.Stage(context.Background(), "/dev/disk/by-id/virtio-vol-1", "/staging", "ext4", nil); err != nil {
		t.Fatalf("stage volume: %v", err)
	}
	first := New(testConfig(), provider, mounter)
	if _, err := first.NodePublishVolume(context.Background(), req); err != nil {
		t.Fatalf("publish volume: %v", err)
	}
	second := New(testConfig(), provider, mounter)
	if _, err := second.NodePublishVolume(context.Background(), req); err != nil {
		t.Fatalf("republish after restart: %v", err)
	}
	mounted, err := mounter.IsMounted(context.Background(), "/target")
	if err != nil {
		t.Fatalf("inspect target mount: %v", err)
	}
	if !mounted {
		t.Fatalf("expected target path to stay mounted")
	}
}

func TestNodePublishVolume_BlockModeResolvesDevice(t *testing.T) {
	mounter := mount.NewFake()
	driver := New(testConfig(), cloud.NewFake(cloud.InstanceMetadata{InstanceID: "server-1"}), mounter)
	_, err := driver.NodePublishVolume(context.Background(), &csi.NodePublishVolumeRequest{
		VolumeId:   "vol-1",
		TargetPath: "/target/block",
		VolumeCapability: &csi.VolumeCapability{
			AccessType: &csi.VolumeCapability_Block{
				Block: &csi.VolumeCapability_BlockVolume{},
			},
			AccessMode: &csi.VolumeCapability_AccessMode{
				Mode: csi.VolumeCapability_AccessMode_SINGLE_NODE_WRITER,
			},
		},
	})
	if err != nil {
		t.Fatalf("publish block volume: %v", err)
	}
	mounted, err := mounter.IsMounted(context.Background(), "/target/block")
	if err != nil {
		t.Fatalf("inspect fake mount: %v", err)
	}
	if !mounted {
		t.Fatalf("expected block target to be mounted")
	}
}

type detachCountingMounter struct {
	*mount.Fake
	detaches int
}

func (m *detachCountingMounter) Detach(ctx context.Context, target string) error {
	m.detaches++
	return m.Fake.Detach(ctx, target)
}

func stageRequest(devicePath string) *csi.NodeStageVolumeRequest {
	return &csi.NodeStageVolumeRequest{
		VolumeId:          "vol-1",
		StagingTargetPath: "/staging",
		PublishContext:    map[string]string{"device_path": devicePath},
		VolumeCapability: &csi.VolumeCapability{
			AccessType: mountAccess(),
			AccessMode: &csi.VolumeCapability_AccessMode{
				Mode: csi.VolumeCapability_AccessMode_SINGLE_NODE_WRITER,
			},
		},
	}
}

func TestNodeStageVolume_StaleMountIsReplaced(t *testing.T) {
	mounter := &detachCountingMounter{Fake: mount.NewFake()}
	if err := mounter.Stage(context.Background(), "/dev/vdr", "/staging", "ext4", nil); err != nil {
		t.Fatalf("leave stale mount: %v", err)
	}
	driver := New(testConfig(), cloud.NewFake(cloud.InstanceMetadata{InstanceID: "server-1"}), mounter)
	if _, err := driver.NodeStageVolume(context.Background(), stageRequest("/dev/vdh")); err != nil {
		t.Fatalf("stage volume: %v", err)
	}
	mountStatus, err := mounter.DeviceMountStatus(context.Background(), "/staging", "/dev/vdh")
	if err != nil {
		t.Fatalf("inspect staging mount: %v", err)
	}
	if mountStatus != mount.MountedFromDevice {
		t.Fatalf("expected staging path to hold the attached disk, got status %d", mountStatus)
	}
	if mounter.detaches != 1 {
		t.Fatalf("expected the stale mount to be detached once, got %d", mounter.detaches)
	}
}

func TestNodeStageVolume_HealthyMountIsNotDetached(t *testing.T) {
	mounter := &detachCountingMounter{Fake: mount.NewFake()}
	driver := New(testConfig(), cloud.NewFake(cloud.InstanceMetadata{InstanceID: "server-1"}), mounter)
	for range 2 {
		if _, err := driver.NodeStageVolume(context.Background(), stageRequest("/dev/vdh")); err != nil {
			t.Fatalf("stage volume: %v", err)
		}
	}
	if mounter.detaches != 0 {
		t.Fatalf("expected a healthy mount to be left alone, got %d detaches", mounter.detaches)
	}
}

func TestNodePublishVolume_StaleBindIsReplaced(t *testing.T) {
	ctx := context.Background()
	mounter := &detachCountingMounter{Fake: mount.NewFake()}
	if err := mounter.Stage(ctx, "/dev/vdr", "/old-staging", "ext4", nil); err != nil {
		t.Fatalf("leave stale staging mount: %v", err)
	}
	if err := mounter.Publish(ctx, "/old-staging", "/target", false, false, nil); err != nil {
		t.Fatalf("leave stale bind: %v", err)
	}
	if err := mounter.Stage(ctx, "/dev/vdh", "/staging", "ext4", nil); err != nil {
		t.Fatalf("stage attached disk: %v", err)
	}
	driver := New(testConfig(), cloud.NewFake(cloud.InstanceMetadata{InstanceID: "server-1"}), mounter)
	_, err := driver.NodePublishVolume(ctx, &csi.NodePublishVolumeRequest{
		VolumeId:          "vol-1",
		TargetPath:        "/target",
		StagingTargetPath: "/staging",
		PublishContext:    map[string]string{"device_path": "/dev/vdh"},
		VolumeCapability: &csi.VolumeCapability{
			AccessType: mountAccess(),
			AccessMode: &csi.VolumeCapability_AccessMode{
				Mode: csi.VolumeCapability_AccessMode_SINGLE_NODE_WRITER,
			},
		},
	})
	if err != nil {
		t.Fatalf("publish volume: %v", err)
	}
	mountStatus, err := mounter.DeviceMountStatus(ctx, "/target", "/dev/vdh")
	if err != nil {
		t.Fatalf("inspect target mount: %v", err)
	}
	if mountStatus != mount.MountedFromDevice {
		t.Fatalf("expected target to expose the attached disk, got status %d", mountStatus)
	}
	if mounter.detaches != 1 {
		t.Fatalf("expected the stale bind to be detached once, got %d", mounter.detaches)
	}
}

func TestNodeExpandVolume_ReportsTheGrownDeviceSize(t *testing.T) {
	driver := New(testConfig(), cloud.NewFake(cloud.InstanceMetadata{InstanceID: "server-1"}), mount.NewFake())
	resp, err := driver.NodeExpandVolume(context.Background(), &csi.NodeExpandVolumeRequest{
		VolumeId:   "vol-1",
		VolumePath: "/target",
	})
	if err != nil {
		t.Fatalf("expand volume: %v", err)
	}
	if resp.GetCapacityBytes() != 1<<30 {
		t.Fatalf("expected the device size from the mounter, got %d", resp.GetCapacityBytes())
	}
}
