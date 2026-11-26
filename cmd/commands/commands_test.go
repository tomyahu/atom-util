package commands

import (
	"testing"

	"example.com/atom-util/cmd/mocks"
	"github.com/stretchr/testify/assert"
)

type insertTextAtFileLineTestStruct struct {
	id                  string
	argText             string
	argFile             *mocks.StringReadWriter
	argLine             int
	argInsertBeforeLine bool
	expectedErr         bool
	errContains         string
	verify              func(t *testing.T, testCase insertTextAtFileLineTestStruct, err error)
}

func TestInsertTextAtFileLine(t *testing.T) {
	defaultVerify := func(t *testing.T, testCase insertTextAtFileLineTestStruct, err error) {
	}

	tests := []insertTextAtFileLineTestStruct{
		// c happy path
		{
			id:                  "happy path",
			argText:             "hello2",
			argFile:             mocks.NewStringReadWriter("hello\ngoodbye"),
			argLine:             1,
			argInsertBeforeLine: false,
			verify: func(t *testing.T, testCase insertTextAtFileLineTestStruct, err error) {
				assert.Equal(t, "hello\nhello2\ngoodbye", testCase.argFile.Data)
			},
		},
		// c happy path insert before line
		{
			id:                  "happy path insert before line",
			argText:             "hello2",
			argFile:             mocks.NewStringReadWriter("hello\ngoodbye"),
			argLine:             1,
			argInsertBeforeLine: true,
			verify: func(t *testing.T, testCase insertTextAtFileLineTestStruct, err error) {
				assert.Equal(t, "hello2\nhello\ngoodbye", testCase.argFile.Data)
			},
		},
		// c append at last line
		{
			id:                  "append at last line",
			argText:             "hello2",
			argFile:             mocks.NewStringReadWriter("hello\ngoodbye"),
			argLine:             0,
			argInsertBeforeLine: false,
			verify: func(t *testing.T, testCase insertTextAtFileLineTestStruct, err error) {
				assert.Equal(t, "hello\ngoodbye\nhello2", testCase.argFile.Data)
			},
		},
		// c prepend to last line
		{
			id:                  "prepend to last line",
			argText:             "hello2",
			argFile:             mocks.NewStringReadWriter("hello\ngoodbye"),
			argLine:             0,
			argInsertBeforeLine: true,
			verify: func(t *testing.T, testCase insertTextAtFileLineTestStruct, err error) {
				assert.Equal(t, "hello\nhello2\ngoodbye", testCase.argFile.Data)
			},
		},
		// c fail on read
		{
			id:                  "fail on read",
			argText:             "hello2",
			argFile:             mocks.NewStringReadWriterFail("hello\ngoodbye", true, false),
			argLine:             0,
			argInsertBeforeLine: true,
			expectedErr:         true,
		},
		// c fail on write
		{
			id:                  "fail on write",
			argText:             "hello2",
			argFile:             mocks.NewStringReadWriterFail("hello\ngoodbye", false, true),
			argLine:             0,
			argInsertBeforeLine: true,
			expectedErr:         true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			err := insertTextAtFileLine(tt.argText, tt.argFile, tt.argLine, tt.argInsertBeforeLine)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.ErrorContains(t, err, tt.errContains)
				return
			}

			assert.NoError(t, err)
			if tt.verify != nil {
				tt.verify(t, tt, err)
			} else {
				defaultVerify(t, tt, err)
			}
		})
	}
}

type getLineContentTestStruct struct {
	id          string
	argData     string
	argLine     int
	expected1   string
	expectedErr bool
	errContains string
	verify      func(t *testing.T, testCase getLineContentTestStruct, result1 string, err error)
}

func TestGetLineContent(t *testing.T) {
	defaultVerify := func(t *testing.T, testCase getLineContentTestStruct, result1 string, err error) {
		assert.Equal(t, testCase.expected1, result1)
	}

	tests := []getLineContentTestStruct{
		// c happy path
		{
			id: "happy path",
			argData: `1
2
3
4`,
			argLine:   2,
			expected1: "2",
		},
		// c first line
		{
			id: "first line",
			argData: `1
2
3
4`,
			argLine:   1,
			expected1: "1",
		},
		// c last line
		{
			id: "last line",
			argData: `1
2
3
4`,
			argLine:   4,
			expected1: "4",
		},
		// c empty content
		{
			id:        "empty content",
			argData:   "",
			argLine:   1,
			expected1: "",
		},
		// c non existent line 0
		{
			id:          "non existent line 0",
			argData:     "hello",
			argLine:     0,
			expectedErr: true,
		},
		// c non existent line 2
		{
			id:          "non existent line 2",
			argData:     "hello",
			argLine:     2,
			expectedErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			res1, err := getLineContent(tt.argData, tt.argLine)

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

type getCommentByExtensionTestStruct struct {
	id           string
	argExtension string
	expected1    string

	verify func(t *testing.T, testCase getCommentByExtensionTestStruct, result1 string)
}

func TestGetCommentByExtension(t *testing.T) {
	defaultVerify := func(t *testing.T, testCase getCommentByExtensionTestStruct, result1 string) {
		assert.Equal(t, testCase.expected1, result1)
	}

	tests := []getCommentByExtensionTestStruct{
		// c case python
		{
			id:           "case python",
			argExtension: "py",
			expected1:    "#",
		},
		// c case lua
		{
			id:           "case lua",
			argExtension: "lua",
			expected1:    "--",
		},
		// c case c
		{
			id:           "case c",
			argExtension: "c",
			expected1:    "//",
		},
		// c case c#
		{
			id:           "case c#",
			argExtension: "c#",
			expected1:    "//",
		},
		// c case c++
		{
			id:           "case c++",
			argExtension: "c++",
			expected1:    "//",
		},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			res1 := getCommentByExtension(tt.argExtension)

			if tt.verify != nil {
				tt.verify(t, tt, res1)
			} else {
				defaultVerify(t, tt, res1)
			}
		})
	}
}
