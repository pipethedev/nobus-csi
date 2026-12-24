package driver

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
)

const (
	DefaultDriverName             = "csi.nobus.io"
	DefaultVersion                = "0.1.0"
	DefaultEndpoint               = "unix:///csi/csi.sock"
	DefaultMinimumVolumeBytes     = int64(1 << 30)
	DefaultVolumeGranularityBytes = int64(1 << 30)
)

type Mode string

const (
	ModeController Mode = "controller"
	ModeNode       Mode = "node"
	ModeAll        Mode = "all"
)

type Config struct {
	DriverName             string
	Version                string
	Endpoint               string
	Mode                   Mode
	APIURL                 string
	APIKey                 string
	AllowFake              bool
	ProjectID              string
	AvailabilityZone       string
	VolumeType             string
	MinimumVolumeBytes     int64
	VolumeGranularityBytes int64
	// MaxVolumesPerNode is how many volumes the scheduler may place on one node.
	// Zero reports no limit; a negative value is refused by Validate.
	MaxVolumesPerNode int64
	Logger            *slog.Logger
}

func ConfigFromEnv() Config {
	endpoint := os.Getenv("CSI_ENDPOINT")
	if endpoint == "" {
		endpoint = DefaultEndpoint
	}
	return Config{
		DriverName:             envString("NOBUS_DRIVER_NAME", DefaultDriverName),
		Version:                envString("NOBUS_DRIVER_VERSION", DefaultVersion),
		Endpoint:               endpoint,
		Mode:                   ModeAll,
		APIURL:                 os.Getenv("NOBUS_API_URL"),
		APIKey:                 os.Getenv("NOBUS_API_KEY"),
		AllowFake:              os.Getenv("NOBUS_ALLOW_FAKE") == "true",
		ProjectID:              os.Getenv("NOBUS_PROJECT_ID"),
		AvailabilityZone:       os.Getenv("NOBUS_AVAILABILITY_ZONE"),
		VolumeType:             os.Getenv("NOBUS_VOLUME_TYPE"),
		MinimumVolumeBytes:     DefaultMinimumVolumeBytes,
		VolumeGranularityBytes: DefaultVolumeGranularityBytes,
		MaxVolumesPerNode:      envVolumeLimit("NOBUS_MAX_VOLUMES_PER_NODE"),
		Logger:                 slog.New(slog.NewJSONHandler(os.Stdout, nil)),
	}
}

func (c Config) Validate() error {
	if c.DriverName == "" {
		return fmt.Errorf("driver name is required")
	}
	if c.Version == "" {
		return fmt.Errorf("driver version is required")
	}
	if c.Endpoint == "" {
		return fmt.Errorf("endpoint is required")
	}
	if c.Mode != ModeController && c.Mode != ModeNode && c.Mode != ModeAll {
		return fmt.Errorf("unsupported mode %q", c.Mode)
	}
	if c.MaxVolumesPerNode < 0 {
		return fmt.Errorf("NOBUS_MAX_VOLUMES_PER_NODE must be a positive whole number")
	}
	return nil
}

// envVolumeLimit returns 0 when the variable is unset and -1 when it is set to anything
// but a positive whole number, so that a typo stops the driver instead of removing the limit.
func envVolumeLimit(key string) int64 {
	raw := os.Getenv(key)
	if raw == "" {
		return 0
	}
	limit, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || limit < 1 {
		return -1
	}
	return limit
}

func envString(key string, fallback string) string {
	value := os.Getenv(key)
	if value != "" {
		return value
	}
	return fallback
}
