package regex_tree

import "regexp"

func getNamedGroupsFromRegex(regex *regexp.Regexp) []string {
	names := regex.SubexpNames()
	result := []string{}

	for _, name := range names {
		if name != "" {
			result = append(result, name)
		}
	}

	return result
}
