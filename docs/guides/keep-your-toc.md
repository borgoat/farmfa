# Keep your Toc

Import the Toc a dealer sent you, so farmfa finds it whenever you start or join a session.

!!! abstract "Who does this"

    - **Every player,** once per Toc.
    - **You need:** the `tocs.json` file from the dealer, and the private key whose public key you gave them.

## 1. Import your Toc

=== "SSH key"

    With an SSH key, farmfa uses `~/.ssh/id_ed25519` unless you pass another one:

    ```console
    $ farmfa toc import tocs.json
    Imported AWS root (prod) (group I5QROLFXIB7PQGLNWSQSYLCZ6M, 2 of 3 needed)
    to /home/bob/.config/farmfa/tocs/I5QROLFXIB7PQGLNWSQSYLCZ6M.age
    ```

    If the key has a passphrase, farmfa asks for it, now and whenever it decrypts your Toc.

=== "age key"

    With an age key, pass your identity file, or set `FARMFA_IDENTITY` once:

    ```console
    $ export FARMFA_IDENTITY=~/.config/farmfa/key.txt
    $ farmfa toc import tocs.json
    Imported AWS root (prod) (group I5QROLFXIB7PQGLNWSQSYLCZ6M, 2 of 3 needed)
    to /home/carol/.config/farmfa/tocs/I5QROLFXIB7PQGLNWSQSYLCZ6M.age
    ```

farmfa finds the Toc your key decrypts, so `tocs.json` can hold everybody's.
It refuses a Toc that doesn't match the dealer's signature, and warns about a Toc dealt by a version of
farMFA from before signatures: ask the dealer to deal again.

## 2. Check where it is

farmfa keeps the Toc as it came, still encrypted for your key, readable only by you:

| System | Directory |
|---|---|
| Linux | `~/.config/farmfa/tocs`, or `$XDG_CONFIG_HOME/farmfa/tocs` |
| macOS | `~/Library/Application Support/farmfa/tocs` |
| Windows | `%AppData%\farmfa\tocs` |

From now on, [`session start`](get-a-code.md) and [`session join`](approve.md) use it when you don't pass a Toc.

## 3. Back up your key

Your Toc is only as safe as your key: without it, nobody can decrypt your Toc, not even the dealer.
The encrypted Toc can be backed up anywhere; the key can't.

## What farMFA doesn't do here

- **Listing or removing Tocs:** there's no command yet. List or delete the files in the directory above:
  each one is named after the group of its Toc.
- **Two Tocs of the same group:** farmfa keeps one per group, and refuses another.
- **Remembering a passphrase:** farmfa doesn't use an SSH agent, so it asks each time.
- **Replacing a lost key:** the dealer can't deal you a new Toc without the secret. Your team keeps
  logging in while enough Tocs remain; otherwise, reset the account's MFA, and deal again.
