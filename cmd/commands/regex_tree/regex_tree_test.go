package regex_tree

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.yaml.in/yaml/v3"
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

	tests := []getListManyMatchesTestStruct{
		// c one group, one match
		{
			id:         "one group, one match",
			argRegex:   regexp.MustCompile(`([\w\d_]+) pesos`),
			argContent: `wena besos, hola pesos`,
			expected1: [][]string{
				{"hola"},
			},
		},
		// c two groups, one match
		{
			id:         "two groups, one match",
			argRegex:   regexp.MustCompile(`([\w\d_]+) (pesos)`),
			argContent: `wena besos, hola pesos`,
			expected1: [][]string{
				{"hola", "pesos"},
			},
		},
		// c one group, two matches
		{
			id:         "one group, two matches",
			argRegex:   regexp.MustCompile(`([\w\d_]+) pesos`),
			argContent: `wena pesos, hola pesos`,
			expected1: [][]string{
				{"wena"},
				{"hola"},
			},
		},
		// c two groups, two matches
		{
			id:         "two groups, two matches",
			argRegex:   regexp.MustCompile(`([\w\d_]+) (pesos)`),
			argContent: `wena pesos, hola pesos`,
			expected1: [][]string{
				{"wena", "pesos"},
				{"hola", "pesos"},
			},
		},
		// c no matches
		{
			id:         "no matches",
			argRegex:   regexp.MustCompile(`([\w\d_]+) (pesos)`),
			argContent: `wena besos, hola besos`,
			expected1:  [][]string{},
		},
		// c error on named groups
		{
			id:          "error on named groups",
			argRegex:    regexp.MustCompile(`(?P<hello>[\w\d_]+) (pesos)`),
			argContent:  `wena besos, hola besos`,
			expectedErr: true,
		},
	}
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

	tests := []getListOneMatchTestStruct{
		// c match one group
		{
			id:         "match one group",
			argRegex:   regexp.MustCompile(`([\w\d_]+) pesos`),
			argContent: `wena pesos, hola pesos`,
			expected1:  []string{"wena"},
		},
		// c match two groups
		{
			id:         "match two groups",
			argRegex:   regexp.MustCompile(`([\w\d_]+) (pesos)`),
			argContent: `wena pesos, hola pesos`,
			expected1:  []string{"wena", "pesos"},
		},
		// c no matches
		{
			id:         "no matches",
			argRegex:   regexp.MustCompile(`([\w\d_]+) (pesos)`),
			argContent: `wena besos, hola besos`,
			expected1:  []string{},
		},
		// c error on named groups
		{
			id:          "error on named groups",
			argRegex:    regexp.MustCompile(`(?P<hello>[\w\d_]+) (pesos)`),
			argContent:  `wena besos, hola besos`,
			expectedErr: true,
		},
	}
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

	tests := []getValueManyMatchesTestStruct{
		// c many matches
		{
			id:         "many matches",
			argRegex:   regexp.MustCompile(`[\w\d_]+`),
			argContent: `hola chao hello goodbye`,
			expected1:  []string{"hola", "chao", "hello", "goodbye"},
		},
		// c one match
		{
			id:         "one match",
			argRegex:   regexp.MustCompile(`[\w\d_]+`),
			argContent: `hola ???`,
			expected1:  []string{"hola"},
		},
		// c one match, not at start
		{
			id:         "one match, not at start",
			argRegex:   regexp.MustCompile(`[\w\d_]+`),
			argContent: `?.ola`,
			expected1:  []string{"ola"},
		},
		// c no matches
		{
			id:         "no matches",
			argRegex:   regexp.MustCompile(`[\w\d_]+`),
			argContent: `?.`,
			expected1:  []string{},
		},
		// c error on groups
		{
			id:          "error on groups",
			argRegex:    regexp.MustCompile(`([\w\d_]+)`),
			argContent:  `?.`,
			expectedErr: true,
		},
		// c error on named groups
		{
			id:          "error on named groups",
			argRegex:    regexp.MustCompile(`(?P<a_group>[\w\d_]+)`),
			argContent:  `?.`,
			expectedErr: true,
		},
	}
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
	defaultVerify := func(t *testing.T, testCase getValueOneMatchTestStruct, result1 string) {
		assert.Equal(t, testCase.expected1, result1)
	}

	tests := []getValueOneMatchTestStruct{
		// c one match
		{
			id:         "one match",
			argRegex:   regexp.MustCompile(`[\w\d_]+`),
			argContent: `hola chao hello goodbye`,
			expected1:  "hola",
		},
		// c one match, not at start
		{
			id:         "one match, not at start",
			argRegex:   regexp.MustCompile(`[\w\d_]+`),
			argContent: `?.ola chao hello goodbye`,
			expected1:  "ola",
		},
		// c no matches
		{
			id:         "no matches",
			argRegex:   regexp.MustCompile(`[\w\d_]+`),
			argContent: `?.`,
			expected1:  "",
		},
		// c error on groups
		{
			id:          "error on groups",
			argRegex:    regexp.MustCompile(`([\w\d_]+)`),
			argContent:  `?.`,
			expectedErr: true,
		},
		// c error on named groups
		{
			id:          "error on named groups",
			argRegex:    regexp.MustCompile(`(?P<a_group>[\w\d_]+)`),
			argContent:  `?.`,
			expectedErr: true,
		},
	}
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
				defaultVerify(t, tt, res1)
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

	tests := []ParseTestStruct{
		{
			id: "example1",
			argNodes: map[string]RegexTreeNode{
				"functions": {
					Regex:    `func (?P<name>[\w\d_]+)\((?P<arguments>.*)\)\s+\(?(?P<return_values>[\w\d\.\[\]\*,\s]+)\)?\s*{`,
					MatchAll: true,
					Children: map[string]RegexTreeNode{
						"arguments": {
							Regex:    `(?P<name>[\w\d_]+) +(?P<type>[\w\d\[\]\.\*_]+)`,
							MatchAll: true,
						},
						"return_values": {
							Regex:    `(?P<type>[\w\d\[\]\.\*_]+)`,
							MatchAll: true,
						},
					},
				},
			},
			argContent: `package parse

import (
	"fmt"
	"regexp"
	"strings"
)

func ParseFunctionGo(content string) ([]Function, error) {
	// ...
}

func parseArgumentsGo(content string) ([]Argument, error) {
	// ...
}

func parseReturnValuesGo(content string) ([]ReturnValue, error) {
	// ...
}`,
			verify: func(t *testing.T, testCase ParseTestStruct, result1 map[string]interface{}) {
				out, err := yaml.Marshal(&result1)
				assert.NoError(t, err)
				assert.Equal(
					t,
					`functions:
    - arguments:
        - name: content
          type: string
      name: ParseFunctionGo
      return_values:
        - type: '[]Function'
        - type: error
    - arguments:
        - name: content
          type: string
      name: parseArgumentsGo
      return_values:
        - type: '[]Argument'
        - type: error
    - arguments:
        - name: content
          type: string
      name: parseReturnValuesGo
      return_values:
        - type: '[]ReturnValue'
        - type: error
`,
					string(out),
				)
			},
		},
		{
			id: "example2",
			argNodes: map[string]RegexTreeNode{
				"imports": {
					Regex:    `(?:import '(.*?)')`,
					MatchAll: true,
				},
			},
			argContent: `import 'package:copy_paste_notes/consts.dart';
import 'package:copy_paste_notes/domain/entities.dart';
import 'package:flutter/material.dart';`,
			verify: func(t *testing.T, testCase ParseTestStruct, result1 map[string]interface{}) {
				out, err := yaml.Marshal(&result1)
				assert.NoError(t, err)
				assert.Equal(
					t,
					`imports:
    - package:copy_paste_notes/consts.dart
    - package:copy_paste_notes/domain/entities.dart
    - package:flutter/material.dart
`,
					string(out),
				)
			},
		},
	}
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
