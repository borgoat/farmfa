# Run the oracle

The oracle holds sessions, and generates one-time passwords once they have enough Tocs.
Your team needs one, at an address every player can reach.

!!! abstract "Who does this"

    - **Whoever runs your team's infrastructure,** once.
    - **Trust:** while it generates a TOTP, the oracle holds the secret in memory. Run it where you'd
      keep the secret itself. See [What the oracle sees](../reference/design.md#what-the-oracle-sees).

## 1. Run it

=== "On a machine"

    On a machine, `farmfa server` listens on `localhost:8080`, or the address you pass:

    ```console
    $ farmfa server --bind-address 0.0.0.0:8080
    ```

    It keeps sessions in memory, so they end if it restarts. It speaks plain HTTP: put it behind a
    reverse proxy with TLS before players reach it over a network.

=== "On AWS"

    On AWS, the CDK stack in [`cdk/`](https://github.com/borgoat/farmfa/tree/develop/cdk) deploys the oracle
    as a Lambda function behind an HTTP API, with its sessions in DynamoDB. It needs Go, Node.js, pnpm and
    AWS credentials, and an account [bootstrapped for the CDK](https://docs.aws.amazon.com/cdk/v2/guide/bootstrapping.html):

    ```console
    $ cd cdk
    $ pnpm install
    $ pnpm exec cdk deploy
    ```

    The `ApiUrl` output is the oracle's address. The API limits requests to 10 a second, with bursts of 20.
    DynamoDB deletes expired sessions on its own.

## 2. Point the players at it

Every player sets the oracle's address once, in their shell profile for example:

```console
$ export FARMFA_ADDRESS=https://oracle.example.com
```

Or passes it to each command with `--address`. farmfa refuses to join a session on another oracle,
so players need the same address as the applicant: see [Approve a login](approve.md#3-if-farmfa-refuses-the-oracle).

## What farMFA doesn't do here

- **Authentication:** anyone who can reach the oracle can start a session. Tocs protect the secret, not the
  oracle: restrict who can reach it if you need to.
- **Audit:** the oracle only logs errors, not who started or joined a session.
- **Persistence on a machine:** `farmfa server` keeps sessions in memory only.
