package Config

type Config struct {
	Version       int    `yaml:"version"`
	WorkspaceRoot string `yaml:"workspace_root"`
	DefaultBranch string `yaml:"default_branch"`
}
