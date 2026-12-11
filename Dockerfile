# Etapa 1: compila a interface (React + Vite) para HTML, CSS e JS estáticos.
FROM node:24-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Etapa 2: compila o Go com a interface dentro (go:embed). Com CGO desligado sai um binário estático,
# que roda sem nenhuma biblioteca do sistema.
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /web/dist ./web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /atalho .

# Etapa 3: só o binário, numa imagem sem shell, rodando como usuário comum.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /atalho /atalho
EXPOSE 8080
ENTRYPOINT ["/atalho"]
