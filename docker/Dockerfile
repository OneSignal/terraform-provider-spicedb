FROM debian:trixie-slim
ARG spicedb_version=1.56.2
ARG zed_version=1.2.1
ARG TARGETARCH
RUN apt-get update && apt-get install -y curl && rm -rf /var/lib/apt/lists/*

# Fetch spicedb
RUN mkdir /tmp/spicedb && cd /tmp/spicedb \
    && curl -q -L https://github.com/authzed/spicedb/releases/download/v${spicedb_version}/spicedb_${spicedb_version}_linux_${TARGETARCH}.tar.gz > spicedb.tgz \
    && tar xvzf spicedb.tgz \
    && mv spicedb /usr/bin/ \
    && cd / && rm -Rf /tmp/spicedb

# Fetch zed
RUN mkdir /tmp/zed && cd /tmp/zed \
    && curl -q -L https://github.com/authzed/zed/releases/download/v${zed_version}/zed_${zed_version}_linux_${TARGETARCH}_gnu.tar.gz > zed.tgz \
    && tar xvzf zed.tgz \
    && mv zed /usr/bin/ \
    && cd / && rm -Rf /tmp/zed

COPY docker/rootfs/ /

ENTRYPOINT ["/entrypoint.sh"]
