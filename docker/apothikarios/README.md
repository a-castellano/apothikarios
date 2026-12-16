# apothikarios

[![Docker image](https://img.shields.io/badge/docker-latest-blue.svg)](https://harbor.windmaker.net/harbor/projects/2/repositories/apothikarios)

Apothikarios manages an aptly server from a declarative YAML configuration file, through the aptly REST API. The image installs the apothikarios package of the Windmaker APT repository.


Packages installed:
- apothikarios (0.1.0)
- ca-certificates (20261130ubuntu0.26.04.1)

Additional features:
- Runs apothikarios state maintain once and exits: start it regularly from the scheduler of your platform
- Runs as root inside the container. With rootless podman that is the user of the host who runs it, so a configuration file of that user needs no change of owner
- Reads the configuration from /etc/apothikarios/config.yaml, which must be mounted with write permission: a read-only mount is an error
- Keeps the state file and its lock in /var/lib/apothikarios: mount a directory or a volume there, so that they persist between executions
- Includes ca-certificates, to reach an aptly API or webhook endpoints over HTTPS
- Example: podman run --rm -v ./config.yaml:/etc/apothikarios/config.yaml -v ./state:/var/lib/apothikarios harbor.windmaker.net/services/apothikarios