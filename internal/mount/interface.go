package mount

import "context"

type Mounter interface {
	IsMounted(ctx context.Context, target string) (bool, error)
	Stage(ctx context.Context, source string, target string, fsType string, flags []string) error
	Publish(ctx context.Context, source string, target string, readonly bool, block bool, flags []string) error
	Unmount(ctx context.Context, target string) error
	Stats(ctx context.Context, target string, block bool) (Stats, error)
	IsBlock(ctx context.Context, target string) (bool, error)
	Expand(ctx context.Context, target string, fsType string) (int64, error)
	FindDevice(ctx context.Context, volumeID string, hintedPath string) (string, error)
	DeviceMountStatus(ctx context.Context, target string, device string) (MountStatus, error)
	Detach(ctx context.Context, target string) error
}

type Stats struct {
	TotalBytes     int64
	AvailableBytes int64
	UsedBytes      int64
	TotalInodes    int64
	FreeInodes     int64
	UsedInodes     int64
}
