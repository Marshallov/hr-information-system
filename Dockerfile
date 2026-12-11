FROM golang:1.26.12-alpine AS build
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/ ./cmd/hris ./cmd/seed-demo

FROM alpine:3.23
WORKDIR /app/backend
COPY --from=build /out/ /usr/local/bin/
COPY backend/config/config.yaml config/config.yaml
COPY frontend/public/ /app/frontend/public/
ENV CONFIG_PATH=config/config.yaml
USER 65532:65532
EXPOSE 8080
CMD ["hris"]
