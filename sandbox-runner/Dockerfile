# ---------- Build stage ----------
FROM golang:1.26-alpine@sha256:2389ebfa5b7f43eeafbd6be0c3700cc46690ef842ad962f6c5bd6be49ed82039 AS build
WORKDIR /app

# mod dosyaları (cache için)
COPY go.mod go.sum ./
RUN go mod download

# kaynaklar
COPY . .
RUN CGO_ENABLED=0 go build -o /go-runner main.go

# ---------- Runtime stage WITH toolchain ----------
# Distroless yerine golang imajı: runtime'da `go build` kullanacağız
FROM golang:1.26-alpine@sha256:2389ebfa5b7f43eeafbd6be0c3700cc46690ef842ad962f6c5bd6be49ed82039

# non-root kullanıcı
RUN adduser -D -u 10001 app
WORKDIR /work
USER app

# deterministik mod indirme + temp
ENV GOPROXY=https://proxy.golang.org,direct \
    GOSUMDB=sum.golang.org \
    TMPDIR=/work

# runner binary
COPY --from=build /go-runner /usr/local/bin/go-runner

ENTRYPOINT ["/usr/local/bin/go-runner"]
