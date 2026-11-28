# Get a one-time password

Start a session, get enough players to join, and get the TOTP of the shared account.

!!! abstract "Who does this"

    - **The applicant:** a player who needs to log in.
    - **You need:** your Toc, [imported](keep-your-toc.md) or as a file, and enough players to reach the threshold,
      counting you.

## 1. Start a session

=== "Terminal"

    On a terminal, farmfa shows the session as it goes, and keeps its credentials in memory:

    ```console
    $ farmfa session start
    ```

    If you imported several Tocs, pick the account you need. farmfa then prints the command the other
    players need:

    ```text
    Ask the other players to run:

      farmfa session join https://oracle.example.com/sessions/3XZVIOFXHLTJ67FLFZMRDC7KTV#age12c2zmuuwe8wj78jt2a5wltc43av0ky34fwrhauxrcssqna46sqfq549l4r

    Session 3XZVIOFXHLTJ67FLFZMRDC7KTV, ends in 59m59s

    1 of 2 Tocs are in, waiting for more…
    ```

=== "Script"

    In a script, farmfa prints the session credentials as JSON, and the join command on standard error.
    Pass your Toc, or the dealer's `tocs.json`, with your identity:

    ```console
    $ farmfa session start tocs.json --identity ~/.ssh/id_ed25519 > session.json
    Ask the other players to run:
      farmfa session join https://oracle.example.com/sessions/3XZVIOFXHLTJ67FLFZMRDC7KTV#age12c2zmuuwe8wj78jt2a5wltc43av0ky34fwrhauxrcssqna46sqfq549l4r
    ```

    Keep `session.json` secret: its `kek` lets anyone get the TOTP once enough Tocs are in.

The session lasts an hour, unless it ends sooner (see step 4).

## 2. Share the join command

Paste the join command to the other players, in a chat for example. It's safe to share: it holds the
session's address, its ID, and a public key to encrypt Tocs with. It's not a secret, but it is a request:
tell them why you need the account, so they can [approve it](approve.md).

## 3. Wait for enough Tocs

=== "Terminal"

    On a terminal, farmfa checks the session every 2 seconds, and shows how many Tocs are in.

=== "Script"

    In a script, check the session with its join command, or its ID:

    ```console
    $ farmfa session status <token>
    ```

    Its `complete` is `true` once enough Tocs are in.

## 4. Get the TOTP

Get the TOTP once you're on the login page: the first one starts a countdown, 60 seconds by default.
The session ends then, or after its hour, whichever comes first. For a longer task, start the session with
`--ttl`, in seconds:

```console
$ farmfa session start --ttl 600
```

=== "Terminal"

    On a terminal, press Enter. farmfa shows the TOTP and copies it to the clipboard. It shows the next one
    every 30 seconds, until the session ends.

=== "Script"

    In a script, get the current TOTP with the session credentials, as often as you need until the session ends:

    ```console
    $ farmfa session totp session.json
    {
      "session_expires_at": "2026-11-28T10:19:50.507076+01:00",
      "totp": "501848",
      "totp_expires_at": "2026-11-28T10:19:00+01:00"
    }
    ```

## What farMFA doesn't do here

- **Resuming a session:** on a terminal, quitting forgets the credentials. Start a new session.
- **Copying everywhere:** farmfa copies with `pbcopy`, `clip`, `wl-copy` or `xclip`, and asks the terminal
  to copy (OSC 52). On a remote machine without either, copy the code by hand.
- **Telling you who joined:** the oracle counts Tocs, not players.
