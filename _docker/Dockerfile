FROM gtstef/ffmpeg:9.1-decode AS ffmpeg

FROM node:26.14.0-slim AS nbuild
WORKDIR /app
# Copy the lockfile too and install with `npm ci` so the build is reproducible. Installing from
# package.json alone re-resolves every transitive dependency on each build, which silently pulled a
# newer, incompatible ts-api-utils/@typescript-eslint and broke `vite build`'s eslint step.
COPY ./frontend/package.json ./frontend/package-lock.json ./
RUN apt-get update && apt-get install -y --no-install-recommends git ca-certificates \
    && git config --global url."https://github.com/".insteadOf "git@github.com:" \
    && git config --global url."https://github.com/".insteadOf "ssh://git@github.com/"
RUN npm ci --maxsockets 1
COPY ./frontend/ ./
RUN npm run build:docker

FROM golang:1.27.4-alpine AS base
ARG VERSION
ARG REVISION
WORKDIR /app
COPY ./backend ./
COPY --from=nbuild /app/dist/ ./http/embed/
RUN apk update && apk add --no-cache gcc musl-dev upx
ENV CGO_ENABLED=1
ENV GOEXPERIMENT=greenteagc
RUN go build -tags mupdf,musl -ldflags="-w -s \
  -X 'github.com/gtsteffaniak/filebrowser/backend/common/version.Version=${VERSION}' \
  -X 'github.com/gtsteffaniak/filebrowser/backend/common/version.CommitSHA=${REVISION}'" \
  -o filebrowser .
RUN upx filebrowser

FROM alpine:3.25.0
ARG CONFIG_FILE=config.yaml
COPY --from=ffmpeg [ "/ffmpeg", "/ffprobe", "/usr/local/bin/" ]
ENV FILEBROWSER_FFMPEG_PATH="/usr/local/bin/"
ENV FILEBROWSER_DATABASE="/home/filebrowser/data/database.db"
ENV PATH="$PATH:/home/filebrowser"
RUN apk --no-cache add ca-certificates mailcap tzdata curl exiftool
RUN adduser -D -s /bin/true -u 1000 filebrowser
USER filebrowser
WORKDIR /home/filebrowser
COPY --from=base --chown=filebrowser:1000 [ "/app/filebrowser", "./" ]
COPY --from=base --chown=filebrowser:1000 [ "/app/${CONFIG_FILE}", "./data/config.yaml" ]
COPY --from=base --chown=filebrowser:1000 [ "/app/${CONFIG_FILE}", "./config.yaml" ]
COPY --from=base --chown=filebrowser:1000 [ "/app/reduce-rounded-corners.css", "./" ]
COPY --from=nbuild --chown=filebrowser:1000 [ "/app/dist/", "./http/dist/" ]
## sanity checks
RUN [ "filebrowser", "version" ]
RUN [ "ffmpeg", "-version" ]
RUN [ "ffprobe", "-version" ]
RUN [ "exiftool", "-ver" ]
USER root
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=15s --retries=3 \
  CMD curl -f http://localhost:8080/health || exit 1
ENTRYPOINT [ "./filebrowser" ]
