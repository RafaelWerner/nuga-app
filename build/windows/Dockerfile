# Cross-builds Nuga.exe for Windows on Linux: docker build -f build/windows/Dockerfile -o dist .
FROM golang:1.22-bookworm AS build
RUN apt-get update && apt-get install -y --no-install-recommends gcc-mingw-w64-x86-64 nodejs npm \
    libgtk-3-dev libwebkit2gtk-4.0-dev libudev-dev \
 && npm i -g pnpm@9.0.4 \
 && go install github.com/wailsapp/wails/v2/cmd/wails@v2.8.1
WORKDIR /src
COPY . .
ARG VERSION=dev
# --build-arg FLAGS=-windowsconsole keeps a console window with logs
ARG FLAGS=
# bindings are generated natively (Linux), only the final build targets Windows
RUN mkdir -p ui/dist && touch ui/dist/.keep && wails generate module && CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc wails build -clean -trimpath -skipbindings ${FLAGS} \
    -platform windows/amd64 -o Nuga.exe \
    -ldflags "-X 'nuga_ui/config.AppVersion=v${VERSION}' -s -w"

FROM scratch
COPY --from=build /src/build/bin/Nuga.exe /
