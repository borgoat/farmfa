# Glossary

Applicant
:   The player who starts a session, to get a one-time password. See [Get a one-time password](../guides/get-a-code.md).

Constituent
:   A player who joins a session with their Toc, to approve the applicant. See [Approve a login](../guides/approve.md).

Deal
:   Splitting a secret into Tocs, and sharing them with players. See [Split a TOTP secret](../guides/deal.md).

Dealer
:   Whoever deals the Tocs of a secret.

Group
:   The Tocs dealt from one secret. A group has a size, the number of Tocs, and a threshold, the number of Tocs
    that rebuild the secret.

Join token
:   What the applicant shares for the others to join a session: the session's URL on the oracle, with its TEK.

KEK
:   Key encryption key: the key the applicant gets when starting a session. The oracle needs it to decrypt the
    TEK's private key, and so the Tocs.

Oracle
:   The server that holds sessions, rebuilds secrets from Tocs, and generates one-time passwords. It's the
    _prover_ of RFC 6238. See [Run the oracle](../guides/oracle.md).

Player
:   Whoever received a Toc from a dealer.

Secret
:   The key a TOTP is generated from, shown as a QR code or a string when setting up MFA.

Session
:   An applicant's request for a one-time password, which constituents approve with their Tocs.

TEK
:   Toc encryption key: the public key constituents encrypt their Tocs with, for one session.

Toc
:   One of the pieces a secret is split into, a share in Shamir's Secret Sharing.

TOTP
:   A time-based one-time password, as defined in [RFC 6238](https://www.rfc-editor.org/info/rfc6238):
    the six-digit code that a second factor asks for.
