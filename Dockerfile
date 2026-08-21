FROM docker.io/jetpackio/devbox:latest AS env

WORKDIR /code
USER root:root
RUN mkdir -p /code && chown ${DEVBOX_USER}:${DEVBOX_USER} /code
USER ${DEVBOX_USER}:${DEVBOX_USER}
COPY --chown=${DEVBOX_USER}:${DEVBOX_USER} devbox.json devbox.json
COPY --chown=${DEVBOX_USER}:${DEVBOX_USER} devbox.lock devbox.lock
RUN devbox run -- echo "Installed Packages." && nix-store --gc && nix-store --optimise

# Fill tectonic's resource cache.
COPY --chown=${DEVBOX_USER}:${DEVBOX_USER} .ci/warm.tex /tmp/warm/warm.tex
RUN devbox run -- sh -c 'cd /tmp/warm && tectonic warm.tex'

CMD ["devbox", "shell"]

FROM env AS build
COPY --chown=${DEVBOX_USER}:${DEVBOX_USER} . .

# Vendor literate programming tools.
RUN devbox run -- go run github.com/bilus/babble@latest vendor

RUN devbox run -- make weave

FROM scratch AS pdf
COPY --from=build /code/book.pdf /book.pdf
