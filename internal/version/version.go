package version

var (
	Version   = "dev"
	GitCommit = "none"
	BuildDate = "unknown"
)

func Get() string {
	return Version
}

func GetFull() string {
	return Version + " (" + GitCommit + ") built on " + BuildDate
}
