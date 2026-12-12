# Deployment of the configuration schema

The GitLab CI publishes the JSON Schema of the configuration file, `internal/infra/config/config.schema.json`, on the web server `https://apothikarios.windmaker.net`, so that editors can check a configuration file against the schema of the version in use (decision [0004](../docs/decisions/0004-configuration-validation-with-json-schema.md), milestone [schema publication](../docs/milestones/schema-publication.md)).

## Published files

| Pipeline | URL |
| -------- | --- |
| A Git tag, such as `v1.2.0` | `https://apothikarios.windmaker.net/v1.2.0.schema.json` |
| The `develop` branch | `https://apothikarios.windmaker.net/dev.schema.json` |

The schema of a tag is uploaded once and never overwritten: if the file of that tag is already on the server, the upload leaves it as it is, and the check below fails if it differs from the schema of the tag. `dev.schema.json` is replaced on every pipeline of `develop`. Other branches publish nothing.

## CI jobs

Both jobs run only after every test has passed, and only in the pipelines of the table above (the hidden job `.schema_publication` of [`.gitlab-ci.yml`](../.gitlab-ci.yml) holds their `rules:`).

- `deploy_schema`, in the image `limani/base_rsync`, decrypts the secrets of this directory with git-crypt and runs [`deploy_schema.sh`](deploy_schema.sh), which uploads the schema with rsync over SSH.
- `check_schema`, in the image `limani/base_curl`, runs [`check_schema.sh`](check_schema.sh), which downloads the schema from its URL and checks that it is byte for byte the one in the repository. The URL of the server is the job variable `SCHEMA_BASE_URL`.

## Files of this directory

| File | Content |
| ---- | ------- |
| `deploy_schema.sh` | Uploads the schema. |
| `check_schema.sh` | Downloads the published schema and compares it. |
| `ci.env` | The SSH connection settings, encrypted with git-crypt. |
| `ci.example` | The variables that `ci.env` defines, with example values. |
| `ssh_key` | The private SSH key of the upload, encrypted with git-crypt. |
| `known_hosts` | The ED25519 host key of the SSH server, with the host name hashed. SSH rejects any other key. |

The files that git-crypt encrypts are listed in [`.gitattributes`](../.gitattributes). The CI variable `GIT_CRYPT_KEY_B64` holds the git-crypt key of the repository, encoded in base64, which the `deploy_schema` job uses to decrypt them.

If the host key of the SSH server changes, regenerate `known_hosts` with the settings of `ci.env`:

```bash
source deploy/ci.env
ssh-keyscan -H -p "$SSH_PORT" -t ed25519 "$SSH_HOST" > deploy/known_hosts
```

and check the fingerprint that `ssh-keygen -lf deploy/known_hosts` prints against the one of the server before committing it.

## Web server

The web server is Caddy, which serves the uploaded files as static files, with the following site configuration:

```caddyfile
apothikarios.windmaker.net {
    root * /var/www/apothikarios.windmaker.net
    file_server

    # Custom header
    header {
        Server "Windmaker"
    }

    # Wildcard TLS certificate
    tls /etc/caddy/certs/wildcard.windmaker.net.crt /etc/caddy/certs/wildcard.windmaker.net.key

    # Access log
    log {
        output file /var/log/caddy/apothikarios.windmaker.net.access.log {
            roll_size 10MB
            roll_keep 5
            roll_keep_for 336h
        }
        format json
    }
}
```

The upload writes into the root directory of that site, `REMOTE_PATH` in `ci.env`. Caddy serves `.json` files with the content type `application/json`, and the site has no directory listing.

---

_Written by an AI agent (Claude) from the developer's description of the deployment and of the web server; the comments of the Caddy configuration were translated into English by an AI agent (Claude)._
