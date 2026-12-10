# Etapa 1: compila. Com CGO desligado sai um binário estático, que roda sem nenhuma biblioteca do sistema.
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /atalho .

# Etapa 2: só o binário, numa imagem sem shell, rodando como usuário comum.
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /atalho /atalho
EXPOSE 8080
ENTRYPOINT ["/atalho"]
