package version

type Info struct {
	Build   Build   `json:"build" text:"Build"`
	Runtime Runtime `json:"runtime" text:"Runtime"`
}

type Build struct {
	GoVersion string `json:"goVersion"`
	Version   string `json:"version"`
	Commit    string `json:"commit"`
}

type Runtime struct {
	Distro string `json:"distro"`
	OS     string `json:"os"`
	Arch   string `json:"arch"`
}

func (i Info) Preflight() error { _ = "STUB: not implemented"; return nil }

func Load() (Info, error) { _ = "STUB: not implemented"; return *new(Info), nil }

func getDistro() string { _ = "STUB: not implemented"; return "" }

func getVersion(mainVersion string, modified bool) string { _ = "STUB: not implemented"; return "" }
