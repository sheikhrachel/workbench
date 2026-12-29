FROM public.ecr.aws/docker/library/golang:1.27 AS builder
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /workbench .

FROM gcr.io/distroless/base:debug
COPY --from=builder /workbench /app/workbench
WORKDIR /app
EXPOSE 8080 8125
ENTRYPOINT ["/app/workbench"]
