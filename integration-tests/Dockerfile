FROM golang:1.25-alpine
WORKDIR /tests
COPY integration-tests/go.mod ./
COPY integration-tests/. .
CMD ["go", "test", "-v", "./..."]
