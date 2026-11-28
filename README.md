# farMFA

> Secure, distributed Multi-Factor Authentication system based on TOTP and Shamir's Secret Sharing.

![License](https://img.shields.io/github/license/borgoat/farmfa?color=blue&style=flat-square)  
![Go Report Card](https://goreportcard.com/badge/github.com/borgoat/farmfa)  
![PkgGoDev](https://pkg.go.dev/badge/github.com/borgoat/farmfa)

### 🚧 DISCLAIMER 🚧

**WIP! farMFA is still in development and may not be suitable for production use.**

![under contruction GIF from the 90s](docs/assets/wip.gif)

The user experience is terrible, the code is not tested, and the documentation is incomplete.

It's here for [Umarells](https://en.wikipedia.org/wiki/Umarell) as myself, who like to take a look at half-baked projects.

I believe you can trust the decryption to work in the future, as it's based on the [age](https://filippo.io/age) encryption tool.
So it's unlikely that your secrets will be lost or leaked.

You may also trust the Shamir's Secret Sharing implementation, as it's coming from the HashiCorp [Vault](https://github.com/hashicorp/vault) project.

However, if you do feel like using this tool right now, please keep a copy of the code and the encrypted secrets in a safe place.

📚 **Docs:** [borgoat.github.io/farmfa](https://borgoat.github.io/farmfa/): guides for each role, with the workflow recorded in the terminal.

## 💡 Concept

![a desk with a six-digit combination lock on it, a clock, and pieces of papers with random ASCII strings on them](docs/assets/banner.png)

Multi-Factor Authentication (MFA) is often implemented using the TOTP standard ([RFC6238](https://www.rfc-editor.org/info/rfc6238)) from OATH.

1. The authentication server generates a secret key, stores it, and shows it to the user as a QR code or a Base32 string. The user stores it in a mobile app or password manager.
2. Upon login, the user inputs a One-Time Password (OTP). The authenticator app or password manager generates this password by applying the TOTP algorithm to the secret key and the current time.
3. The authentication server performs the same algorithm on the secret key and current time. If the output matches the user’s TOTP, the authentication is successful.

The generated One-Time Password may only be used once, or within a certain timeframe, depending on the server implementation.

farMFA is designed for shared environments where access to certain accounts should be restricted to very special occasions, such as accessing the root user of an AWS account. The goal is to restrict access so that multiple individuals are needed to grant authorization.

First, we apply the *Shamir’s Secret Sharing* scheme ([Shamir 1979](https://doi.org/10.1145/359168.359176)) to the original TOTP secret key. For instance, at least 3 out of 5 holders must combine their shares to reconstruct the secret.

Additionally, farMFA implements a workflow to reassemble the TOTP secret on a server, allowing users to access only the generated TOTP code without risking accidental leaks of the secret.


## 🚀 Getting Started

The two main workflows are:

1. Getting the TOTP secret, splitting it, and sharing it with multiple parties (players). This is done locally.
2. Combining the shares (Tocs) and generating the TOTP. This is done by the server/oracle.

### Split TOTP Secret and Share

![a diagram of the initial phase where TOTP secrets are split](docs/assets/split.png)

During this phase, farMFA encrypts the Tocs based on the intended recipient (player). The current encryption strategy uses [age](https://filippo.io/age).

Each player needs a key pair: an SSH key (`ssh-ed25519` or `ssh-rsa`) they already have, or an age key generated with [age-keygen](https://github.com/FiloSottile/age#readme):

```console
$ age-keygen -o player_3.txt
```

Players then share their public key with the dealer.

The dealer starts the process, usually providing their own public key and keeping one Toc for themselves.
A player's key can be an age public key, an SSH public key, or `github:<user>` for the SSH keys of a GitHub user.
The TOTP secret is read from standard input (or `FARMFA_TOTP_SECRET`), so it doesn't end up in your shell history.
On a terminal, it doesn't show as you type it:

```console
$ farmfa dealer --threshold 2 --comment "AWS root" \
  -p player_1=github:player-1 \
  -p "player_2=$(cat player_2.pub)" \
  -p player_3=age1rl2ranstxv2dd8pmamvwukz35zrcv9p3knthp0kal3q47gyyea5qk0cl4q \
  > tocs.json
TOTP secret:
github:player-1: ssh-ed25519 SHA256:Wf1oSqfH0yRhG0pMKyxt4QnhYPVkRRXKCEvYGhzUv4k
```

The dealer prints the fingerprints of the keys fetched from GitHub on standard error: check them with the players.

This generates encrypted Tocs, one per player, as a JSON object:

```json
{
  "player_1": "-----BEGIN AGE ENCRYPTED FILE-----\nYWdlLWVuY3J5cHRpb24ub3JnL3YxCi0+IFgyNTUxOSAvQ1R3YUJPdWlnajRlSjV2...",
  "player_2": "-----BEGIN AGE ENCRYPTED FILE-----\n...",
  "player_3": "-----BEGIN AGE ENCRYPTED FILE-----\n..."
}
```

The dealer sends `tocs.json` to every player: each Toc is encrypted for its player only.
Each player imports their Toc with their private key, `~/.ssh/id_ed25519` unless set with `--identity` (or `FARMFA_IDENTITY`):

```console
$ farmfa toc import tocs.json --identity player_3.txt
Imported AWS root (group I5QROLFXIB7PQGLNWSQSYLCZ6M, 2 of 3 needed)
to /Users/player_3/Library/Application Support/farmfa/tocs/I5QROLFXIB7PQGLNWSQSYLCZ6M.age
```

farMFA keeps the Toc still encrypted, and decrypts it with the same key whenever a session needs it.
If the key is lost, so is the Toc: keep a backup of the key, not of the decrypted Toc.

Each Toc carries the dealer's signature (`group_key` and `signature`): the dealer signs every Toc of a group with a key generated for that deal, then discards it.
The oracle ignores Tocs that are not signed with the same key as the Toc that started a session, so nobody can break a session with a forged Toc.
`toc import` refuses a Toc that doesn't match its signature.
Tocs dealt by older versions of farMFA have no signature: deal them again to get this protection.

### Generate a TOTP

![a diagram showing the TOTP code generation phase](docs/assets/generate.png)

When a user wants to log in, they start a session. The user initiating the login is called the applicant.

For testing purposes, start the oracle locally, and point the CLI at it (the default is `http://localhost:8080`).
In production, the oracle should be a remote server.

```console
$ farmfa server &
$ export FARMFA_ADDRESS=http://localhost:8080
```

```console
$ farmfa session start
Ask the other players to run:

  farmfa session join http://localhost:8080/sessions/3XZVIOFXHLTJ67FLFZMRDC7KTV#age12c2zmuuwe8wj78jt2a5wltc43av0ky34fwrhauxrcssqna46sqfq549l4r

Session 3XZVIOFXHLTJ67FLFZMRDC7KTV, ends in 59m59s

1 of 2 Tocs are in, waiting for more…
```

The applicant shares the join command with team members holding the other Tocs. These team members, who can authorize the applicant, are called constituents.
The join token holds the session ID and the session's Toc Encryption Key (TEK), a public key to encrypt individual Tocs: it's safe to share in a chat.

Constituents join the session with their Toc. farMFA encrypts it with the TEK before uploading it to the oracle:

```console
$ farmfa session join http://localhost:8080/sessions/3XZVIOFXHLTJ67FLFZMRDC7KTV#age12c2zmuuwe8wj78jt2a5wltc43av0ky34fwrhauxrcssqna46sqfq549l4r
Joined session 3XZVIOFXHLTJ67FLFZMRDC7KTV
```

A constituent only sends their Toc to their own oracle (`FARMFA_ADDRESS`), and refuses a token for another one: otherwise, whoever shares the token could collect Tocs on their own server.

Once the oracle has enough Tocs, the applicant presses Enter to see the TOTP, which is also copied to the clipboard.
It refreshes until the session expires: one hour after it started, or `ttl` seconds after the first TOTP (`farmfa session start --ttl`, 60 by default), whichever comes first.

`session start` and `session join` use your imported Toc, and ask which one when you have several.
They also read a Toc from a file or standard input: decrypted, still encrypted, or the dealer's whole `tocs.json`.
Anyone can check how many Tocs a session has with `farmfa session status <token>`.

#### In scripts

When its output isn't a terminal, `session start` prints the session credentials as JSON, and the join command on standard error:

```console
$ farmfa session start tocs.json --identity player_3.txt > session.json
```

Besides the session ID and the TEK, the credentials hold a Key Encryption Key (KEK) to decrypt the private part of the TEK. Keep `session.json` secret.
The applicant then generates the TOTP with it. The CLI sends the KEK, so the oracle can decrypt the Tocs:

```console
$ farmfa session totp session.json
{
  "session_expires_at": "2026-11-28T10:19:50.507076+01:00",
  "totp": "501848",
  "totp_expires_at": "2026-11-28T10:19:00+01:00"
}
```

## 📖 References
- [RFC6238](https://www.rfc-editor.org/info/rfc6238): M’Raihi, D., Machani, S., Pei, M., and J. Rydell, "TOTP: Time-Based One-Time Password Algorithm", RFC 6238, DOI 10.17487/RFC6238, May 2011.
- [Shamir's Secret Sharing](https://doi.org/10.1145/359168.359176): Adi Shamir. 1979. "How to share a secret". Commun. ACM 22, 11 (Nov. 1979), 612–613.

## 🔠 Glossary
- **Secret:** A TOTP is a hash generated from a secret. This secret is usually shown as a QR code and shared between the prover and verifier. In farMFA, the prover is distributed among recipients who share the key material and an oracle that generates the TOTP.
- **Toc:** The "pieces" in which a TOTP secret gets split.
- **Deal:** The workflow in which a dealer splits a secret into Tocs and shares them with multiple players.
- **Dealer:** Creates Tocs from a secret and shares them with players.
- **Player:** Individuals who receive one of the Tocs during the Tocs creation phase.
- **Session:** The workflow in which an applicant requires combining Tocs to generate a TOTP.
- **Applicant:** Initiates a session to request access to a TOTP.
- **Constituent:** Individuals who join a session to authorize an applicant to generate a TOTP by reaching a quorum/threshold.
- **Oracle:** The entity that reconstructs Tocs into TOTP secrets and generates one-time passwords. Also called the prover, as defined in [RFC6238](https://www.rfc-editor.org/info/rfc6238).
- **Server:** Synonym for oracle in this context.
- **TOTP:** As defined in [RFC6238](https://www.rfc-editor.org/info/rfc6238): "an extension of the One-Time Password (OTP) algorithm to support the time-based moving factor". Used by many applications as a second authentication factor.
