# Gateway

Gateway is the routing layer for CodeSnack IDE's containerized development environments. It handles all incoming HTTP/WebSocket traffic and dynamically routes requests to user-specific containers based on hostname patterns. This is the first component being migrated from Node.js to Go due to its critical role in the infrastructure - every request to every user workspace flows through this service. The rewrite focuses on improved performance, lower memory footprint, and better concurrency handling for thousands of simultaneous user sessions.


### TMP

```bash
cp -r gateway ~/tmp/gateway-ba-2025-11-06
```