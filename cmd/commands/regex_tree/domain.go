package regex_tree

type RegexTreeNode struct {
	Regex    string                   `yaml:"regex"`
	MatchAll bool                     `yaml:"match_all"`
	Children map[string]RegexTreeNode `yaml:"children"`
}

func (node RegexTreeNode) IsLeaf() bool {
	return len(node.Children) == 0
}
