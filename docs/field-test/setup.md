# Field test on Ubuntu 26.04: setup

The installation and configuration of each component of the field test that [the plan](plan.md) describes, in the order they were done on 2026-12-13, with the commands run and the relevant part of their output. Every command runs on `repo.windmaker.net` as `ventus`, with `sudo` where it is needed, unless it says otherwise.

Three things did not go as the plan expected; each one is explained where it happened:

- The machine has no IPv6 connectivity, and `gpg` fails to reach the keyserver when it picks an IPv6 address (see [The aptly repository](#the-aptly-repository)).
- The first `state maintain` could not add one verification key, because the keyserver failed once; the next execution added it (see [The first executions](#the-first-executions)).
- The systemd user manager of `ventus` had been started before `ventus` joined the `aptly-api` group, so the timer's service would not have reached the socket (see [The timer](#the-timer)).

## Starting point

```console
$ cat /etc/os-release | head -2
PRETTY_NAME="Ubuntu 26.04.1 LTS"
NAME="Ubuntu"
$ apt-cache policy aptly apothikarios caddy | grep -E '^[a-z]|Candidate'
aptly:
  Candidate: 1.6.2-2
apothikarios:
  Candidate: 0.0.0~git20261213104058.9dc8cde
caddy:
  Candidate: 2.11.2
```

The machine already had the Windmaker APT repository in its sources (`any` and `resolute`), and nothing listened but SSH.

## aptly

### The aptly repository

aptly 1.6.3 comes from the official aptly repository, whose packages are signed with the subkey `EE727D4449467F0E`. The key is downloaded with a temporary GnuPG home directory and exported into `/etc/apt/keyrings/aptly.gpg`.

The first attempt failed:

```console
$ gpg --batch --keyserver hkps://keyserver.ubuntu.com --recv-keys EE727D4449467F0E
gpg: keyserver receive failed: Server indicated a failure
```

The same URL answered over HTTPS with `curl`. The log of `dirmngr`, the part of GnuPG that talks to keyservers, showed why:

```text
dirmngr[2065.6] resolve_dns_addr for 'keyserver.ubuntu.com': '[2620:2d:4000:1007::d43]'
dirmngr[2065.6] resolve_dns_addr for 'keyserver.ubuntu.com': '185.125.188.27'
dirmngr[2065.6] can't connect to '2620:2d:4000:1007::70c': Network is unreachable
```

`keyserver.ubuntu.com` has IPv4 and IPv6 addresses, the machine only has IPv4, and `dirmngr` picks one of the addresses at random, so it fails now and then. `curl` tries every address in turn and does not notice. The fix is `disable-ipv6` in the `dirmngr.conf` of every GnuPG home directory that talks to keyservers, which, besides these temporary ones, includes that of aptly (see [GnuPG for aptly](#gnupg-for-aptly)).

```sh
export GNUPGHOME=$(mktemp -d)
echo disable-ipv6 > $GNUPGHOME/dirmngr.conf
gpg --batch --keyserver hkps://keyserver.ubuntu.com --recv-keys EE727D4449467F0E
gpg --batch --export EE727D4449467F0E | sudo tee /etc/apt/keyrings/aptly.gpg >/dev/null
gpgconf --kill dirmngr; rm -rf "$GNUPGHOME"
```

```text
gpg: key A0546A43624A8331: public key "Aptly Repository <repo@aptly.info>" imported
      78D6 517A B92E 2294 7F57  7996 A054 6A43 624A 8331
```

Then the source, `/etc/apt/sources.list.d/aptly.sources`:

```text
Types: deb
URIs: http://repo.aptly.info/release
Suites: resolute
Components: main
Architectures: amd64
Signed-By: /etc/apt/keyrings/aptly.gpg
```

```console
$ sudo apt-get update
$ apt-cache policy aptly aptly-api | grep -E '^[a-z]|Candidate|repo.aptly'
aptly:
  Candidate: 1.6.3
        500 http://repo.aptly.info/release resolute/main amd64 Packages
aptly-api:
  Candidate: 1.6.3
        500 http://repo.aptly.info/release resolute/main amd64 Packages
```

### Installing aptly

```console
$ sudo apt-get install aptly=1.6.3 aptly-api=1.6.3
$ aptly version
aptly version: 1.6.3
$ getent passwd aptly-api
aptly-api:x:999:986::/var/lib/aptly-api:/bin/sh
```

The `aptly-api` package creates the `aptly-api` user and group, and installs:

- `/usr/lib/systemd/system/aptly-api.service`, which runs `aptly api serve -config=/etc/aptly.conf ${APTLY_OPTIONS} -listen=${LISTEN_ADDRESS}` as `aptly-api`, and is enabled and started on installation;
- `/etc/default/aptly-api`, with `LISTEN_ADDRESS='localhost:8080'` and `APTLY_OPTIONS="-no-lock"`, so that the database is only locked per request;
- `/etc/aptly.conf`, owned by `root:aptly-api`, mode `0640`, with every option of aptly documented and `root_dir: ~/.aptly`.

### Configuring aptly

The service is stopped while it is configured:

```sh
sudo systemctl stop aptly-api
```

`/etc/aptly.conf` takes the settings of the aptly container image of Windmaker; every option it does not set keeps its aptly default:

```yaml
# aptly configuration of repo.windmaker.net, the same as the aptly container image.
# Any option not set here keeps the aptly default value.

# Database, package pool and published repositories
root_dir: /var/lib/aptly

log_level: info
log_format: default

# Retry opening the database while another process holds the lock
database_open_attempts: 10

# Published repositories are served by Caddy, not by the API
serve_in_api_mode: false

enable_metrics_endpoint: false
enable_swagger_endpoint: false

# Use the external gpg binary for signing and verification
gpg_provider: gpg
```

```sh
sudo chown root:aptly-api /etc/aptly.conf
sudo chmod 640 /etc/aptly.conf
sudo install -d -o aptly-api -g aptly-api -m 750 /var/lib/aptly
```

### The API on a Unix socket

In `/etc/default/aptly-api`, the API listens on a Unix socket instead of `localhost:8080`:

```sh
LISTEN_ADDRESS='unix:///run/aptly/aptly.sock'
```

A drop-in, `/etc/systemd/system/aptly-api.service.d/socket.conf`, gives the socket a directory, and a umask that lets the `aptly-api` group use the socket and read what aptly writes, such as the published repositories:

```ini
[Service]
RuntimeDirectory=aptly
RuntimeDirectoryMode=0750
UMask=0007
```

`ventus`, which runs Apothikarios, joins the `aptly-api` group, and the service starts again:

```sh
sudo usermod -aG aptly-api ventus
sudo systemctl daemon-reload
sudo systemctl start aptly-api
```

```console
$ sudo ls -la /run/aptly
drwxr-x---  2 aptly-api aptly-api  60 Dec 13 12:49 .
srwxrwx---  1 aptly-api aptly-api   0 Dec 13 12:49 aptly.sock
$ sudo journalctl -u aptly-api -n 1
Dec 13 12:49:51 repo aptly[2697]: Starting web server at: unix:///run/aptly/aptly.sock (press Ctrl+C to quit)...
```

From a new session of `ventus`, which already has the new group:

```console
$ curl -sS --unix-socket /run/aptly/aptly.sock http://localhost/api/version
{"Version":"1.6.3\n"}
```

Since Caddy serves `/var/lib/aptly/public`, `aptly serve` is not used.

### The temporary directory of aptly

Added on 2026-12-13 at 19:55, after finding 6 of [the results](results.md): `/tmp` is a tmpfs of 2 GB, too small for the `Contents` index that aptly generates there while it publishes the security mirror. aptly takes its temporary directory from `TMPDIR`, so it gets one on disk, next to its pool:

```sh
sudo install -d -o aptly-api -g aptly-api -m 0700 /var/lib/aptly/tmp
```

At the end of `/etc/default/aptly-api`:

```sh
# temporary files of aptly, such as the Contents index of a publication,
# on disk instead of the 2 GB tmpfs of /tmp
TMPDIR=/var/lib/aptly/tmp
```

```console
$ sudo systemctl restart aptly-api
$ sudo cat /proc/$(systemctl show -p MainPID --value aptly-api)/environ | tr '\0' '\n' | grep TMPDIR
TMPDIR=/var/lib/aptly/tmp
```

## GPG

### GnuPG for aptly

aptly runs `gpg` as `aptly-api`, with its default home directory, `/var/lib/aptly-api/.gnupg`: to sign publications with its default keyring, and to verify mirrors with `trustedkeys.gpg`, into which it also imports the verification keys that Apothikarios adds. Since aptly downloads keys from keyservers, its `dirmngr` gets the same fix as above:

```sh
sudo -u aptly-api install -d -m 700 /var/lib/aptly-api/.gnupg
echo disable-ipv6 | sudo -u aptly-api tee /var/lib/aptly-api/.gnupg/dirmngr.conf
```

### The signing key

The passphrase is generated at random and written, without a final newline, into a file that only `aptly-api` can read. It is never printed:

```sh
sudo -u aptly-api sh -c 'umask 077; openssl rand -base64 32 | tr -d "\n" > /var/lib/aptly-api/signing.passphrase'
```

```console
$ sudo ls -la /var/lib/aptly-api/signing.passphrase
-rw------- 1 aptly-api aptly-api 44 Dec 13 12:50 /var/lib/aptly-api/signing.passphrase
```

The key is an ed25519 key that signs and certifies, valid for three years, as the key of `packages.windmaker.net`. `gpg` reads the passphrase from the file:

```console
$ sudo -u aptly-api -H gpg --batch --pinentry-mode loopback \
    --passphrase-file /var/lib/aptly-api/signing.passphrase \
    --quick-gen-key "repo.windmaker.net test repository <alvaro@windmaker.net>" ed25519 sign 3y
gpg: revocation certificate stored as '/var/lib/aptly-api/.gnupg/openpgp-revocs.d/7552FA1679C2B8910D9F929BBF81DFBC6D48B571.rev'
$ sudo -u aptly-api -H gpg --list-secret-keys --keyid-format long
sec   ed25519/BF81DFBC6D48B571 2026-12-13 [SC] [expires: 2029-12-12]
      7552FA1679C2B8910D9F929BBF81DFBC6D48B571
uid                 [ultimate] repo.windmaker.net test repository <alvaro@windmaker.net>
```

`gpg-agent` is stopped afterwards, so that it does not keep the passphrase in its cache: every signature then needs the passphrase file, which is what the test checks.

```sh
sudo -u aptly-api -H gpgconf --kill gpg-agent
```

### The public key

The public key is exported, in binary form like that of `packages.windmaker.net`, into the directory that Caddy serves:

```sh
sudo -u aptly-api install -d -m 750 /var/lib/aptly/public
sudo -u aptly-api -H sh -c 'umask 027; gpg --export 7552FA1679C2B8910D9F929BBF81DFBC6D48B571 > /var/lib/aptly/public/WINDMAKER-GPG-KEY.pub'
```

Clients download it from `http://repo.windmaker.net/WINDMAKER-GPG-KEY.pub`, and use it directly as the `Signed-By` keyring of their sources.

### The verification keys

The verification keys are not imported by hand: Apothikarios adds them to aptly from its configuration. Their fingerprints were taken from the signatures of each upstream repository, on another machine, by downloading its `InRelease` file and verifying it with an empty keyring, which names the key that signed it:

```console
$ LC_ALL=C GNUPGHOME=$(mktemp -d) gpg --batch --verify docker.InRelease
gpg: Signature made Fri Dec 11 12:32:00 2026 CET
gpg:                using RSA key 7EA0A9C3F273FCD8
```

| Repository | Signed with |
| ---------- | ----------- |
| `ppa.launchpad.net/longsleep/golang-backports` | `876B22BA887CA91614B5323FC631127F87FA12D1` and `52B59B1571A79DBC054901C0F6BC817356A3D45E` |
| `repo.percona.com` (the three repositories) | `4D1BB29D63D98E422B2113B19334A25F8507EFA5` |
| `download.docker.com` | `7EA0A9C3F273FCD8` |
| `dl.cloudsmith.io/public/caddy/stable` | `2F5C3BE9886ACD2913299EFBABA1F9B8875A6661` |
| `deb.nodesource.com/node_26.x` | `6F71F525282841EEDAF851B42F59B5F99B1BE0B4` |
| `security.ubuntu.com` | `F6ECB3762474EDA9D21B7022871920D1991BC93C` |

Some of them are subkeys. Apothikarios compares the keys of the configuration with those of aptly through the key ID of their primary key, so the configuration names each key by the fingerprint of its primary key. Each key was downloaded from `keyserver.ubuntu.com`, and Docker's also from `https://download.docker.com/linux/ubuntu/gpg`, and shown with `gpg --show-keys --with-subkey-fingerprints`:

```text
pub   rsa4096 2017-02-22 [SCEA]
      9DC858229FC7DD38854AE2D88D81803C0EBFCD88
uid                      Docker Release (CE deb) <docker@docker.com>
sub   rsa4096 2017-02-22 [S]
      D3306A018370199E527AE7997EA0A9C3F273FCD8

pub   rsa4096 2016-04-01 [SC]
      65760C51EDEA2017CEA2CA15155B6D79CA56EA34
uid                      Caddy Web Server <contact@caddyserver.com>
sub   rsa4096 2020-12-29 [S]
      2F5C3BE9886ACD2913299EFBABA1F9B8875A6661
```

The other four sign with their primary key. The resulting fingerprints are those of [the plan](plan.md#verification-keys).

## Caddy

### Installation

```console
$ sudo apt-get install caddy=2.11.2
$ caddy version
v2.11.2 h1:iOlpsSiSKqEW+SIXrcZsZ/NO74SzB/ycqqvAIEfIm64=
```

The package creates the `caddy` user and the `caddy.service` unit, which runs `caddy run --environ --config /etc/caddy/Caddyfile` as `caddy`.

The wildcard certificate of `*.windmaker.net`, issued by Let's Encrypt, and its key are copied where only `caddy` can read them, and `caddy` gets its log directory and joins the `aptly-api` group, to read `/var/lib/aptly/public`:

```sh
sudo install -d -o caddy -g caddy -m 700 /etc/caddy/certs
sudo install -o caddy -g caddy -m 600 ~/certs/wildcard.windmaker.net.crt ~/certs/wildcard.windmaker.net.key /etc/caddy/certs/
sudo install -d -o caddy -g caddy -m 750 /var/log/caddy
sudo usermod -aG aptly-api caddy
```

### The Caddyfile

The Caddyfile of the package is kept as `/etc/caddy/Caddyfile.dist`, and `/etc/caddy/Caddyfile` becomes:

```text
# Caddy configuration of repo.windmaker.net, the aptly server of the
# Apothikarios field test.

(repository) {
	root * /var/lib/aptly/public
	file_server

	header {
		Server "Windmaker"
	}

	log {
		output file /var/log/caddy/repo.windmaker.net.access.log {
			roll_size 10MB
			roll_keep 5
			roll_keep_for 336h
		}
		format json
	}
}

# -----------------------
# repo.windmaker.net HTTPS
# -----------------------
repo.windmaker.net {
	import repository
	tls /etc/caddy/certs/wildcard.windmaker.net.crt /etc/caddy/certs/wildcard.windmaker.net.key
}

# -----------------------
# repo.windmaker.net HTTP, without a redirection: APT clients use http:// too
# -----------------------
http://repo.windmaker.net {
	import repository
}

# -----------------------
# Webhook recorder: only on the loopback interface. It answers 200 to every
# request and logs each one with its body.
# -----------------------
http://127.0.0.1:8090 {
	bind 127.0.0.1
	log_append request_body {http.request.body}
	respond "recorded" 200

	log {
		output file /var/log/caddy/webhooks.log {
			roll_size 100MB
			roll_keep 20
			roll_keep_for 2160h
		}
		format json
	}
}
```

Declaring the `http://` site explicitly keeps Caddy from redirecting plain HTTP to HTTPS, which it does by default for a site with a certificate.

Two details needed a second attempt:

- `sudo caddy validate` creates the log files as `root`, and Caddy, running as `caddy`, could not open them afterwards (`setting up custom log 'log0': opening log writer`). Giving them back to `caddy` fixed it: `sudo sh -c 'chown caddy:caddy /var/log/caddy/*'`.
- The address `http://127.0.0.1:8090` of a site only matches the `Host` header of the requests: Caddy still listened on every interface (`*:8090`). `bind 127.0.0.1` makes it listen only on the loopback interface.

```console
$ sudo caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile
Valid configuration
$ sudo systemctl restart caddy
$ sudo ss -ltnp | grep caddy
LISTEN 0  4096  127.0.0.1:2019  0.0.0.0:*  users:(("caddy",pid=3507,fd=4))
LISTEN 0  4096  127.0.0.1:8090  0.0.0.0:*  users:(("caddy",pid=3507,fd=4))
LISTEN 0  4096          *:443         *:*  users:(("caddy",pid=3507,fd=7))
LISTEN 0  4096          *:80          *:*  users:(("caddy",pid=3507,fd=10))
```

### Checking Caddy

The recorder answers on the loopback interface, records the body, and is not reachable from the network:

```console
$ curl -sS -X POST -H "Content-Type: application/json" -d '{"probe":1}' http://127.0.0.1:8090/apothikarios
recorded
$ curl -sS -m 5 http://10.113.40.11:8090/
curl: (7) Failed to connect to 10.113.40.11 port 8090 after 0 ms: Could not connect to server
$ sudo tail -1 /var/log/caddy/webhooks.log | jq -c '{status, uri: .request.uri, body: (.request_body | fromjson)}'
{"status":200,"uri":"/apothikarios","body":{"probe":1}}
```

The recorded body is a JSON string, which `fromjson` turns back into the webhook. Caddy writes the `request_body` key twice in each record; `jq` keeps the last one, and both are the same.

The repository answers over both schemes:

```console
$ curl -sSI https://repo.windmaker.net/WINDMAKER-GPG-KEY.pub | head -1
HTTP/2 200
$ curl -sSI http://repo.windmaker.net/WINDMAKER-GPG-KEY.pub | head -1
HTTP/1.1 200 OK
```

## Apothikarios

### Installation

```console
$ sudo apt-get install apothikarios
$ apothikarios --version
apothikarios 0.0.0~git20261213104058.9dc8cde
$ dpkg -L apothikarios | grep -v '/$' | grep -E 'bin/|share/'
/usr/bin/apothikarios
/usr/share/apothikarios/config.schema.json
/usr/share/doc/apothikarios/changelog.Debian.gz
```

### The packages of the local repos

The directory of each local repo is created, and filled with `rsync` from a machine that has the 35 packages that `packages.windmaker.net` publishes in `any` (455 MB). `sandbox` starts with four of them:

```sh
install -d -m 755 /home/ventus/packages/any /home/ventus/packages/sandbox
# from the machine that has the packages:
rsync -a --chmod=F644 ./*.deb ventus@repo.windmaker.net:/home/ventus/packages/any/
# on repo.windmaker.net:
cd /home/ventus/packages
cp any/nfpm_2.32.0_amd64.deb any/nfpm_2.41.1_amd64.deb any/docker-build_0.4-1_amd64.deb \
   any/windmaker-infiniterecorder_0.9-1_amd64.deb sandbox/
```

### The configuration

```console
$ apothikarios config init
configuration file /home/ventus/.config/apothikarios/config.yaml has been created: edit it and run the command again
$ ls -la ~/.config/apothikarios/config.yaml
-rw------- 1 ventus ventus 2389 Dec 13 12:52 /home/ventus/.config/apothikarios/config.yaml
```

The example that `config init` writes is then replaced by the configuration of [the plan](plan.md#the-file), with two changes: `key_id` of the signing key `repo` is `7552FA1679C2B8910D9F929BBF81DFBC6D48B571`, and `armored_key` of `docker` is the whole key that `https://download.docker.com/linux/ubuntu/gpg` serves. Copying the file over the one of `config init` keeps its mode, `0600`.

```console
$ apothikarios config check
configuration /home/ventus/.config/apothikarios/config.yaml is valid
```

### Before the first execution

`state check` reaches aptly through the socket, and lists what the first execution creates:

```console
$ apothikarios state check
to create: mirror caddy
to create: mirror docker-resolute
...
to create: publication ubuntu-security
verification key to add: caddy
verification key to add: docker
verification key to add: launchpad-golang-backports
verification key to add: nodesource
verification key to add: percona
verification key to add: ubuntu-archive
aptly follows the configuration
```

The dry run of `state maintain` reports what it would do with what aptly has now: it would add the keys, create the local repos and fill them, take the first snapshot of `any` and publish it, and create the mirrors, which stay empty until their first update. Everything that depends on a mirror waits. `sandbox` gets its packages but no snapshot: its snapshots follow its schedule, whose first occurrence is at 16:10.

```console
$ apothikarios state maintain --dry-run
dry run: nothing has been changed
...
would do: verification_key.added  verification_key caddy  keys 65760C51EDEA2017CEA2CA15155B6D79CA56EA34
...
would do: local_repo.created  local_repo any
would do: local_repo.updated  local_repo any  packages +35 -0
would do: snapshot.created  local_repo any  snapshot local_repo~any~snapshot~managed~20261213115227
would do: local_repo.created  local_repo sandbox
would do: local_repo.updated  local_repo sandbox  packages +4 -0
would do: mirror.created  mirror caddy
...
would do: publication.created  publication any
waiting: merge lab for mirror golang, local_repo sandbox
waiting: merge percona-resolute-final for mirror percona-mysql-resolute, mirror percona-telemetry-resolute
waiting: publication caddy for main
...
webhook that would be sent: verification_key.added 9d63c629-7cc6-4f43-b4d1-f6923d9c0729
...
```

### The first executions

The first `state maintain`, by hand, took 69 seconds and ended with exit code `2`: one verification key could not be added, and the mirror that needs it could not be created.

```console
$ apothikarios state maintain
...
failed: verification_key.added  verification_key caddy  keys 65760C51EDEA2017CEA2CA15155B6D79CA56EA34
done: verification_key.added  verification_key docker  keys 9DC858229FC7DD38854AE2D88D81803C0EBFCD88
done: verification_key.added  verification_key launchpad-golang-backports  keys 876B22BA887CA91614B5323FC631127F87FA12D1, 52B59B1571A79DBC054901C0F6BC817356A3D45E
done: verification_key.added  verification_key nodesource  keys 6F71F525282841EEDAF851B42F59B5F99B1BE0B4
done: verification_key.added  verification_key percona  keys 4D1BB29D63D98E422B2113B19334A25F8507EFA5
done: verification_key.added  verification_key ubuntu-archive  keys F6ECB3762474EDA9D21B7022871920D1991BC93C
done: local_repo.created  local_repo any
done: local_repo.updated  local_repo any  packages +35 -0
done: snapshot.created  local_repo any  snapshot local_repo~any~snapshot~managed~20261213115301  packages +35 -0
done: local_repo.created  local_repo sandbox
done: local_repo.updated  local_repo sandbox  packages +4 -0
failed: mirror.created  mirror caddy
done: mirror.created  mirror docker-resolute
...
done: publication.created  publication any
...
blocked: publication caddy by mirror caddy
timer: not installed
level=ERROR msg="step has failed" error="verification_key.added  verification_key caddy  keys 65760C51EDEA2017CEA2CA15155B6D79CA56EA34: aptly refused or failed the operation: POST /gpg/key answered 400: \"gpg: keyserver receive failed: Server indicated a failure\\n\""
level=ERROR msg="step has failed" error="mirror.created  mirror caddy: aptly refused or failed the operation: POST /mirrors answered 400: unable to fetch mirror: verification of detached signature failed: exit status 2"
```

The log of aptly shows that the first `gpg --recv-keys` took 10 seconds and failed, while the next five, a few seconds later, succeeded:

```text
aptly[2697]: running gpg --no-default-keyring --allow-non-selfsigned-uid --keyring trustedkeys.gpg --keyserver hkps://keyserver.ubuntu.com --recv-keys 65760C51EDEA2017CEA2CA15155B6D79CA56EA34
aptly[2697]: [GIN] 2026/12/13 - 12:52:44 | 400 |  10.04780021s |  | POST "/api/gpg/key"
```

The keyserver had the key (`curl` downloaded it), and the same `gpg` command, run by hand as `aptly-api`, worked. It was a failure of the keyserver, which the execution reported and went on from: the other keys, the local repos, the other mirrors and the publication `any` were done, and only the mirror `caddy` and its publication were left out. The key imported by hand while looking into it was removed again, so that Apothikarios would add it itself:

```sh
sudo -u aptly-api -H gpg --batch --yes --no-default-keyring --keyring trustedkeys.gpg \
    --delete-keys 65760C51EDEA2017CEA2CA15155B6D79CA56EA34
```

The second execution retried what had failed, as a failed action is never recorded as done:

```console
$ apothikarios state maintain
to create: mirror caddy
...
done: verification_key.added  verification_key caddy  keys 65760C51EDEA2017CEA2CA15155B6D79CA56EA34
done: mirror.created  mirror caddy
waiting: ...
timer: not installed
$ apothikarios state check
to create: publication caddy
...
aptly follows the configuration
```

Every change of both executions reached the recorder, the two failures included, since `notify_failed_executions` is `true`:

```console
$ sudo cat /var/log/caddy/webhooks.log | jq -r 'select(.request.uri == "/apothikarios") | .request_body | fromjson
    | [.timestamp, .event, .resource.type + " " + .resource.name, (.details.error // "")] | @tsv'
2026-12-13T11:52:44Z  verification_key.add_failed  verification_key caddy  aptly refused or failed the operation: POST /gpg/key answered 400: ...
2026-12-13T11:52:44Z  verification_key.added  verification_key docker
...
2026-12-13T11:53:11Z  snapshot.created  local_repo any
...
2026-12-13T11:53:22Z  mirror.create_failed  mirror caddy  aptly refused or failed the operation: POST /mirrors answered 400: ...
2026-12-13T11:53:22Z  mirror.created  mirror docker-resolute
...
2026-12-13T11:53:43Z  publication.created  publication any
2026-12-13T11:54:06Z  verification_key.added  verification_key caddy
2026-12-13T11:54:09Z  mirror.created  mirror caddy
```

### The timer

Lingering is enabled for `ventus`, so that its timer runs without an open session, and the timer is installed. `timer install --dry-run` printed the units first, with a warning, since lingering was not enabled yet:

```console
$ apothikarios timer install --dry-run
# /home/ventus/.config/systemd/user/apothikarios.service
...
dry run: the units have not been installed
warning: the user timer does not run without a session unless lingering is enabled (loginctl enable-linger)
$ sudo loginctl enable-linger ventus
$ apothikarios timer install
# /home/ventus/.config/systemd/user/apothikarios.service
# Written by Apothikarios, which keeps it up to date (timer install).
[Unit]
Description=Apothikarios: bring aptly to the state of its configuration

[Service]
Type=oneshot
ExecStart=/usr/bin/apothikarios state maintain
Environment="APOTHIKARIOS_CONFIG=/home/ventus/.config/apothikarios/config.yaml"
StateDirectory=apothikarios
# /home/ventus/.config/systemd/user/apothikarios.timer
# Written by Apothikarios, which keeps it up to date (timer install).
[Unit]
Description=Run Apothikarios at the times of its execution_schedule

[Timer]
OnCalendar=Mon,Tue,Wed,Thu,Fri,Sat,Sun *-*-* 00,01,02,03,04,05,06,07,08,09,10,11,12,13,14,15,16,17,18,19,20,21,22,23:00,15,30,45:00
Persistent=true

[Install]
WantedBy=timers.target
the units have been installed
```

The service of a user timer runs under the systemd user manager of that user, with the groups the manager had when it started. The manager of `ventus` had been started by the first SSH session of the day, before `ventus` joined `aptly-api`, so the service would not have been able to open the socket:

```console
$ grep Groups /proc/$(pgrep -u ventus -x systemd)/status
Groups:	4 20 24 25 27 29 30 44 46 102 108 1000
```

Restarting the manager gives it the new group, and keeps the timer, which is enabled:

```console
$ sudo systemctl restart user@1000.service
$ grep Groups /proc/$(pgrep -u ventus -x systemd)/status
Groups:	4 20 24 25 27 29 30 44 46 102 108 986 1000
$ systemctl --user list-timers apothikarios.timer
NEXT                        LEFT LAST PASSED UNIT               ACTIVATES
Sun 2026-12-13 13:00:00 CET 5min -         - apothikarios.timer apothikarios.service
```

On a machine where the user joins the group before its manager starts, for example after a reboot, this step is not needed.

The first execution of the timer, at 13:00, ended with exit code `0` in under 3 seconds, with nothing due yet:

```console
$ journalctl --user -u apothikarios.service
... apothikarios[5067]: waiting: publication ubuntu-security for main, restricted
... apothikarios[5067]: timer: unchanged
... systemd[4847]: Finished apothikarios.service - Apothikarios: bring aptly to the state of its configuration.
$ systemctl --user show apothikarios.service -p Result -p ExecMainStatus
Result=success
ExecMainStatus=0
```

From then on, the mirrors download their packages at the first occurrence of their update schedules: `caddy` at 13:20, `nodejs` at 15:20, the security mirrors at 18:05 and `percona-valkey-91-resolute` at 19:20 on the same day, and the others the next morning.

---

_Written by an AI agent (Claude) at the developer's request, while it carried out the plan._
