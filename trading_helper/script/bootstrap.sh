
#!/bin/bash
CURDIR=$(cd $(dirname $0); pwd)
BinaryName="trading_helper"
echo "$CURDIR/bin/${BinaryName}"
exec $CURDIR/bin/${BinaryName}
