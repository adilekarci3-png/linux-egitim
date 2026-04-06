# ---------- Build stage ----------
FROM golang:1.22-alpine@sha256:1699c10032ca2582ec89a24a1312d986a3f094aed3d5c1147b19880afe40e052 AS build
WORKDIR /app

# mod dosyaları (cache için)
COPY go.mod go.sum ./
RUN go mod download

# kaynaklar
COPY . .
RUN CGO_ENABLED=0 go build -o /go-runner main.go

# ---------- Runtime stage WITH toolchain ----------
# Distroless yerine golang imajı: runtime'da `go build` kullanacağız
FROM golang:1.22-alpine@sha256:1699c10032ca2582ec89a24a1312d986a3f094aed3d5c1147b19880afe40e052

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
