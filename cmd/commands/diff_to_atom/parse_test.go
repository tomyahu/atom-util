package diff_to_atom

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type parseDiffFileTestStruct struct {
	id          string
	param1      string
	expectedErr bool
	errContains string
	verify      func(t *testing.T, res *GitDiff)
}

func TestParseDiffFile(t *testing.T) {
	tests := []parseDiffFileTestStruct{
		// c happy path
		{
			id: "happy path",
			param1: `a89ba56 (HEAD -> master) test
diff --git a/cmd/app.go b/cmd/app.go
index 67adf1c..4b017b7 100644
--- a/cmd/app.go
+++ b/cmd/app.go
@@ -7,0 +8 @@ import (
+// goodbye
@@ -16,0 +18 @@ func App() *cli.Command {
+	// hello
@@ -18,0 +21 @@ func App() *cli.Command {
+	// hello 2
diff --git a/cmd/commands/find.go b/cmd/commands/find.go
index 2975a7a..466e01a 100644
--- a/cmd/commands/find.go
+++ b/cmd/commands/find.go
@@ -12,0 +13 @@ import (
+// hello
@@ -80,0 +82 @@ var FindCommand = &cli.Command{
+			// hello 2
`,
			verify: func(t *testing.T, res *GitDiff) {
				modifiedFiles := res.ModifiedFiles
				assert.Len(t, modifiedFiles, 2)
				assert.False(t, modifiedFiles[0].IsNewFile)
				assert.False(t, modifiedFiles[1].IsNewFile)

				assert.Equal(t, "cmd/app.go", modifiedFiles[0].TargetFile)
				assert.Equal(t, "cmd/commands/find.go", modifiedFiles[1].TargetFile)
			},
		},
		// c diff with new file
		{
			id: "happy path",
			param1: `32133fb feat created migration file
diff --git a/migrations/001_my_table.yaml b/migrations/001_my_table.yaml
new file mode 100644
index 0000000..f884b19
--- /dev/null
+++ b/migrations/001_my_table.yaml
@@ -0,0 +1,9 @@
+model:
+  name: my_awesome_model
+  fields:
+    - name: myfield1
+      type: int
+    - name: myfield2
+      type: String
+    - name: myfield3
+      type: String
\ No newline at end of file
`,
			verify: func(t *testing.T, res *GitDiff) {
				modifiedFiles := res.ModifiedFiles
				assert.Len(t, modifiedFiles, 1)
				assert.True(t, modifiedFiles[0].IsNewFile)
				assert.Equal(t, "migrations/001_my_table.yaml", modifiedFiles[0].TargetFile)
			},
		},
		// c return error when block is malformed
		{
			id: "return error when block is malformed",
			param1: `a89ba56 (HEAD -> master) test
diff --git a/cmd/app.go b/cmd/app.go
index 67adf1c..4b017b7 100644
--- a/cmd/app.go
+++ b/cmd/app.go
@@ -7,0 @@ import (
+// goodbye
`,
			expectedErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			res, err := ParseDiffFile(tt.param1)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.ErrorContains(t, err, tt.errContains)
				assert.Nil(t, res)
				return
			}

			assert.NoError(t, err)
			tt.verify(t, res)
		})
	}
}

type parseFileDiffBlocksTestStruct struct {
	id            string
	param1        string
	expected_res1 []GitDiffBlock
	expected_err  bool
	errContains   string
}

func TestParseFileDiffBlocks(t *testing.T) {
	testCases := []parseFileDiffBlocksTestStruct{
		// c test many blocks
		{
			id: "test many blocks",
			param1: `@@ -7,0 +8 @@ import (
+// goodbye
@@ -16,0 +18 @@ func App() *cli.Command {
+	// hello
@@ -18,0 +21,2 @@ func App() *cli.Command {
+	// hello 2
+	// hello 2
`,
			expected_res1: []GitDiffBlock{
				{
					OldStartLine: 7,
					NewEndLine:   9,
					Body:         `// goodbye`,
				},
				{
					OldStartLine: 16,
					NewEndLine:   19,
					Body:         `	// hello`,
				},
				{
					OldStartLine: 18,
					NewEndLine:   23,
					Body: `	// hello 2
	// hello 2`,
				},
			},
		},
		// c test block with sub blocks
		{
			id: "test block with sub blocks",
			param1: `@@ -18,0 +21,5 @@ func App() *cli.Command {
+	// hello 2
 	
+	// hello 2
 	
+	// hello 2
`,
			expected_res1: []GitDiffBlock{
				{
					OldStartLine: 18,
					NewEndLine:   22,
					Body:         `	// hello 2`,
				},
				{
					OldStartLine: 19,
					NewEndLine:   24,
					Body:         `	// hello 2`,
				},
				{
					OldStartLine: 20,
					NewEndLine:   26,
					Body:         `	// hello 2`,
				},
			},
		},
		// c test big block with two sub blocks in between
		{
			id: "test big block with two sub blocks in between",
			param1: `@@ -11,9 +11,11 @@ func App() *cli.Command {
 			commands.FindCommand,
 			commands.InsertCommand,
 			commands.DiffToAtomCommand,
+			commands.MyCommandCommand,
 			// ! Register commands
 		},
 	}
+	// Adding a comment here
 
 	return commands
 }`,
			expected_res1: []GitDiffBlock{
				{
					OldStartLine: 14,
					NewEndLine:   15,
					Body:         `			commands.MyCommandCommand,`,
				},
				{
					OldStartLine: 17,
					NewEndLine:   19,
					Body:         `	// Adding a comment here`,
				},
			},
		},
		// c test new file without new line
		{
			id: "test new file without new line",
			param1: `@@ -0,0 +1,9 @@
+model:
+  name: my_awesome_model
+  fields:
+    - name: myfield1
+      type: int
+    - name: myfield2
+      type: String
+    - name: myfield3
+      type: String
\ No newline at end of file
`,
			expected_res1: []GitDiffBlock{
				{
					OldStartLine: 0,
					NewEndLine:   10,
					Body: `model:
  name: my_awesome_model
  fields:
    - name: myfield1
      type: int
    - name: myfield2
      type: String
    - name: myfield3
      type: String`,
				},
			},
		},
		// c real test case
		{
			id: "test new file without new line",
			param1: `@@ -6,15 +6,21 @@ import (
 )
 
 func App() *cli.Command {
+	// my new comment
+
 	commands := &cli.Command{
 		Commands: []*cli.Command{
 			commands.FindCommand,
 			commands.InsertCommand,
 			commands.DiffToAtomCommand,
+			// a comment also here
 			commands.RegexTreeParse,
 			// ! Register commands
 		},
 	}
+	// another comment
+
+	// a comment herer
 
 	return commands
 }
`,
			expected_res1: []GitDiffBlock{
				{
					OldStartLine: 9,
					NewEndLine:   11,
					Body:         "\t// my new comment\n",
				},
				{
					OldStartLine: 14,
					NewEndLine:   17,
					Body:         "\t\t\t// a comment also here",
				},
				{
					OldStartLine: 18,
					NewEndLine:   24,
					Body:         "\t// another comment\n\n\t// a comment herer",
				},
			},
		},
		// c return error when given empty content
		{
			id:           "return error when given empty content",
			param1:       ``,
			expected_err: true,
		},
		// c return error when invalid header
		{
			id:           "return error when invalid header",
			param1:       `something`,
			expected_err: true,
		},
		// c return error when invalid header has no after diff stats
		{
			id: "return error when invalid header has no after diff stats",
			param1: `@@ -7,0 @@ import (
+// goodbye
`,
			expected_err: true,
		},
		// c return error when invalid header has no number stats
		{
			id: "return error when invalid header has no number stats",
			param1: `@@ @@ import (
+// goodbye
`,
			expected_err: true,
		},
	}

	for _, test := range testCases {
		t.Run(test.id, func(t *testing.T) {
			res, err := parseFileDiffBlocks(test.param1)

			if test.expected_err {
				assert.Error(t, err)
				assert.ErrorContains(t, err, test.errContains)
				assert.Len(t, res, 0)
				return
			}

			assert.NoError(t, err)
			assert.Len(t, res, len(test.expected_res1))

			for i, result := range res {
				assert.Equal(t, test.expected_res1[i], result)
			}
		})
	}
}

type getRawFileDiffBlocksTestStruct struct {
	id           string
	param1       string
	expectedRes1 []string
	expectedErr  bool
	errContains  string
}

func TestRawFileDiffBlocks(t *testing.T) {
	tests := []getRawFileDiffBlocksTestStruct{
		// c 3 blocks
		{
			id: "3 blocks",
			param1: `@@ -7,0 +8 @@ import (
+// goodbye
@@ -16,0 +18 @@ func App() *cli.Command {
+	// hello
@@ -18,0 +21,2 @@ func App() *cli.Command {
+	// hello 2
+	// hello 2
`,
			expectedRes1: []string{
				`@@ -7,0 +8 @@ import (
+// goodbye`,
				`@@ -16,0 +18 @@ func App() *cli.Command {
+	// hello`,
				`@@ -18,0 +21,2 @@ func App() *cli.Command {
+	// hello 2
+	// hello 2
`,
			},
		},
		// c return error when empty
		{
			id:          "return error when empty",
			param1:      "",
			expectedErr: true,
			errContains: "attempted to parse an empty file diff block",
		},
		// c return error when parsing something other than a diff block
		{
			id:          "return error when parsing something other than a diff block",
			param1:      "something",
			expectedErr: true,
			errContains: "first line of block is not a header block line",
		},
	}

	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			res, err := getRawFileDiffBlocks(tt.param1)

			if tt.expectedErr {
				assert.Error(t, err)
				assert.ErrorContains(t, err, tt.errContains)
				assert.Len(t, res, 0)
				return
			}

			assert.NoError(t, err)
			assert.Len(t, res, len(tt.expectedRes1))

			for i, result := range res {
				assert.Equal(t, tt.expectedRes1[i], result)
			}
		})
	}
}
