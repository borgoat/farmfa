package deal_test

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"testing"

	"filippo.io/age"
	"filippo.io/age/armor"
	"github.com/borgoat/farmfa/api"
	"github.com/borgoat/farmfa/deal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const ValidTOTPSecret = "HXDMVJECJJWSRB3HWIZR4IFUGFTMXBOZ"
const InvalidTOTPSecret = "Ceci n'est pas un TOTP secret"

const playersNum = 20

type playerIdentities struct {
	pl *deal.Player
	id age.Identity
}

var samplePlayerIdentities = func() map[string]*playerIdentities {
	players := make(map[string]*playerIdentities, playersNum)
	for i := 0; i < playersNum; i++ {
		addr := fmt.Sprintf("%s@example.com", rand.Text())
		id, _ := age.GenerateX25519Identity()
		p, _ := deal.NewPlayer(addr, deal.EncryptWithAge(id.Recipient()))
		players[addr] = &playerIdentities{
			pl: p,
			id: id,
		}
	}
	return players
}()

var samplePlayers = func() []*deal.Player {
	players := make([]*deal.Player, len(samplePlayerIdentities))
	i := 0
	for _, identities := range samplePlayerIdentities {
		players[i] = identities.pl
		i++
	}
	return players
}()

func TestCreateTocs_basic(t *testing.T) {
	playerTocs, err := deal.CreateTocs("test_basic", ValidTOTPSecret, samplePlayers, playersNum/2)
	assert.NoError(t, err)
	assert.Len(t, playerTocs, playersNum)

	for i, toc := range playerTocs {
		plid := samplePlayerIdentities[i]

		r := strings.NewReader(toc)
		armorR := armor.NewReader(r)
		decrypter, err := age.Decrypt(armorR, plid.id)
		assert.NoError(t, err)

		w, err := io.Copy(io.Discard, decrypter)
		assert.NoError(t, err)
		assert.Greater(t, w, int64(0), "encrypted toc is", toc)
	}
}

func TestCreateTocs_lowThreshold(t *testing.T) {
	_, err := deal.CreateTocs("test_low_threshold", ValidTOTPSecret, samplePlayers, 1)
	assert.ErrorIs(t, err, deal.ErrLowThreshold)
}

func TestCreateTocs_highThreshold(t *testing.T) {
	_, err := deal.CreateTocs("test_high_threshold", ValidTOTPSecret, samplePlayers, playersNum*2)
	assert.ErrorIs(t, err, deal.ErrHighThreshold)
}

func TestCreateTocs_invalidSecret(t *testing.T) {
	_, err := deal.CreateTocs("test_invalid_secret", InvalidTOTPSecret, samplePlayers, 3)
	assert.ErrorIs(t, err, deal.ErrInvalidTOTPSecret)
}

func TestCreateTocs_signed(t *testing.T) {
	playerTocs, err := deal.CreateTocs("test_signed", ValidTOTPSecret, samplePlayers, 3)
	require.NoError(t, err)

	var groupKey []byte
	for addr, enc := range playerTocs {
		r, err := age.Decrypt(armor.NewReader(strings.NewReader(enc)), samplePlayerIdentities[addr].id)
		require.NoError(t, err)
		var toc api.Toc
		require.NoError(t, json.NewDecoder(r).Decode(&toc))

		require.NotNil(t, toc.GroupKey)
		if groupKey == nil {
			groupKey = *toc.GroupKey
		}
		assert.Equal(t, groupKey, *toc.GroupKey, "all Tocs of a deal share one group key")
		assert.True(t, deal.VerifyToc(&toc, groupKey))

		tampered := toc
		tampered.Share = bytes.Clone(toc.Share)
		tampered.Share[0] ^= 1
		assert.False(t, deal.VerifyToc(&tampered, groupKey), "tampered share")

		tampered = toc
		tampered.GroupThreshold = 2
		assert.False(t, deal.VerifyToc(&tampered, groupKey), "tampered threshold")

		tampered = toc
		otherKey := bytes.Clone(groupKey)
		otherKey[0] ^= 1
		tampered.GroupKey = &otherKey
		assert.False(t, deal.VerifyToc(&tampered, otherKey), "tampered group key")

		assert.False(t, deal.VerifyToc(&toc, nil), "no group key to verify against")
	}
}
