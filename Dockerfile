FROM node:25-bookworm AS web-builder

WORKDIR /src

COPY package.json pnpm-lock.yaml ./
RUN npm install -g pnpm@8.6.0
RUN pnpm install --frozen-lockfile

COPY . .
RUN pnpm build:web

FROM golang:1.26-bookworm AS go-builder

ARG AVIARY_VERSION=dev

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
COPY --from=web-builder /src/internal/server/webdist ./internal/server/webdist

RUN CGO_ENABLED=0 go build \
  -trimpath \
  -ldflags "-s -w -X github.com/lsegal/aviary/internal/buildinfo.Version=${AVIARY_VERSION}" \
  -o /out/aviary \
  ./cmd/aviary

FROM debian:bookworm-slim

ARG TARGETARCH
# Set INSTALL_CHROME=false to skip Chrome installation if browser automation is not needed.
# Chrome adds significant attack surface; consider running browser features in a separate container.
ARG INSTALL_CHROME=true

RUN apt-get update && apt-get install -y --no-install-recommends \
  ca-certificates \
  curl \
  fonts-liberation \
  git \
  libasound2 \
  libatk-bridge2.0-0 \
  libatk1.0-0 \
  libatspi2.0-0 \
  libcups2 \
  libdbus-1-3 \
  libdrm2 \
  libgbm1 \
  libgtk-3-0 \
  libnspr4 \
  libnss3 \
  libu2f-udev \
  libvulkan1 \
  libwayland-client0 \
  libxcomposite1 \
  libxdamage1 \
  libxfixes3 \
  libxkbcommon0 \
  libxrandr2 \
  sudo \
  xdg-utils \
  && rm -rf /var/lib/apt/lists/*

RUN if [ "${INSTALL_CHROME}" = "true" ]; then \
  case "${TARGETARCH:-$(dpkg --print-architecture)}" in \
    amd64) \
      curl -fsSLo /tmp/google-chrome.deb https://dl.google.com/linux/direct/google-chrome-stable_current_amd64.deb \
      && apt-get update \
      && apt-get install -y --no-install-recommends /tmp/google-chrome.deb \
      && rm -f /tmp/google-chrome.deb \
      ;; \
    arm64) \
      apt-get update \
      && apt-get install -y --no-install-recommends chromium chromium-sandbox \
      && ln -sf /usr/bin/chromium /usr/bin/google-chrome \
      && ln -sf /usr/bin/chromium /usr/bin/google-chrome-stable \
      ;; \
    *) \
      echo "unsupported TARGETARCH: ${TARGETARCH:-$(dpkg --print-architecture)}" >&2 \
      && exit 1 \
      ;; \
  esac \
  && rm -rf /var/lib/apt/lists/* ; \
  fi

RUN useradd -m linuxbrew -d /home/linuxbrew -s /bin/bash \
  && echo "linuxbrew ALL=(ALL) NOPASSWD:ALL" > /etc/sudoers.d/linuxbrew \
  && chmod 0440 /etc/sudoers.d/linuxbrew

USER linuxbrew
# Pin Homebrew installer to a known commit for reproducibility.
# To update: verify the new commit hash and update the URL below.
RUN curl -fsSL -o /tmp/brew-install.sh https://raw.githubusercontent.com/Homebrew/install/c744a716f9845988d01e6e238eee7117b8c366c9/install.sh \
  && /bin/bash /tmp/brew-install.sh \
  && rm -f /tmp/brew-install.sh
RUN /home/linuxbrew/.linuxbrew/bin/brew install gogcli himalaya
RUN chmod 755 /home/linuxbrew /home/linuxbrew/.linuxbrew

USER root
# Remove NOPASSWD sudoers entry now that Homebrew installation is complete.
RUN rm -f /etc/sudoers.d/linuxbrew
RUN useradd -m bot -d /home/bot -s /bin/bash \
  && mkdir -p /home/bot/.local/bin \
  && chown -R bot:bot /home/bot/.local

COPY --from=go-builder /out/aviary /usr/local/bin/aviary

USER bot
ENV PATH="/home/bot/.config/aviary/bin:/home/bot/.local/bin:/home/linuxbrew/.linuxbrew/bin:${PATH}"
WORKDIR /home/bot

CMD ["aviary", "serve"]
