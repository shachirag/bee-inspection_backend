# Build Stage
FROM golang:1.22 AS build
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -o main main.go

# Run Stage
FROM gcr.io/distroless/static-debian11
WORKDIR /app

# Copy the built binary
COPY --from=build /app/main /

# Copy necessary assets
COPY ./private/images/logo.png /app/private/images/logo.png
COPY ./public ./public
# COPY ./firebase-sa-creds.json .

EXPOSE 8080
CMD ["/main"]
