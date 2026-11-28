---
title: Share a TOTP so that it takes several people to log in
---

# farMFA

Some accounts are too sensitive to trust to one person: the root user of an AWS account, the owner of a
GitHub organization, the registrar of your domains. farMFA splits the TOTP secret of such an account into
_Tocs_, one per teammate. To log in, a teammate starts a session, and enough others approve it with their
Tocs. Only then does the _oracle_ generate a one-time password: the players log in without ever seeing the secret.

![Alice starts a session and picks her AWS root Toc, Bob joins with the token she shares, and Alice reveals the TOTP](assets/session.gif)

Above, Alice needs the AWS root account. She starts a session with her Toc and shares the join command.
Bob joins with his Toc. With two of the three Tocs in, Alice presses Enter and gets the code.

!!! warning "Work in progress"

    farMFA hasn't been audited, and its formats may still change.
    Its encryption is [age](https://age-encryption.org), and its Shamir's Secret Sharing comes from
    [HashiCorp Vault](https://github.com/hashicorp/vault), so your Tocs are unlikely to leak or get lost.
    Until you trust it, keep a copy of the code and of your encrypted Tocs.

## By the job

| You need to | Run | Guide |
|---|---|---|
| Try the whole flow on your own | `farmfa server`, `farmfa dealer`, `farmfa session` | [Try it alone](getting-started.md) |
| Split a TOTP secret among your team | `farmfa dealer` | [Split a TOTP secret](guides/deal.md) |
| Keep the Toc a dealer sent you | `farmfa toc import` | [Keep your Toc](guides/keep-your-toc.md) |
| Log in to a shared account | `farmfa session start` | [Get a one-time password](guides/get-a-code.md) |
| Approve a teammate's login | `farmfa session join` | [Approve a login](guides/approve.md) |
| Run the oracle for your team | `farmfa server`, or the AWS stack in `cdk/` | [Run the oracle](guides/oracle.md) |

## Install

farMFA is a single binary, `farmfa`. Until the next release, the commands in these docs need it built from
the `develop` branch:

```console
$ go install github.com/borgoat/farmfa@develop
```

Released versions are on [GitHub](https://github.com/borgoat/farmfa/releases), for Linux, macOS and Windows.

## How it works

A _dealer_ splits the TOTP secret into Tocs with Shamir's Secret Sharing, and encrypts each Toc for one
_player_. It takes a threshold of Tocs, say 2 of 3, to rebuild the secret: fewer tell nothing about it.

![The dealer splits the TOTP secret of a QR code into Tocs, and each player gets one](assets/split.png){ width="400" }

To log in, a player becomes the _applicant_ and starts a session on the oracle with their Toc. Other players
become _constituents_ by joining it with theirs. Once the threshold is reached, the oracle rebuilds the secret
in memory, and gives the applicant the current one-time password, never the secret.

![The applicant starts a session with the oracle, constituents send their Tocs, and the oracle returns the TOTP code](assets/generate.png){ width="480" }

[How farMFA works](reference/design.md) has the details: what each party sees, and what the oracle can't do.
