package session

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"filippo.io/age"
	"filippo.io/age/armor"
	"github.com/borgoat/farmfa/api"
	"github.com/borgoat/farmfa/deal"
	"github.com/borgoat/farmfa/shamir"
	"github.com/pquerna/otp/totp"
)

// SessionTimeout is how long a session accepts Tocs and generates TOTPs, unless its ttl ends it sooner.
const SessionTimeout = time.Hour

// defaultTTL mirrors the default of NewSession.ttl in the OpenAPI spec.
const defaultTTL = 60

// totpPeriod is the validity of a TOTP, the default of github.com/pquerna/otp/totp.
const totpPeriod = 30

var ErrSessionExpired = errors.New("the session has expired")

var ErrInvalidTocSignature = errors.New("the Toc is not signed with its group key")

type Oracle struct {
	store Store
	now   func() time.Time
}

func NewOracle(store Store) *Oracle {
	return &Oracle{store: store, now: time.Now}
}

func (o *Oracle) CreateSession(ctx context.Context, req *api.NewSession) (*api.SessionCredentials, error) {
	var resp api.SessionCredentials

	tocZero := &req.TocZero
	// Toc zero sets the session's group key: only an absent key means a Toc dealt before signatures.
	if tocZero.GroupKey != nil && !deal.VerifyToc(tocZero, *tocZero.GroupKey) {
		return nil, ErrInvalidTocSignature
	}

	ttl := defaultTTL
	if req.Ttl != nil {
		ttl = *req.Ttl
	}
	now := o.now()

	session := &api.Session{
		Id:            rand.Text(),
		CreatedAt:     now,
		ExpiresAt:     now.Add(SessionTimeout),
		Ttl:           ttl,
		Complete:      false,
		TocGroupId:    tocZero.GroupId,
		TocGroupKey:   tocZero.GroupKey,
		TocsInGroup:   tocZero.GroupSize,
		TocsThreshold: tocZero.GroupThreshold,
		TocsProvided:  1,
	}
	resp.Id = session.Id
	resp.CreatedAt = session.CreatedAt
	resp.ExpiresAt = session.ExpiresAt
	resp.Ttl = session.Ttl
	resp.Complete = session.Complete
	resp.TocGroupId = session.TocGroupId
	resp.TocGroupKey = session.TocGroupKey
	resp.TocsInGroup = session.TocsInGroup
	resp.TocsThreshold = session.TocsThreshold
	resp.TocsProvided = session.TocsProvided

	// A TEK is generated and used to encrypt Toc zero
	tek, err := age.GenerateX25519Identity()
	if err != nil {
		return nil, fmt.Errorf("failed to generate tek: %w", err)
	}
	// The session public key is returned as Tek
	resp.Tek = tek.Recipient().String()

	// the TEK private key is kept in encrypted form (encrypted by KEK)
	encTek, kek := encryptedTek(tek)

	// KEK is then returned to the applicant, which will provide it again when generating the TOTP
	resp.Kek = kek

	// Toc zero needs to be encrypted like the others and then stored in the current session
	encTocZero, err := encryptToc(tek.Recipient(), tocZero)
	if err != nil {
		return nil, fmt.Errorf("failed to encrypt toc zero: %w", err)
	}

	err = o.store.CreateSession(ctx, session, encTek, encTocZero)
	if err != nil {
		return nil, fmt.Errorf("failed to persist new session: %w", err)
	}

	return &resp, nil
}

// encryptedTek is used to encrypt the Toc encryption key (private key), with a key encryption key (one-time pad)
func encryptedTek(identity *age.X25519Identity) (encryptedTek, kek []byte) {
	tek := []byte(identity.String())
	kek = make([]byte, len(tek))
	rand.Read(kek) // never fails since Go 1.24

	encryptedTek = make([]byte, len(tek))
	for i := range kek {
		encryptedTek[i] = tek[i] ^ kek[i]
	}

	return encryptedTek, kek
}

// encryptToc is used just for tocZero that needs to be stored encrypted in memory
func encryptToc(id age.Recipient, toc *api.Toc) (string, error) {
	var out bytes.Buffer

	armOut := armor.NewWriter(&out)
	ageOut, err := age.Encrypt(armOut, id)
	if err != nil {
		return "", fmt.Errorf("failed to create encrypted buffer: %w", err)
	}

	jEnc := json.NewEncoder(ageOut)
	err = jEnc.Encode(toc)
	if err != nil {
		return "", fmt.Errorf("failed to encode as JSON: %w", err)
	}

	err = ageOut.Close()
	if err != nil {
		return "", fmt.Errorf("failed to flush buffer: %w", err)
	}

	err = armOut.Close()
	if err != nil {
		return "", fmt.Errorf("failed to close armored buffer: %w", err)
	}

	return out.String(), nil
}

func (o *Oracle) GetSession(ctx context.Context, id string) (*api.Session, error) {
	return o.activeSession(ctx, id)
}

// activeSession returns the session, or ErrSessionExpired once it is past its expiry.
func (o *Oracle) activeSession(ctx context.Context, id string) (*api.Session, error) {
	session, err := o.store.GetSession(ctx, id)
	if err != nil {
		return nil, err
	}
	if !o.now().Before(session.ExpiresAt) {
		return nil, ErrSessionExpired
	}
	session.Complete = session.TocsProvided >= session.TocsThreshold
	return session, nil
}

var ErrEmptyToc = errors.New("the provided Toc is empty")
var ErrTocIsNotEncrypted = errors.New("the provided Toc is not a valid age armored string")

func (o *Oracle) AddToc(ctx context.Context, id string, encryptedToc string) error {
	if encryptedToc == "" {
		return ErrEmptyToc
	}

	if !isValidAgeArmoredString(encryptedToc) {
		return ErrTocIsNotEncrypted
	}

	session, err := o.activeSession(ctx, id)
	if err != nil {
		return err
	}

	err = o.store.AddEncryptedToc(ctx, id, encryptedToc, session.ExpiresAt)
	if err != nil {
		return fmt.Errorf("failed to persist toc: %w", err)
	}

	return nil
}

func isValidAgeArmoredString(armored string) bool {
	r := strings.NewReader(armored)
	ar := armor.NewReader(r)
	w, err := io.Copy(io.Discard, ar)

	if err != nil {
		return false
	}

	if w == 0 {
		return false
	}

	return true
}

var ErrNotEnoughTocs = errors.New("the provided Tocs are less than the threshold")

func (o *Oracle) GenerateTOTP(ctx context.Context, id string, key *api.SessionKeyEncryptionKey) (*api.TOTPCode, error) {

	session, err := o.activeSession(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve session: %w", err)
	}

	encryptedTocs, err := o.store.GetEncryptedTocs(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve encrypted Tocs: %w", err)
	}

	if len(encryptedTocs) < session.TocsThreshold {
		return nil, ErrNotEnoughTocs
	}

	encTEK, err := o.store.GetTEK(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve encrypted TEK: %w", err)
	}
	tek, err := decryptTek(key, encTEK)
	if err != nil {
		return nil, err
	}

	// Anyone holding the session ID and the public TEK can submit Tocs, so keep only the Tocs that decrypt,
	// belong to this session's group, are signed by its dealer, and carry a new Shamir x-coordinate
	// (the share's last byte). Ciphertexts can't be compared for this: age encryption is randomised.
	var shares [][]byte
	seen := map[byte]bool{}
	for _, encToc := range encryptedTocs {
		toc, err := decryptToc(tek, encToc)
		if err != nil || toc.GroupId != session.TocGroupId || len(toc.Share) == 0 {
			continue
		}
		// Before the x-coordinate check, or a forged share could take the place of a genuine one.
		if session.TocGroupKey != nil && !deal.VerifyToc(toc, *session.TocGroupKey) {
			continue
		}
		x := toc.Share[len(toc.Share)-1]
		if seen[x] {
			continue
		}
		seen[x] = true
		shares = append(shares, toc.Share)
	}
	if len(shares) < session.TocsThreshold {
		return nil, ErrNotEnoughTocs
	}

	totpSecret, err := shamir.Combine(shares)
	if err != nil {
		return nil, fmt.Errorf("failed to reconstruct TOTP secret: %w", err)
	}

	now := o.now()
	otp, err := totp.GenerateCode(string(totpSecret), now)
	if err != nil {
		return nil, fmt.Errorf("failed to generate TOTP: %w", err)
	}

	// The first TOTP starts the ttl countdown; later TOTPs never extend it.
	if end := now.Add(time.Duration(session.Ttl) * time.Second); end.Before(session.ExpiresAt) {
		if err := o.store.UpdateExpiresAt(ctx, id, end); err != nil {
			return nil, fmt.Errorf("failed to update session expiry: %w", err)
		}
		session.ExpiresAt = end
	}

	return &api.TOTPCode{
		Totp:             otp,
		TotpExpiresAt:    time.Unix((now.Unix()/totpPeriod+1)*totpPeriod, 0),
		SessionExpiresAt: session.ExpiresAt,
	}, nil
}

var ErrInvalidKek = errors.New("the provided kek cannot decrypt the session's TEK")

func decryptTek(kek *api.SessionKeyEncryptionKey, encryptedTek []byte) (age.Identity, error) {
	tekLen := len(encryptedTek)
	if len(kek.Kek) != tekLen {
		return nil, ErrInvalidKek
	}

	decryptedTek := make([]byte, tekLen)
	for i := 0; i < tekLen; i++ {
		decryptedTek[i] = kek.Kek[i] ^ encryptedTek[i]
	}

	id, err := age.ParseX25519Identity(string(decryptedTek))
	if err != nil {
		return nil, ErrInvalidKek
	}

	return id, nil
}

func decryptToc(identity age.Identity, encryptedToc string) (*api.Toc, error) {
	sr := strings.NewReader(encryptedToc)
	ar := armor.NewReader(sr)
	r, err := age.Decrypt(ar, identity)
	if err != nil {
		return nil, fmt.Errorf("failed to create decryptor: %w", err)
	}

	jDec := json.NewDecoder(r)

	var toc api.Toc
	err = jDec.Decode(&toc)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt: %w", err)
	}

	return &toc, nil
}
