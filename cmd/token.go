package cmd

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// joinToken is the session's URL on the oracle with the TEK as fragment:
// the one string the applicant shares with the other players.
func joinToken(address, id, tek string) (string, error) {
	u, err := parseAddress(address)
	if err != nil {
		return "", err
	}
	u = u.JoinPath("sessions", id)
	u.Fragment = tek
	return u.String(), nil
}

// parseJoinToken splits a join token into the oracle address, the session ID and the TEK.
func parseJoinToken(token string) (address, id, tek string, err error) {
	u, err := url.Parse(token)
	if err != nil {
		return "", "", "", fmt.Errorf("invalid join token: %w", err)
	}
	i := strings.LastIndex(u.Path, "/sessions/")
	if u.Scheme == "" || u.Host == "" || i < 0 || u.Fragment == "" {
		return "", "", "", errors.New("invalid join token: expected <oracle address>/sessions/<session id>#<tek>")
	}
	id, tek = u.Path[i+len("/sessions/"):], u.Fragment
	if id == "" || strings.Contains(id, "/") {
		return "", "", "", errors.New("invalid join token: no session ID")
	}
	u.Path, u.RawPath, u.Fragment, u.RawFragment = u.Path[:i], "", "", ""
	return u.String(), id, tek, nil
}

// parseAddress parses an oracle address in a canonical form, so equal addresses compare equal.
func parseAddress(address string) (*url.URL, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, fmt.Errorf("invalid oracle address %q: %w", address, err)
	}
	if u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("invalid oracle address %q: expected e.g. https://oracle.example.com", address)
	}
	u.Host = strings.ToLower(u.Host)
	u.Path, u.RawPath = strings.TrimRight(u.Path, "/"), ""
	return u, nil
}

// sameOracle reports whether two addresses point to the same oracle.
func sameOracle(a, b string) bool {
	ua, errA := parseAddress(a)
	ub, errB := parseAddress(b)
	return errA == nil && errB == nil && ua.String() == ub.String()
}
