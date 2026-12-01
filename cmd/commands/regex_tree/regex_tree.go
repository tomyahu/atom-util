package regex_tree

import (
	"fmt"
	"regexp"
)

func getDictManyMatches(regex *regexp.Regexp, content string) ([]map[string]string, error) {
	result := []map[string]string{}
	names := getNamedGroupsFromRegex(regex)
	if len(names) == 0 {
		return nil, fmt.Errorf("could not find named groups in regex '%s'", regex.String())
	}

	matches := regex.FindAllStringSubmatch(content, -1)

	for _, match := range matches {
		element := map[string]string{}

		for _, name := range names {
			index := regex.SubexpIndex(name)
			element[name] = match[index]
		}
		result = append(result, element)
	}

	return result, nil
}

func getDictOneMatch(regex *regexp.Regexp, content string) (map[string]string, error) {
	result := map[string]string{}
	names := getNamedGroupsFromRegex(regex)
	if len(names) == 0 {
		return nil, fmt.Errorf("could not find named groups in regex '%s'", regex.String())
	}

	match := regex.FindStringSubmatch(content)
	if len(match) == 0 {
		return result, nil
	}

	for _, name := range names {
		index := regex.SubexpIndex(name)
		result[name] = match[index]
	}

	return result, nil
}

// Gets the matches for the groups of all the times the regex matches
func getListManyMatches(regex *regexp.Regexp, content string) ([][]string, error) {
	result := [][]string{}
	names := getNamedGroupsFromRegex(regex)
	if len(names) > 0 {
		return nil, fmt.Errorf("found named groups in regex while attempting to parse unnamed groups '%s'", regex.String())
	}

	matches := regex.FindAllStringSubmatch(content, -1)

	for _, match := range matches {
		element := []string{}
		for i := 1; i < len(match); i++ {
			element = append(element, match[i])
		}

		result = append(result, element)
	}

	return result, nil
}

// Gets the matches for the groups of the first time the regex matches
func getListOneMatch(regex *regexp.Regexp, content string) ([]string, error) {
	result := []string{}
	names := getNamedGroupsFromRegex(regex)
	if len(names) > 0 {
		return nil, fmt.Errorf("found named groups in regex while attempting to parse unnamed groups '%s'", regex.String())
	}

	match := regex.FindStringSubmatch(content)
	for i := 1; i < len(match); i++ {
		result = append(result, match[i])
	}

	return result, nil
}

// Gets all the matches for a complete regex in the content
func getValueManyMatches(regex *regexp.Regexp, content string) ([]string, error) {
	if regex.NumSubexp() > 0 {
		return nil, fmt.Errorf("found sub_expressions in regex that is meant to be interpreted as value")
	}

	result := regex.FindAllString(content, -1)
	if result == nil {
		result = []string{}
	}
	return result, nil
}

// Gets the first match of a complete regex in the content
func getValueOneMatch(regex *regexp.Regexp, content string) (string, error) {
	if regex.NumSubexp() > 0 {
		return "", fmt.Errorf("found sub_expressions in regex that is meant to be interpreted as value")
	}

	result := regex.FindString(content)
	return result, nil
}

// Parses a leaf Node
func parseLeafNode(node RegexTreeNode, content string) (interface{}, error) {
	regex, err := regexp.Compile(node.Regex)
	if err != nil {
		return nil, fmt.Errorf("failed to parse regex '%s': %w", node.Regex, err)
	}

	hasNamedGroups := len(getNamedGroupsFromRegex(regex)) > 0
	hasGroups := regex.NumSubexp() > 0

	if hasNamedGroups {
		if node.MatchAll {
			return getDictManyMatches(regex, content)
		} else {
			return getDictOneMatch(regex, content)
		}
	}

	if hasGroups {
		if node.MatchAll {
			values, err := getListManyMatches(regex, content)
			if regex.NumSubexp() == 1 {
				newValues := []string{}
				for _, value := range values {
					newValues = append(newValues, value[0])
				}
				return newValues, err
			}

			return values, err
		} else {
			return getListOneMatch(regex, content)
		}
	}

	if node.MatchAll {
		return getValueManyMatches(regex, content)
	} else {
		return getValueOneMatch(regex, content)
	}
}

func parseNode(node RegexTreeNode, content string) (interface{}, error) {
	if node.IsLeaf() {
		return parseLeafNode(node, content)
	}

	regex, err := regexp.Compile(node.Regex)
	if err != nil {
		return nil, fmt.Errorf("failed to parse regex '%s': %w", node.Regex, err)
	}

	names := getNamedGroupsFromRegex(regex)
	hasNamedGroups := len(names) > 0
	if !hasNamedGroups {
		return nil, fmt.Errorf("attempted to parse a non-leaf node with no named groups '%s'", regex.String())
	}

	if !node.MatchAll {
		result := map[string]interface{}{}
		match := regex.FindStringSubmatch(content)

		for _, name := range names {
			index := regex.SubexpIndex(name)
			if index == -1 {
				fmt.Printf("could not find value for group '%s' in regex '%s'", name, regex.String())
				continue
			}

			newContent := match[index]
			child, ok := node.Children[name]
			if !ok {
				result[name] = newContent
			}

			val, err := parseNode(child, newContent)
			if err != nil {
				return nil, fmt.Errorf("could not parse node: %w", err)
			}
			result[name] = val
		}

		return result, nil

	} else {
		result := []map[string]interface{}{}

		matches := regex.FindAllStringSubmatch(content, -1)
		for _, match := range matches {
			element := map[string]interface{}{}

			for _, name := range names {
				index := regex.SubexpIndex(name)
				if index == -1 {
					fmt.Printf("internal error: could not find value for group '%s' in regex '%s'", name, regex.String())
					continue
				}

				newContent := match[index]
				child, ok := node.Children[name]
				if !ok {
					element[name] = newContent
					continue
				}

				val, err := parseNode(child, newContent)
				if err != nil {
					return nil, fmt.Errorf("could not parse node: %w", err)
				}
				element[name] = val
			}

			result = append(result, element)
		}

		return result, nil
	}

}

func Parse(nodes map[string]RegexTreeNode, content string) (map[string]interface{}, error) {
	result := map[string]interface{}{}
	for name, node := range nodes {
		val, err := parseNode(node, content)
		if err != nil {
			return nil, fmt.Errorf("failed to parse node: %w", err)
		}

		result[name] = val
	}

	return result, nil
}
