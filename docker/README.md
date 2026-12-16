# Docker image

The Docker image of Apothikarios, `harbor.windmaker.net/services/apothikarios`. It installs the `amd64` package of Apothikarios that the same pipeline builds, since decision [0006](../docs/decisions/0006-locations.md) says that an image installs it from the package, on top of `harbor.windmaker.net/limani/base`. What the image holds and how to run it is in [its own README](apothikarios/README.md).

## Files of this directory

| File | Content |
| ---- | ------- |
| `apothikarios/apothikarios.json` | The definition of the image. Edit this file, never the two below. |
| `apothikarios/Dockerfile` | Generated from the definition by karavomarangos. |
| `apothikarios/README.md` | Generated from the definition by karavomarangos. |
| `apothikarios/apothikarios.deb` | The package that the image installs. Git ignores it: the CI job, or whoever builds the image, copies it here. |
| `config/common.env` | The maintainer and the organization of the image. |
| `config/docker-ci.env` | The URL, the user and the password of the registry, encrypted with git-crypt. |
| `config/docker-ci-example.env` | The variables that `docker-ci.env` defines, with example values. |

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

The version of Apothikarios is not in the definition: the image holds the one of the package that is copied into it, so a new version needs no change here.

To build the image locally, build the package in the development container and copy it first:

```bash
podman compose -f development/docker-compose.yml exec golang make package
cp build/package/apothikarios_<version>_amd64.deb docker/apothikarios/apothikarios.deb
podman build -t apothikarios -f docker/apothikarios/Dockerfile docker
```

## CI job

The job `docker_image` of [`.gitlab-ci.yml`](../.gitlab-ci.yml) runs after the job `package`, takes its `amd64` package, decrypts `config/docker-ci.env` with the CI variable `GIT_CRYPT_KEY_B64`, builds the image with [docker-build](https://git.windmaker.net/a-castellano/DockerBuild) and pushes it to the registry. It runs in every pipeline, of any branch or tag.

docker-build always pushes the image with the tag `latest`, so each pipeline replaces the previous image: `latest` is the image of the last pipeline that reached this job, whatever its branch.

---

_Written by an AI agent (Claude) from the developer's description, as was the definition of the image in `apothikarios/`. The files of `config/` come from the developer's other images._
