package mount

import (
	"fmt"
	"path/filepath"
	"strings"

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

// parseMountSource reads findmnt's "SOURCE FSTYPE" line. A bind mount of a
// subdirectory lists its source as /dev/vdb[/dir], so the bracketed path is dropped.
func parseMountSource(output string) (string, string, error) {
	fields := strings.Fields(output)
	if len(fields) == 0 {
		return "", "", fmt.Errorf("findmnt returned no mount source")
	}
	device, _, _ := strings.Cut(fields[0], "[")
	fsType := ""
	if len(fields) > 1 {
		fsType = fields[1]
	}
	return device, fsType, nil
}
