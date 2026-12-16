package mount

import (
	"path/filepath"

	kmount "k8s.io/mount-utils"
)

// deviceMountStatus compares the topmost mount at target with the device major:minor.
// A disk removed under a mount keeps its old device number, and that number cannot be
// handed to a new disk while the mount holds it, so a mismatch means the mount is stale
// or belongs to another disk.
func deviceMountStatus(infos []kmount.MountInfo, target string, major int, minor int) MountStatus {
	target = filepath.Clean(target)
	status := NotMounted
	for _, info := range infos {
		if filepath.Clean(info.MountPoint) != target {
			continue
		}
		status = MountedFromOtherDevice
		if info.Major == major && info.Minor == minor {
			status = MountedFromDevice
		}
	}
	return status
}
