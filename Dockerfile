FROM golang:1.27
WORKDIR /app
COPY app/go.mod app/go.sum ./
RUN go mod download
COPY app/ ./
RUN CGO_ENABLED=0 go build -o /app/server .
EXPOSE 5114
# CMD ["/app/server"]
CMD ["sh", "-c", "exec /app/server-does-not-exist"]
