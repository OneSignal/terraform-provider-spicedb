#!/usr/bin/bash

set -euox pipefail
# We start spicedb and check its readiness, then we apply the schema and wait
# for the spicedb process.

/usr/bin/spicedb serve \
    --http-enabled=true \
    --http-addr "0.0.0.0:8443" \
    --grpc-addr "0.0.0.0:50051" $@ &

SPICEDB_PID=$!
# Wait for spicedb to be ready
until curl --silent --fail http://localhost:8443/healthz; do
    echo "Waiting for spicedb to be ready..."
    sleep 1
done
echo "spicedb is ready!"

# The secret may contain several comma-separated keys; zed needs a single one.
zed context set dev localhost:50051 "${SPICEDB_GRPC_PRESHARED_KEY%%,*}" --insecure

# Apply migrations
zed schema write /schema/root.zed

wait $SPICEDB_PID
