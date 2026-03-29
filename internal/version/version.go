package version

import "fmt"

var (
	Version = "dev"
	Commit  = "unknown"
)

func String() string {
	if Commit == "" || Commit == "unknown" {
		return Version
	}

	return fmt.Sprintf("%s (%s)", Version, Commit)
}

func UserAgent() string {
	return fmt.Sprintf("agentid-cli/%s", Version)
}

