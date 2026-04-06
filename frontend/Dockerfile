FROM node:20-alpine@sha256:f598378b5240225e6beab68fa9f356db1fb8efe55173e6d4d8153113bb8f333c

WORKDIR /app

ENV NODE_ENV=development
ENV CHOKIDAR_USEPOLLING=1
ENV WATCHPACK_POLLING=true

# Sadece manifest/lock dosyalarını kopyala (lock yoksa sorun değil)
COPY package.json package-lock.json* ./

# Lock varsa npm ci, yoksa npm i
RUN if [ -f package-lock.json ]; then \
      npm ci --no-audit --no-fund ; \
    else \
      npm i --no-audit --no-fund ; \
    fi

# Uygulama kodları
COPY . .

EXPOSE 3000
CMD ["npm","run","dev","--","--host","0.0.0.0"]
