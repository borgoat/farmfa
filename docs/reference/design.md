# How farMFA works

What each party holds, what goes over the wire, and what the oracle can and can't see.

## The problem

Single sign-on covers most accounts, but not all. The root user of an AWS account, the owner of a GitHub
organization, a domain registrar: these accounts are shared by a few administrators, and are often the
most sensitive ones a team has. They deserve a second factor, usually a TOTP[^rfc6238].

Keeping the TOTP secret in the team's password manager, next to the password, defeats the purpose of a second
factor. Keeping it on one person's phone makes that person a single point of failure, and lets them log in alone.

farMFA splits the secret instead, with Shamir's Secret Sharing[^shamir]: among _n_ players, any _t_ of them
can get a one-time password together, and fewer can't. And because the oracle returns one-time passwords
rather than the secret, the players never see the secret, and can't log in again once the session ends.

## Dealing

The dealer splits the secret once, on their own machine: this is when the secret is most exposed.

```mermaid
sequenceDiagram
    actor D as Dealer
    actor A as Alice
    actor B as Bob
    D->>D: split the secret into n Tocs,<br/>sign them, encrypt each for its player
    D->>A: tocs.json
    D->>B: tocs.json
    A->>A: farmfa toc import
    B->>B: farmfa toc import
```

Each Toc holds one share of the secret, and what the oracle needs to combine it with others: the group it
belongs to, the size of the group, and its threshold. The dealer encrypts each Toc for its player with
[age](https://age-encryption.org), to an age or SSH public key.

### Toc integrity

Shamir's shares carry no integrity check: one wrong share yields a wrong secret. Since anyone who knows a
session's ID can send Tocs to the oracle, the dealer signs the Tocs.

For each deal, the dealer generates an Ed25519 key pair, signs every Toc of the group with the private key,
and discards it once the Tocs are created. Each Toc carries the public key (the _group key_) and its
signature, which covers every other field of the Toc.

The Toc an applicant starts a session with sets the session's group key, and the oracle rejects it unless its
own signature is valid. When generating a TOTP, the oracle only combines Tocs signed with the session's group
key, before discarding Tocs that repeat a share's x-coordinate. So a forged Toc can neither count towards the
threshold nor take the place of a genuine one. An applicant who forges the first Toc with a key of their own
only gets every genuine Toc rejected.

Tocs dealt before signatures were introduced have no group key: sessions started with them work as before,
without this protection.

## Sessions

```mermaid
sequenceDiagram
    actor A as Alice (applicant)
    participant O as Oracle
    actor B as Bob (constituent)
    A->>O: start a session with Toc 1
    O->>O: new session ID and TEK key pair,<br/>encrypt Toc 1 with the TEK
    O-->>A: session ID, TEK public key, KEK
    Note over O: keeps the TEK private key<br/>encrypted with the KEK
    A->>B: join token: oracle address, session ID, TEK
    B->>O: Toc 2, encrypted with the TEK
    A->>O: generate a TOTP with the KEK
    O->>O: decrypt the TEK private key, then the Tocs,<br/>rebuild the secret, generate the TOTP
    O-->>A: TOTP
```

### Starting

The applicant sends their own Toc to the oracle. The oracle creates a session with a new ID, and a new age
key pair: the _Toc encryption key_ (TEK). It encrypts the applicant's Toc with the TEK, and stores the TEK's
private key encrypted with a _key encryption key_ (KEK): a one-time pad of random bytes, which it returns to the
applicant and doesn't keep.

### Joining

The applicant shares a join token: the session's URL on the oracle, with the TEK's public key as its fragment.
A constituent encrypts their Toc with the TEK, and sends it to the oracle.

The constituent's `farmfa` only sends the Toc to the oracle the constituent configured. Otherwise, a join
token pointing at another server, with a TEK of its own, would collect the constituent's Toc in a form that
server can decrypt: with enough of them, it would rebuild the secret.

### Generating

Once the session has enough Tocs, the applicant sends the KEK. The oracle decrypts the TEK's private key with
it, then each Toc, combines them into the secret, and returns the current TOTP[^rfc6238].

A session ends one hour after it started, or a number of seconds (its `ttl`, 60 by default) after its first
TOTP, whichever comes first. The applicant can ask for more TOTPs until then.

## What the oracle sees

The oracle is trusted:

- **When a session starts,** it receives the applicant's Toc as is, and encrypts it with the TEK.
- **When it generates a TOTP,** it holds the KEK, the Tocs and the secret in memory.

So whoever controls the oracle while a session is used can learn the secret. Run it where you would keep the
secret itself.

What the oracle stores is safer: the Tocs are encrypted with the TEK, and the TEK with a KEK the oracle doesn't
keep. A copy of its storage alone reveals no Toc.

## References

[^rfc6238]: M'Raihi, D., Machani, S., Pei, M., and J. Rydell, "TOTP: Time-Based One-Time Password Algorithm",
    [RFC 6238](https://www.rfc-editor.org/info/rfc6238), May 2011.
[^shamir]: Adi Shamir, "How to share a secret", Communications of the ACM 22, 11 (November 1979), 612–613,
    [doi:10.1145/359168.359176](https://doi.org/10.1145/359168.359176).
