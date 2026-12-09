FROM golang:1.25 AS builder

WORKDIR /Mythic/

COPY [".", "."]

RUN make build

FROM alpine

RUN apk add make

COPY --from=builder /main /main
COPY --from=builder /mystro_tcp_server /mystro_tcp_server

WORKDIR /Mythic/

COPY [".", "."]

CMD make run
