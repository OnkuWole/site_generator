package version

// Version information
const (
	Version   = "1.0.0"
	BuildDate = "2024-01-15"
	GitCommit = "HEAD"
)

// GetVersion returns the version string
func GetVersion() string {
	return Version
}

// GetFullVersion returns the full version information
func GetFullVersion() string {
	return "SSG v" + Version + " (" + BuildDate + ")"
}

