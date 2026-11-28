package deal

import (
	"bytes"
	"crypto/ed25519"
	"encoding/binary"

	"github.com/borgoat/farmfa/api"
)

// tocSignatureContext separates Toc signatures from anything else signed with the same key.
const tocSignatureContext = "farmfa toc signature v1"

// SignToc sets the Toc's group key and signature, with the private key the dealer generated for its group.
func SignToc(toc *api.Toc, key ed25519.PrivateKey) {
	groupKey := []byte(key.Public().(ed25519.PublicKey))
	toc.GroupKey = &groupKey
	signature := ed25519.Sign(key, tocMessage(toc))
	toc.Signature = &signature
}

// VerifyToc reports whether the Toc was signed by the dealer of the group whose public key is groupKey.
func VerifyToc(toc *api.Toc, groupKey []byte) bool {
	if len(groupKey) != ed25519.PublicKeySize || toc.GroupKey == nil || toc.Signature == nil {
		return false
	}
	return bytes.Equal(*toc.GroupKey, groupKey) && ed25519.Verify(groupKey, tocMessage(toc), *toc.Signature)
}

// tocMessage encodes every field of the Toc but its signature, unambiguously.
func tocMessage(toc *api.Toc) []byte {
	b := []byte(tocSignatureContext)
	field := func(v []byte) {
		b = binary.BigEndian.AppendUint32(b, uint32(len(v)))
		b = append(b, v...)
	}

	var note string
	if toc.Note != nil {
		note = *toc.Note
	}
	var groupKey []byte
	if toc.GroupKey != nil {
		groupKey = *toc.GroupKey
	}

	field([]byte(toc.GroupId))
	b = binary.BigEndian.AppendUint64(b, uint64(toc.GroupSize))
	b = binary.BigEndian.AppendUint64(b, uint64(toc.GroupThreshold))
	field(toc.TocId)
	field(toc.Share)
	field([]byte(note))
	field(groupKey)
	return b
}
