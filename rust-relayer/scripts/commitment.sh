PORT_ID=transfer
CHAN_ID=channel-0
SEQ=60011
KEY_ASCII="commitments/ports/transfer/channels/channel-0/sequences/60011"
#KEY_ASCII="nextConnectionSequence"
KEY_HEX=$(echo -n "$KEY_ASCII" | xxd -p -u | tr -d '\n')

# optional: set a height
HEIGHT=0   # 0 = latest

curl "http://157.180.38.175:10266/abci_query?path=%22store/ibc/key%22&data=0x636F6D6D69746D656E74732F706F7274732F7472616E736665722F6368616E6E656C732F6368616E6E656C2D302F73657175656E6365732F3630303131&prove=true&height=153621"
#curl "http://157.180.38.175:10266/abci_query?path=%22store/ibc/key%22&data=0x$KEY_HEX&prove=true"
