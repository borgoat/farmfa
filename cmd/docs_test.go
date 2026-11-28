package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestDocs checks that every farmfa command in the docs still parses: the command exists,
// its flags exist, and it gets as many arguments as it takes. It doesn't run them, since
// sessions take several players: media/*.tape records them running.
//
// Rules for docs authors:
//   - Commands are the lines starting with "$ " in ```console fences, indented or not.
//     The other lines of the fence are output.
//   - A trailing backslash continues the command on the next line.
//   - Pipes, ";", "&" and redirections split a line into commands, and only those
//     starting with farmfa are checked.
//   - A <placeholder> is checked as an argument, like the value it stands for.
func TestDocs(t *testing.T) {
	pages, err := filepath.Glob("../docs/*.md")
	require.NoError(t, err)
	more, err := filepath.Glob("../docs/*/*.md")
	require.NoError(t, err)
	pages = append(append(pages, more...), "../README.md")

	checked := 0
	for _, page := range pages {
		for _, line := range docCommands(t, page) {
			for _, args := range farmfaCommands(line) {
				checked++
				assert.NoError(t, parseCommand(args), "%s: %s", page, line)
			}
		}
	}
	assert.Greater(t, checked, 20, "the docs should have farmfa commands")
}

func parseCommand(args []string) error {
	c, rest, err := rootCmd().Find(args)
	if err != nil {
		return err
	}
	if !c.Runnable() {
		return fmt.Errorf("%q is not a command", c.CommandPath())
	}
	if err := c.ParseFlags(rest); err != nil {
		return err
	}
	return c.ValidateArgs(c.Flags().Args())
}

// docCommands returns the commands in the console fences of a Markdown page.
func docCommands(t *testing.T, page string) []string {
	f, err := os.Open(page)
	require.NoError(t, err)
	defer func() { _ = f.Close() }()

	var commands []string
	inConsole, inFence, continued := false, false, false
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		switch {
		case strings.HasPrefix(line, "```"):
			inFence = !inFence
			inConsole = inFence && line == "```console"
		case !inConsole:
		case continued:
			commands[len(commands)-1] += " " + strings.TrimSuffix(line, `\`)
			continued = strings.HasSuffix(line, `\`)
		case strings.HasPrefix(line, "$ "):
			commands = append(commands, strings.TrimSuffix(line[2:], `\`))
			continued = strings.HasSuffix(line, `\`)
		}
	}
	require.NoError(t, s.Err())
	return commands
}

// farmfaCommands splits a shell line into words, honouring quotes, and returns the arguments
// of each farmfa command in it.
func farmfaCommands(line string) [][]string {
	var (
		commands [][]string
		words    []string
		word     strings.Builder
		inWord   bool
		quote    rune
		redirect bool
	)
	endWord := func() {
		if inWord && !redirect {
			words = append(words, word.String())
		}
		if inWord {
			redirect = false
		}
		word.Reset()
		inWord = false
	}
	endCommand := func() {
		endWord()
		if len(words) > 0 && words[0] == "farmfa" {
			commands = append(commands, words[1:])
		}
		words = nil
	}
	runes := []rune(line)
	for i, r := range runes {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
			word.WriteRune(r)
		case r == '"' || r == '\'':
			quote, inWord = r, true
		case r == ' ' || r == '\t':
			endWord()
		case r == '|' || r == ';' || r == '&':
			endCommand()
		case r == '<' && placeholder.MatchString(string(runes[i:])):
			word.WriteRune(r)
			inWord = true
		case r == '>' && word.Len() > 0 && strings.HasPrefix(word.String(), "<"):
			word.WriteRune(r)
		case r == '>' || r == '<':
			endWord()
			redirect = true
		default:
			word.WriteRune(r)
			inWord = true
		}
	}
	endCommand()
	return commands
}

// placeholder matches a <placeholder> at the start of a string, which isn't a redirection.
var placeholder = regexp.MustCompile(`^<[\w-]+>`)

func TestFarmfaCommands(t *testing.T) {
	assert.Equal(t, [][]string{{"session", "join", "<token>", "-i", "bob"}},
		farmfaCommands(`jq -r .bob tocs.json | farmfa session join <token> -i bob`))
	assert.Equal(t, [][]string{{"dealer", "-p", "alice=$(cat alice.pub)", "-c", "AWS root"}},
		farmfaCommands(`farmfa dealer -p "alice=$(cat alice.pub)" -c 'AWS root' > tocs.json`))
	assert.Equal(t, [][]string{{"server"}}, farmfaCommands(`farmfa server &`))
	assert.Equal(t, [][]string{{"session", "start", "tocs.json"}}, farmfaCommands(`farmfa session start tocs.json > session.json < /dev/null`))
	assert.Error(t, parseCommand([]string{"session", "join"}))
	assert.Error(t, parseCommand([]string{"session", "start", "--nope"}))
	assert.Error(t, parseCommand([]string{"sesion", "start"}))
	assert.Error(t, parseCommand([]string{"session"}))
	assert.NoError(t, parseCommand([]string{"session", "join", "<token>", "tocs.json"}))
}
