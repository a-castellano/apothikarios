# Docker image

The Docker image of Apothikarios, `harbor.windmaker.net/services/apothikarios`. It installs the `apothikarios` package from the Windmaker APT repository, as decision [0006](../docs/decisions/0006-locations.md) says, on top of `harbor.windmaker.net/limani/base`. What the image holds and how to run it is in [its own README](apothikarios/README.md).

## Files of this directory

| File | Content |
| ---- | ------- |
| `apothikarios/apothikarios.json` | The definition of the image. Edit this file, never the two below. |
| `apothikarios/Dockerfile` | Generated from the definition by karavomarangos. |
| `apothikarios/README.md` | Generated from the definition by karavomarangos. |
| `config/common.env` | The maintainer and the organization of the image. |
| `config/ci.env` | The URL, the user and the password of the registry, encrypted with git-crypt. |
| `config/ci-example.env` | The variables that `ci.env` defines, with example values. |

## Updating the image

[karavomarangos](https://git.windmaker.net/a-castellano/karavomarangos) writes in the definition the latest version of each package that APT offers, and generates the `Dockerfile` and the README again. It creates a container to look the versions up, so it needs the socket of podman (`systemctl --user start podman.socket`). From the root of the repository:

```bash
podman run --rm \
  -v "$XDG_RUNTIME_DIR/podman/podman.sock:/var/run/docker.sock" \
  -v "$PWD/docker:/work" -w /work \
  harbor.windmaker.net/karavomarangos/karavomarangos \
  karavomarangos --json-file=apothikarios/apothikarios.json \
    --dockerfile-output=apothikarios/Dockerfile --readme-output=apothikarios/README.md
```

The image holds the version of Apothikarios written in the definition, not the one of the commit that builds it: upload the package to the APT repository first, and then update the image.

To build it locally:

```bash
podman build -t apothikarios -f docker/apothikarios/Dockerfile docker
```

## CI job

The job `docker_image` of [`.gitlab-ci.yml`](../.gitlab-ci.yml) decrypts `config/ci.env` with the CI variable `GIT_CRYPT_KEY_B64`, builds the image with [docker-build](https://git.windmaker.net/a-castellano/DockerBuild) and pushes it to the registry. For now it only runs on the branches whose name starts with `docker_`.

docker-build always pushes the image with the tag `latest`, so each of those pipelines replaces the previous image.

---

_Written by an AI agent (Claude) from the developer's description, as was the definition of the image in `apothikarios/`. The files of `config/` come from the developer's other images._
