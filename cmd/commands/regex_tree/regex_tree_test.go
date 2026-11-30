package regex_tree

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
)

type getDictManyMatchesTestStruct struct {
	id          string
	argRegex    *regexp.Regexp
	argContent  string
	expected1   []map[string]string
	expectedErr bool
	errContains string
	verify      func(t *testing.T, testCase getDictManyMatchesTestStruct, result1 []map[string]string, err error)
}

func TestGetDictManyMatches(t *testing.T) {
	defaultVerify := func(t *testing.T, testCase getDictManyMatchesTestStruct, result1 []map[string]string, err error) {
		assert.Equal(t, testCase.expected1, result1)
	}

	tests := []getDictManyMatchesTestStruct{
		// c one group
		{
			id:       "one group",
			argRegex: regexp.MustCompile(`(?P<first>[\w_\d]+) [\w_\d]+`),
			argContent: `hello goodbye
I love you`,
			expected1: []map[string]string{
				{
					"first": "hello",
				},
				{
					"first": "I",
				},
			},
		},
		// c two groups
		{
			id:       "two groups",
			argRegex: regexp.MustCompile(`(?P<first>[\w_\d]+) (?P<second>[\w_\d]+)`),
			argContent: `hello goodbye
I love you`,
			expected1: []map[string]string{
				{
					"first":  "hello",
					"second": "goodbye",
				},
				{
					"first":  "I",
					"second": "love",
				},
			},
		},
		// c no matches
		{
			id:       "no matches",
			argRegex: regexp.MustCompile(`(?P<first>potato)`),
			argContent: `hello goodbye
I love you`,
			expected1: []map[string]string{},
		},
		// c no named groups
		{
			id:       "no named groups",
			argRegex: regexp.MustCompile(`(potato)`),
			argContent: `hello goodbye
I love you`,
			expectedErr: true,
		},
		// c no groups
		{
			id:       "no groups",
			argRegex: regexp.MustCompile(`potato`),
			argContent: `hello goodbye
I love you`,
			expectedErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			res1, err := getDictManyMatches(tt.argRegex, tt.argContent)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.ErrorContains(t, err, tt.errContains)
				return
			}

			assert.NoError(t, err)
			if tt.verify != nil {
				tt.verify(t, tt, res1, err)
			} else {
				defaultVerify(t, tt, res1, err)
			}
		})
	}
}

type getDictOneMatchTestStruct struct {
	id          string
	argRegex    *regexp.Regexp
	argContent  string
	expected1   map[string]string
	expectedErr bool
	errContains string
	verify      func(t *testing.T, testCase getDictOneMatchTestStruct, result1 map[string]string, err error)
}

func TestGetDictOneMatch(t *testing.T) {
	defaultVerify := func(t *testing.T, testCase getDictOneMatchTestStruct, result1 map[string]string, err error) {
		assert.Equal(t, testCase.expected1, result1)
	}

	tests := []getDictOneMatchTestStruct{
		// c one group
		{
			id:       "one group",
			argRegex: regexp.MustCompile(`(?P<first>[\w_\d]+) [\w_\d]+`),
			argContent: `hello goodbye
I love you`,
			expected1: map[string]string{
				"first": "hello",
			},
		},
		// c two groups
		{
			id:       "two groups",
			argRegex: regexp.MustCompile(`(?P<first>[\w_\d]+) (?P<second>[\w_\d]+)`),
			argContent: `hello goodbye
I love you`,
			expected1: map[string]string{
				"first":  "hello",
				"second": "goodbye",
			},
		},
		// c no matches
		{
			id:       "no matches",
			argRegex: regexp.MustCompile(`(?P<first>potato)`),
			argContent: `hello goodbye
I love you`,
			expected1: map[string]string{},
		},
		// c no named groups
		{
			id:       "no named groups",
			argRegex: regexp.MustCompile(`(potato)`),
			argContent: `hello goodbye
I love you`,
			expectedErr: true,
		},
		// c no groups
		{
			id:       "no groups",
			argRegex: regexp.MustCompile(`potato`),
			argContent: `hello goodbye
I love you`,
			expectedErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			res1, err := getDictOneMatch(tt.argRegex, tt.argContent)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.ErrorContains(t, err, tt.errContains)
				return
			}

			assert.NoError(t, err)
			if tt.verify != nil {
				tt.verify(t, tt, res1, err)
			} else {
				defaultVerify(t, tt, res1, err)
			}
		})
	}
}

type getListManyMatchesTestStruct struct {
	id          string
	argRegex    *regexp.Regexp
	argContent  string
	expected1   [][]string
	expectedErr bool
	errContains string
	verify      func(t *testing.T, testCase getListManyMatchesTestStruct, result1 [][]string, err error)
}

func TestGetListManyMatches(t *testing.T) {
	defaultVerify := func(t *testing.T, testCase getListManyMatchesTestStruct, result1 [][]string, err error) {
		assert.Equal(t, testCase.expected1, result1)
	}

	tests := []getListManyMatchesTestStruct{}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			res1, err := getListManyMatches(tt.argRegex, tt.argContent)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.ErrorContains(t, err, tt.errContains)
				return
			}

			assert.NoError(t, err)
			if tt.verify != nil {
				tt.verify(t, tt, res1, err)
			} else {
				defaultVerify(t, tt, res1, err)
			}
		})
	}
}

type getListOneMatchTestStruct struct {
	id          string
	argRegex    *regexp.Regexp
	argContent  string
	expected1   []string
	expectedErr bool
	errContains string
	verify      func(t *testing.T, testCase getListOneMatchTestStruct, result1 []string, err error)
}

func TestGetListOneMatch(t *testing.T) {
	defaultVerify := func(t *testing.T, testCase getListOneMatchTestStruct, result1 []string, err error) {
		assert.Equal(t, testCase.expected1, result1)
	}

	tests := []getListOneMatchTestStruct{}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			res1, err := getListOneMatch(tt.argRegex, tt.argContent)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.ErrorContains(t, err, tt.errContains)
				return
			}

			assert.NoError(t, err)
			if tt.verify != nil {
				tt.verify(t, tt, res1, err)
			} else {
				defaultVerify(t, tt, res1, err)
			}
		})
	}
}

type getValueManyMatchesTestStruct struct {
	id          string
	argRegex    *regexp.Regexp
	argContent  string
	expected1   []string
	expectedErr bool
	errContains string
	verify      func(t *testing.T, testCase getValueManyMatchesTestStruct, result1 []string, err error)
}

func TestGetValueManyMatches(t *testing.T) {
	defaultVerify := func(t *testing.T, testCase getValueManyMatchesTestStruct, result1 []string, err error) {
		assert.Equal(t, testCase.expected1, result1)
	}

	tests := []getValueManyMatchesTestStruct{}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			res1, err := getValueManyMatches(tt.argRegex, tt.argContent)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.ErrorContains(t, err, tt.errContains)
				return
			}

			assert.NoError(t, err)
			if tt.verify != nil {
				tt.verify(t, tt, res1, err)
			} else {
				defaultVerify(t, tt, res1, err)
			}
		})
	}
}

type getValueOneMatchTestStruct struct {
	id          string
	argRegex    *regexp.Regexp
	argContent  string
	expected1   string
	expectedErr bool
	errContains string
	verify      func(t *testing.T, testCase getValueOneMatchTestStruct, result1 string, err error)
}

func TestGetValueOneMatch(t *testing.T) {
	defaultVerify := func(t *testing.T, testCase getValueOneMatchTestStruct, result1 string, err error) {
		assert.Equal(t, testCase.expected1, result1)
	}

	tests := []getValueOneMatchTestStruct{}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			res1, err := getValueOneMatch(tt.argRegex, tt.argContent)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.ErrorContains(t, err, tt.errContains)
				return
			}

			assert.NoError(t, err)
			if tt.verify != nil {
				tt.verify(t, tt, res1, err)
			} else {
				defaultVerify(t, tt, res1, err)
			}
		})
	}
}

type parseLeafNodeTestStruct struct {
	id          string
	argNode     RegexTreeNode
	argContent  string
	expected1   interface{}
	expectedErr bool
	errContains string
	verify      func(t *testing.T, testCase parseLeafNodeTestStruct, result1 interface{})
}

func TestParseLeafNode(t *testing.T) {
	defaultVerify := func(t *testing.T, testCase parseLeafNodeTestStruct, result1 interface{}) {
		assert.Equal(t, testCase.expected1, result1)
	}

	tests := []parseLeafNodeTestStruct{}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			res1, err := parseLeafNode(tt.argNode, tt.argContent)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.ErrorContains(t, err, tt.errContains)
				return
			}

			assert.NoError(t, err)
			if tt.verify != nil {
				tt.verify(t, tt, res1)
			} else {
				defaultVerify(t, tt, res1)
			}
		})
	}
}

type parseNodeTestStruct struct {
	id          string
	argNode     RegexTreeNode
	argContent  string
	expected1   interface{}
	expectedErr bool
	errContains string
	verify      func(t *testing.T, testCase parseNodeTestStruct, result1 interface{})
}

func TestParseNode(t *testing.T) {
	defaultVerify := func(t *testing.T, testCase parseNodeTestStruct, result1 interface{}) {
		assert.Equal(t, testCase.expected1, result1)
	}

	tests := []parseNodeTestStruct{}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			res1, err := parseNode(tt.argNode, tt.argContent)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.ErrorContains(t, err, tt.errContains)
				return
			}

			assert.NoError(t, err)
			if tt.verify != nil {
				tt.verify(t, tt, res1)
			} else {
				defaultVerify(t, tt, res1)
			}
		})
	}
}

type ParseTestStruct struct {
	id          string
	argNodes    map[string]RegexTreeNode
	argContent  string
	expected1   map[string]interface{}
	expectedErr bool
	errContains string
	verify      func(t *testing.T, testCase ParseTestStruct, result1 map[string]interface{})
}

func TestParse(t *testing.T) {
	defaultVerify := func(t *testing.T, testCase ParseTestStruct, result1 map[string]interface{}) {
		assert.Equal(t, testCase.expected1, result1)
	}

	tests := []ParseTestStruct{}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			res1, err := Parse(tt.argNodes, tt.argContent)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.ErrorContains(t, err, tt.errContains)
				return
			}

			assert.NoError(t, err)
			if tt.verify != nil {
				tt.verify(t, tt, res1)
			} else {
				defaultVerify(t, tt, res1)
			}
		})
	}
}
