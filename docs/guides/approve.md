# Approve a login

Join a teammate's session with your Toc, so they can get the TOTP of the shared account.

!!! abstract "Who does this"

    - **A constituent:** a player asked to approve a login.
    - **You need:** the join command from the applicant, and your Toc, [imported](keep-your-toc.md) or as a file.

## 1. Check the request

Joining gives the applicant the account for the whole session: up to an hour. Before you join, check
that the request comes from the applicant, and why, through another channel than the one it came by:
a call, or in person. Anyone can paste a join command in a chat.

## 2. Join

Run the join command the applicant shared:

=== "Terminal"

    On a terminal, farmfa uses the Toc you imported for the session's account:

    ```console
    $ farmfa session join https://oracle.example.com/sessions/3XZVIOFXHLTJ67FLFZMRDC7KTV#age12c2zmuuwe8wj78jt2a5wltc43av0ky34fwrhauxrcssqna46sqfq549l4r
    Joined session 3XZVIOFXHLTJ67FLFZMRDC7KTV
    ```

=== "Script"

    In a script, pass your Toc, or the dealer's `tocs.json`, with your identity:

    ```console
    $ farmfa session join <token> tocs.json --identity ~/.ssh/id_ed25519
    Joined session 3XZVIOFXHLTJ67FLFZMRDC7KTV
    ```

farmfa encrypts your Toc for this session before it leaves your machine: only the oracle can decrypt it,
and only once the applicant asks for the TOTP.

## 3. If farmfa refuses the oracle

farmfa only sends your Toc to your oracle, `FARMFA_ADDRESS` or `--address`, and refuses a join command for
another one:

```text
Error: this session is on the oracle at https://evil.example.com, but yours is https://oracle.example.com: if you trust https://evil.example.com, join with --address https://evil.example.com
```

Otherwise, whoever sent the join command could collect Tocs on their own server, and rebuild the secret.
Join with `--address` only if your team does run that oracle.

## What farMFA doesn't do here

- **Taking it back:** once you've joined, the session runs until it ends.
- **Seeing what the applicant does:** you approve a session, not a login. Check the account's own logs.
