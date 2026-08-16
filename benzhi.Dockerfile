FROM golang:1.21-alpine
WORKDIR /workspace
ENV GOTOOLCHAIN=local
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build ./...
CMD ["sleep","infinity"]
