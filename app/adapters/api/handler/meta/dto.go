package meta

type BuildInfo struct {
	Version   string
	Commit    string
	BuildDate string
}

type metaDTO struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildDate string `json:"build_date"`
}
