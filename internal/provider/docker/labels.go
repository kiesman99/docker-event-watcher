package docker

type LabelKey string

const (
	LabelKeyPrefix   LabelKey = "prefix"
	LabelKeyTimeout  LabelKey = "timeout"
	LabelKeyUpstream LabelKey = "upstream"
)
