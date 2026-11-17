#!/bin/sh
# Lets netfuse create its virtual adapter without running as root. File capabilities are
# dropped whenever the binary is replaced, so this runs on every install and upgrade.
if command -v setcap >/dev/null 2>&1; then
    setcap cap_net_admin,cap_net_raw+ep /usr/bin/netfuse || echo "netfuse: setcap failed; run: sudo setcap cap_net_admin,cap_net_raw+ep /usr/bin/netfuse"
else
    echo "netfuse: setcap not found; install libcap and run: sudo setcap cap_net_admin,cap_net_raw+ep /usr/bin/netfuse"
fi

exit 0
