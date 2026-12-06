// Package buildinfo exposes immutable build metadata so deployment and
// acceptance evidence can be aligned with the exact artifact under test.
// Values are overridable with -ldflags at image build time and with
// PDM_BUILD_* env vars at runtime (config.Load).
package buildinfo

const (
	Service = "pdm-backend"
	Version = "0.3.0-p2"
	Phase   = "P2"
	Commit  = "unknown"
	BuiltAt = "1970-01-01T00:00:00Z"
	// ImageDigest is the container image digest recorded by deploy.sh. The
	// local zero value is replaced by PDM_IMAGE_DIGEST and is never presented
	// as a registry-verified digest.
	ImageDigest = "sha256:0000000000000000000000000000000000000000000000000000000000000000"
)
