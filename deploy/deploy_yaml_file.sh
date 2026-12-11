#!/bin/bash

source deploy/ci.env

rsync -aP -e "ssh -p ${SSH_PORT} -o StrictHostKeyChecking=no -i deploy/ssh_key" internal/infra/config/config.schema.json "${SSH_USER}"@"${SSH_HOST}":"${REMOTE_PATH}"/dev.schema.json
