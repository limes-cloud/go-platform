FROM golang:1.25-alpine AS build

RUN apk add git

ENV GOPROXY=https://goproxy.cn,direct
ENV GO111MODULE=on

WORKDIR /go/cache
ADD go.mod go.sum ./
ADD api/go.mod api/go.sum ./api/
RUN go mod download

WORKDIR /go/build
ADD . .
RUN GOOS=linux CGO_ENABLED=0 go build -ldflags="-s -w" -installsuffix cgo -o shortlink main.go

FROM alpine:3.20

WORKDIR /app
COPY --from=build /go/build/shortlink ./shortlink
COPY conf ./conf

EXPOSE 7208 8208
CMD ["./shortlink"]
