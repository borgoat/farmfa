# Split a TOTP secret

The dealer splits the TOTP secret of an account into Tocs, one for each player, once.

!!! abstract "Who does this"

    - **The dealer:** whoever sets up the account's MFA. Usually a player too, keeping one Toc.
    - **When:** while enabling the account's MFA, or resetting it.
    - **You need:** the account's MFA setup page open, and each player's public key.

![The dealer splits a TOTP secret among Alice, Bob and Carol, then imports their own Toc](../assets/deal.gif)

## 1. Choose the players and the threshold

The threshold is how many Tocs it takes to log in. Choose it between two needs:

- **No one alone:** with a threshold of 2 or more, no single player can log in.
- **Not locked out:** players leave, lose keys, go on holiday. With 3 players and a threshold of 2,
  one Toc can go missing. With 5 and 3, two can.

## 2. Collect the players' public keys

=== "SSH key"

    With an SSH key, a player sends their public key, such as `~/.ssh/id_ed25519.pub`.
    farmfa accepts `ssh-ed25519` and `ssh-rsa` keys.

    If the player's keys are on GitHub, you can use `github:<user>` instead: farmfa fetches
    `https://github.com/<user>.keys`, and encrypts their Toc for every key it supports.
    It prints the fingerprint of each one: check them with the player, unless you trust GitHub
    with your team's Tocs.

=== "age key"

    With an [age](https://age-encryption.org) key, a player generates one and sends you its public key,
    the line starting with `age1`:

    ```console
    $ mkdir -p ~/.config/farmfa
    $ age-keygen -o ~/.config/farmfa/key.txt
    Public key: age1rl2ranstxv2dd8pmamvwukz35zrcv9p3knthp0kal3q47gyyea5qk0cl4q
    ```

    They'll then pass `--identity ~/.config/farmfa/key.txt` to farmfa, or set `FARMFA_IDENTITY`.

## 3. Get the TOTP secret

On the account's MFA setup page, look for the secret under the QR code: "Show secret key", or
"Can't scan the code?". It's a string of letters A to Z and digits 2 to 7.

farMFA generates codes of 6 digits, every 30 seconds, with SHA-1: what almost every service uses.
If the setup page says otherwise, farMFA can't generate its codes. See [What farMFA doesn't do here](#what-farmfa-doesnt-do-here).

## 4. Deal

Name each player, with their key:

```console
$ farmfa dealer --threshold 2 --comment "AWS root (prod)" \
    -p alice=github:alice \
    -p "bob=$(cat bob.pub)" \
    -p carol=age1rl2ranstxv2dd8pmamvwukz35zrcv9p3knthp0kal3q47gyyea5qk0cl4q \
    > tocs.json
TOTP secret:
github:alice: ssh-ed25519 SHA256:Wf1oSqfH0yRhG0pMKyxt4QnhYPVkRRXKCEvYGhzUv4k
```

Paste the secret at the prompt: it doesn't show. In a script, pass it on standard input or in
`FARMFA_TOTP_SECRET`, rather than with `--totp-secret`, which ends up in your shell history.

The comment is how players tell their Tocs apart: name the account.

## 5. Send the Tocs

Send `tocs.json` to every player, by any channel: each Toc in it is encrypted for its player only.
Each player then [keeps their Toc](keep-your-toc.md), and so do you:

```console
$ farmfa toc import tocs.json
```

## 6. Finish the MFA setup with a session

Keep the setup page open: it asks for a code to confirm. Get it from farMFA, as any login would, to prove
the Tocs work while you can still start over.

1. [Start a session](get-a-code.md). Some setup pages ask for two codes in a row, so give the session a few
   minutes:

    ```console
    $ farmfa session start --ttl 300
    ```

2. Get enough players to [join](approve.md).
3. Type the code in the setup page, and the next one if it asks.

If it fails, nothing is lost: deal again from the same secret.

## 7. Forget the secret

Close the setup page, and don't keep the secret or its QR code: anyone who has it can log in alone.

## What farMFA doesn't do here

- **Other TOTP settings:** only SHA-1, 6 digits and 30 seconds. A secret with other settings deals
  without error, and then gives wrong codes.
- **QR codes:** farmfa reads the secret as text, not the QR code.
- **Changing the players or the threshold:** this needs the secret, which you no longer have.
  Reset the account's MFA, and deal again.
- **Collusion:** as many players as the threshold can rebuild the secret together, without the oracle.
  farMFA stops one person from logging in alone, not a threshold of them.
