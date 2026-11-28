package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJoinToken(t *testing.T) {
	for _, address := range []string{"http://localhost:8080", "https://oracle.example.com/prod/"} {
		token, err := joinToken(address, "SESSION", "age1tek")
		require.NoError(t, err)

		gotAddress, id, tek, err := parseJoinToken(token)
		require.NoError(t, err)
		assert.True(t, sameOracle(address, gotAddress), "%s != %s", address, gotAddress)
		assert.Equal(t, "SESSION", id)
		assert.Equal(t, "age1tek", tek)
	}

	token, err := joinToken("https://oracle.example.com/prod", "SESSION", "age1tek")
	require.NoError(t, err)
	assert.Equal(t, "https://oracle.example.com/prod/sessions/SESSION#age1tek", token)
}

func TestParseJoinToken_invalid(t *testing.T) {
	for _, token := range []string{
		"SESSION",
		"https://oracle.example.com/sessions/SESSION",
		"https://oracle.example.com/sessions/#age1tek",
		"https://oracle.example.com/SESSION#age1tek",
		"/sessions/SESSION#age1tek",
	} {
		_, _, _, err := parseJoinToken(token)
		assert.Error(t, err, token)
	}
}

func TestSameOracle(t *testing.T) {
	assert.True(t, sameOracle("https://Oracle.example.com/", "https://oracle.example.com"))
	assert.False(t, sameOracle("https://oracle.example.com", "https://evil.example.com"))
	assert.False(t, sameOracle("https://oracle.example.com", "http://oracle.example.com"))
	assert.False(t, sameOracle("https://oracle.example.com/prod", "https://oracle.example.com"))
}
