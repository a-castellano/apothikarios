# aptly-proxy, the proxy that asks for basic authentication in front of the aptly API for the
# Apothikarios integration tests: limani/base_caddy plus its Caddyfile. See README.md in this
# directory.
# Written by an AI agent (Claude).
FROM harbor.windmaker.net/limani/base_caddy

COPY Caddyfile /etc/caddy/Caddyfile

USER caddy
ENV APTLY_UPSTREAM=aptly:8081
EXPOSE 8080
CMD ["caddy", "run", "--config", "/etc/caddy/Caddyfile", "--adapter", "caddyfile"]
