package mount

// MountStatus says what a target path holds compared with the device it should hold.
type MountStatus int

const (
	NotMounted MountStatus = iota
	MountedFromDevice
	MountedFromOtherDevice
)
