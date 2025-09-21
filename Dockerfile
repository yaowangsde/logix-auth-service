FROM golang:1.22 as build
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/logix-auth ./cmd/server

FROM gcr.io/distroless/base-debian12
WORKDIR /
COPY --from=build /out/logix-auth /logix-auth
COPY migrations /migrations
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["/logix-auth"]
