ARG USER=user
ARG UID=1000
ARG GID=1000

FROM golang:1.25.4-bookworm AS builder

RUN apt-get update && apt-get install -y build-essential git
RUN go env -w GO111MODULE=on

WORKDIR /app

ADD go.mod .
RUN go mod graph | awk '{if ($1 !~ "@") print $2}' | xargs go get
ADD . .
RUN make

# default-target
FROM debian:bookworm-slim

ARG USER
ARG UID
ARG GID

RUN apt-get update && apt-get install -y tzdata ca-certificates && rm -rf /var/lib/apt/lists/*

# non-root user
RUN groupadd -g ${GID} ${USER} && \
    useradd -u ${UID} -g ${USER} -s /usr/sbin/nologin -M ${USER}

ENV TZ=Asia/Jakarta

COPY --from=builder --chown=${UID}:${GID} /app/build/fleet-management-mock ./fleet-management-mock
COPY --from=builder --chown=${UID}:${GID} /app/vehicle_coordinates.json ./vehicle_coordinates.json

EXPOSE 8081

USER ${USER}

ENTRYPOINT [ "/fleet-management-mock" ]
