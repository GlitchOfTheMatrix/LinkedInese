FROM golang:1.26-alpine AS build
LABEL org.opencontainers.image.source="https://github.com/GlitchOfTheMatrix/Linkedinese"
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/linkedinese .

FROM alpine:3.23
RUN apk add --no-cache ca-certificates
COPY --from=build /out/linkedinese /usr/local/bin/linkedinese
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/linkedinese"]
