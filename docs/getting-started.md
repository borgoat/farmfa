# Try it alone

Five minutes on one machine: you play the dealer and three players, and run the oracle yourself.
You need `farmfa` ([Install](index.md#install)) and `ssh-keygen`, and two terminals.

## 1. Start an oracle

In the first terminal, start an oracle on `localhost:8080`, and point farmfa at it:

```console
$ farmfa server &
$ export FARMFA_ADDRESS=http://localhost:8080
```

This oracle keeps its sessions in memory: they end when it stops.
[Run the oracle](guides/oracle.md) covers one your team can share.

## 2. Make three players

Each player needs a key pair. An SSH key will do:

```console
$ for p in alice bob carol; do ssh-keygen -q -t ed25519 -N '' -f $p; done
```

## 3. Split a secret

Deal a TOTP secret to the three players, so that any two of them can log in:

```console
$ farmfa dealer --threshold 2 --comment "Try it alone" \
    -p "alice=$(cat alice.pub)" -p "bob=$(cat bob.pub)" -p "carol=$(cat carol.pub)" \
    > tocs.json
TOTP secret:
```

Type a secret, such as `JBSWY3DPEHPK3PXP`: it doesn't show as you type.
`tocs.json` now holds one Toc per player, each encrypted for that player only.

## 4. Get a one-time password

Alice is the applicant. In the first terminal, she starts a session with her Toc:

```console
$ farmfa session start tocs.json --identity alice
Ask the other players to run:

  farmfa session join http://localhost:8080/sessions/3XZVIOFXHLTJ67FLFZMRDC7KTV#age12c2zmuuwe8wj78jt2a5wltc43av0ky34fwrhauxrcssqna46sqfq549l4r

Session 3XZVIOFXHLTJ67FLFZMRDC7KTV, ends in 59m59s

1 of 2 Tocs are in, waiting for more…
```

Bob approves. In the second terminal, from the same directory, he runs the join command with his own Toc:

```console
$ export FARMFA_ADDRESS=http://localhost:8080
$ farmfa session join http://localhost:8080/sessions/3XZVIOFXHLTJ67FLFZMRDC7KTV#age12c2zmuuwe8wj78jt2a5wltc43av0ky34fwrhauxrcssqna46sqfq549l4r \
    tocs.json --identity bob
Joined session 3XZVIOFXHLTJ67FLFZMRDC7KTV
```

Back in the first terminal, Alice's screen says that 2 of 2 Tocs are in. She presses Enter, and gets the
TOTP: the same code an authenticator app would show for `JBSWY3DPEHPK3PXP`.

## Next

With a team, each step is somebody's job:

- the dealer [splits the secret](guides/deal.md) of a real account,
- each player [keeps their Toc](guides/keep-your-toc.md), so they don't need `tocs.json` and `--identity` anymore,
- the applicant [gets a one-time password](guides/get-a-code.md),
- the constituents [approve the login](guides/approve.md),
- and somebody [runs the oracle](guides/oracle.md).
